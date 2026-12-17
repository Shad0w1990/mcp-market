package formulalab

import (
	"errors"
	"math"
	"sort"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
)

// LabEvaluator executes statistical backtests and evaluations on candidate formulas.
type LabEvaluator struct {
	dataset *Dataset
	config  SimulationConfig
	reg     *features.Registry
}

// NewLabEvaluator constructs a LabEvaluator.
func NewLabEvaluator(ds *Dataset, cfg SimulationConfig, reg *features.Registry) *LabEvaluator {
	if reg == nil {
		reg = features.DefaultRegistry()
	}
	return &LabEvaluator{
		dataset: ds,
		config:  cfg,
		reg:     reg,
	}
}

// EvaluateTraining evaluates a formula over the discovery/training dates (single-trial DSR).
func (le *LabEvaluator) EvaluateTraining(f *formula.Formula) (*EvaluationResult, error) {
	return le.EvaluateTrainingWithTrials(f, 1, 1.0)
}

// EvaluateTrainingWithTrials evaluates a formula over training dates with explicit multiple-testing trial parameters.
func (le *LabEvaluator) EvaluateTrainingWithTrials(f *formula.Formula, numTrials int, varSharpe float64) (*EvaluationResult, error) {
	if f == nil || f.Root == nil {
		return nil, errors.New("formula or root node is nil")
	}
	if numTrials < 1 {
		numTrials = 1
	}
	if varSharpe <= 0 {
		varSharpe = 1.0
	}

	evalCtx, err := formula.NewEvalContext(le.dataset.Universe, le.dataset.Sectors, le.reg)
	if err != nil {
		return nil, err
	}

	scoreMatrix, err := evalCtx.EvalUniverse(f)
	if err != nil {
		return nil, err
	}

	priceMatrix := le.buildPriceMatrix()

	// Compute metrics over training dates
	metrics, err := le.computeHorizonMetrics(scoreMatrix, priceMatrix, le.dataset.TrainDates)
	if err != nil {
		return nil, err
	}

	primaryH := 3
	if len(le.config.Horizons) > 0 {
		primaryH = le.config.Horizons[0]
		for _, h := range le.config.Horizons {
			if h == 3 {
				primaryH = 3
				break
			}
		}
	}

	primaryStats := metrics[primaryH]
	nodeCount := countFormulaNodes(f.Root)
	maxNodes := float64(formula.DefaultMaxNodes)
	complexityFactor := 1.0 - (le.config.ComplexityLambda * math.Min(1.0, float64(nodeCount)/maxNodes))
	penalizedScore := primaryStats.ICIR * complexityFactor

	// Deflated Sharpe Ratio
	dsr := CalculateDeflatedSharpe(primaryStats.ICIR, numTrials, varSharpe, 0.0, 3.0, primaryStats.ValidDaysCount)

	// Block Bootstrap
	bootstrapP, _, _ := BlockBootstrapIC(primaryStats.DailyICs, 5, 500, 42)

	// Run negative control check (shuffled scores) and positive control check (injected forward signal)
	negPass := le.verifyNegativeControl(scoreMatrix, priceMatrix, le.dataset.TrainDates, primaryH)
	posPass := le.verifyPositiveControl(priceMatrix, le.dataset.TrainDates, primaryH)

	return &EvaluationResult{
		FormulaID:           f.ID,
		FormulaName:         f.Name,
		NodeCount:           nodeCount,
		Horizons:            metrics,
		PrimaryHorizon:      primaryH,
		PrimaryICIR:         primaryStats.ICIR,
		PenalizedScore:      penalizedScore,
		DeflatedSharpe:      dsr,
		BootstrapPValue:     bootstrapP,
		NegativeControlPass: negPass,
		PositiveControlPass: posPass,
	}, nil
}

// EvaluateHoldout evaluates a candidate formula on the hold-out dates.
// WARNING: This seals the dataset hold-out to strictly enforce single-use out-of-sample discipline.
func (le *LabEvaluator) EvaluateHoldout(f *formula.Formula) (*HorizonStats, error) {
	if le.dataset.HoldoutSealed {
		return nil, errors.New("hold-out dataset is sealed; multiple testing on hold-out is prohibited")
	}

	evalCtx, err := formula.NewEvalContext(le.dataset.Universe, le.dataset.Sectors, le.reg)
	if err != nil {
		return nil, err
	}

	scoreMatrix, err := evalCtx.EvalUniverse(f)
	if err != nil {
		return nil, err
	}

	metrics, err := le.computeHorizonMetrics(scoreMatrix, le.buildPriceMatrix(), le.dataset.HoldoutDates)
	if err != nil {
		return nil, err
	}

	// Seal holdout dataset permanently
	le.dataset.HoldoutSealed = true

	primaryH := 3
	if len(le.config.Horizons) > 0 {
		primaryH = le.config.Horizons[0]
		for _, h := range le.config.Horizons {
			if h == 3 {
				primaryH = 3
				break
			}
		}
	}

	stats := metrics[primaryH]
	return &stats, nil
}

func (le *LabEvaluator) buildPriceMatrix() map[string][]*float64 {
	priceMatrix := make(map[string][]*float64, len(le.dataset.Universe))
	numAllDates := len(le.dataset.Dates)
	for sym, bars := range le.dataset.Universe {
		prices := make([]*float64, numAllDates)
		for _, b := range bars {
			if idx, ok := le.dataset.DateIndices[b.Date]; ok {
				p := b.Close
				prices[idx] = &p
			}
		}
		priceMatrix[sym] = prices
	}
	return priceMatrix
}

func (le *LabEvaluator) computeHorizonMetrics(scoreMatrix, priceMatrix map[string][]*float64, evalDates []string) (map[int]HorizonStats, error) {
	result := make(map[int]HorizonStats)

	evalDateSet := make(map[string]bool, len(evalDates))
	for _, d := range evalDates {
		evalDateSet[d] = true
	}

	numAllDates := len(le.dataset.Dates)

	for _, h := range le.config.Horizons {
		var dailyICs []float64
		var topReturns []float64
		var botReturns []float64

		for t := 0; t < numAllDates-h; t++ {
			dateStr := le.dataset.Dates[t]
			if !evalDateSet[dateStr] {
				continue
			}

			// Collect paired (score, forwardReturn)
			type symScoreRet struct {
				score  float64
				fwdRet float64
			}
			var pairs []symScoreRet

			for sym := range le.dataset.Universe {
				sPtr := scoreMatrix[sym][t]
				pNow := priceMatrix[sym][t]
				pFuture := priceMatrix[sym][t+h]

				if sPtr != nil && pNow != nil && pFuture != nil && *pNow > 0 {
					ret := (*pFuture - *pNow) / *pNow
					// Apply transaction friction and boundaries
					retWithFriction := ret - (le.config.CommissionRate * 2.0)
					pairs = append(pairs, symScoreRet{
						score:  *sPtr,
						fwdRet: retWithFriction,
					})
				}
			}

			if len(pairs) < le.config.MinSymbolCoverage {
				continue
			}

			// 1. Spearman IC
			scores := make([]float64, len(pairs))
			returns := make([]float64, len(pairs))
			for i, p := range pairs {
				scores[i] = p.score
				returns[i] = p.fwdRet
			}

			ic, err := CalculateSpearmanIC(scores, returns)
			if err == nil && !math.IsNaN(ic) && !math.IsInf(ic, 0) {
				dailyICs = append(dailyICs, ic)
			}

			// 2. Quantile Returns
			sort.Slice(pairs, func(i, j int) bool {
				return pairs[i].score < pairs[j].score
			})

			// Quantile split (at least 1 symbol on top and bottom)
			qSize := len(pairs) / 3
			if qSize < 1 {
				qSize = 1
			}

			var botSum, topSum float64
			for i := 0; i < qSize; i++ {
				botSum += pairs[i].fwdRet
				topSum += pairs[len(pairs)-1-i].fwdRet
			}
			botReturns = append(botReturns, botSum/float64(qSize))
			topReturns = append(topReturns, topSum/float64(qSize))
		}

		if len(dailyICs) == 0 {
			result[h] = HorizonStats{Horizon: h}
			continue
		}

		meanIC, stdIC := CalculateMeanStd(dailyICs)
		var icir, tStat float64
		if stdIC > 1e-12 {
			icir = meanIC / stdIC
			tStat = meanIC / (stdIC / math.Sqrt(float64(len(dailyICs))))
		}

		posCount := 0
		for _, ic := range dailyICs {
			if ic > 0 {
				posCount++
			}
		}
		posRatio := float64(posCount) / float64(len(dailyICs))

		meanTop, _ := CalculateMeanStd(topReturns)
		meanBot, _ := CalculateMeanStd(botReturns)
		spread := meanTop - meanBot

		// Normal distribution p-value approximation for large samples
		pVal := 2.0 * (1.0 - normalCDF(math.Abs(tStat)))

		result[h] = HorizonStats{
			Horizon:           h,
			MeanIC:            meanIC,
			StdIC:             stdIC,
			ICIR:              icir,
			TStat:             tStat,
			PValue:            pVal,
			PositiveICRatio:   posRatio,
			TopQuantileReturn: meanTop,
			BotQuantileReturn: meanBot,
			QuantileSpread:    spread,
			ValidDaysCount:    len(dailyICs),
			DailyICs:          dailyICs,
		}
	}

	return result, nil
}

func (le *LabEvaluator) verifyNegativeControl(scoreMatrix, priceMatrix map[string][]*float64, evalDates []string, horizon int) bool {
	// Negative control: Shuffle scores across symbols to break true alpha signal.
	// If shuffled scores still produce high IC, the test fails.
	evalDateSet := make(map[string]bool, len(evalDates))
	for _, d := range evalDates {
		evalDateSet[d] = true
	}

	symbols := make([]string, 0, len(le.dataset.Universe))
	for sym := range le.dataset.Universe {
		symbols = append(symbols, sym)
	}
	sort.Strings(symbols)

	var shuffledICs []float64
	numAllDates := len(le.dataset.Dates)

	for t := 0; t < numAllDates-horizon; t++ {
		dateStr := le.dataset.Dates[t]
		if !evalDateSet[dateStr] {
			continue
		}

		var scores []float64
		var returns []float64

		for _, sym := range symbols {
			sPtr := scoreMatrix[sym][t]
			pNow := priceMatrix[sym][t]
			pFut := priceMatrix[sym][t+horizon]
			if sPtr != nil && pNow != nil && pFut != nil && *pNow > 0 {
				scores = append(scores, *sPtr)
				returns = append(returns, (*pFut-*pNow)/(*pNow))
			}
		}

		if len(scores) < 2 {
			continue
		}

		// Shuffle scores deterministically to simulate white noise
		permScores := make([]float64, len(scores))
		copy(permScores, scores)
		for i := len(permScores) - 1; i > 0; i-- {
			j := (i * 37) % len(permScores)
			permScores[i], permScores[j] = permScores[j], permScores[i]
		}

		ic, err := CalculateSpearmanIC(permScores, returns)
		if err == nil {
			shuffledICs = append(shuffledICs, ic)
		}
	}

	meanIC, _ := CalculateMeanStd(shuffledICs)
	// Negative control passes if average shuffled IC is close to zero (< 0.10)
	return math.Abs(meanIC) < 0.10
}

func (le *LabEvaluator) verifyPositiveControl(priceMatrix map[string][]*float64, evalDates []string, horizon int) bool {
	// Positive control: Inject a synthetic forward-aligned signal and verify IC pipeline detects it.
	evalDateSet := make(map[string]bool, len(evalDates))
	for _, d := range evalDates {
		evalDateSet[d] = true
	}

	var posICs []float64
	numAllDates := len(le.dataset.Dates)

	for t := 0; t < numAllDates-horizon; t++ {
		dateStr := le.dataset.Dates[t]
		if !evalDateSet[dateStr] {
			continue
		}

		var scores []float64
		var returns []float64
		for sym := range le.dataset.Universe {
			pNow := priceMatrix[sym][t]
			pFut := priceMatrix[sym][t+horizon]
			if pNow != nil && pFut != nil && *pNow > 0 {
				ret := (*pFut - *pNow) / (*pNow)
				scores = append(scores, ret)
				returns = append(returns, ret)
			}
		}
		if len(scores) < 2 {
			continue
		}

		ic, err := CalculateSpearmanIC(scores, returns)
		if err == nil && !math.IsNaN(ic) && !math.IsInf(ic, 0) {
			posICs = append(posICs, ic)
		}
	}

	if len(posICs) == 0 {
		return false
	}
	meanIC, _ := CalculateMeanStd(posICs)
	return meanIC > 0.80
}

func countFormulaNodes(n formula.Node) int {
	if n == nil {
		return 0
	}
	switch v := n.(type) {
	case *formula.ConstNode, *formula.FeatureNode:
		return 1
	case *formula.UnaryNode:
		return 1 + countFormulaNodes(v.Arg)
	case *formula.BinaryNode:
		return 1 + countFormulaNodes(v.Left) + countFormulaNodes(v.Right)
	case *formula.SeriesNode:
		return 1 + countFormulaNodes(v.Arg)
	case *formula.CrossSectionalNode:
		return 1 + countFormulaNodes(v.Arg)
	case *formula.ConditionalNode:
		if v.Op == formula.OpIfElse {
			return 1 + countFormulaNodes(v.Cond) + countFormulaNodes(v.Then) + countFormulaNodes(v.Else)
		}
		return 1 + countFormulaNodes(v.Arg) + countFormulaNodes(v.Min) + countFormulaNodes(v.Max)
	default:
		return 1
	}
}
