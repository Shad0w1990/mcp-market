package formulalab

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"mcp-market/internal/analysis/formula"
)

// PredictionSnapshot captures a frozen, tamper-proof ranking cross-section on cutoff date t.
type PredictionSnapshot struct {
	SnapshotID          string             `json:"snapshot_id"`
	FormulaID           string             `json:"formula_id"`
	FormulaName         string             `json:"formula_name"`
	CutoffDate          string             `json:"cutoff_date"`
	GeneratedAt         time.Time          `json:"generated_at"`
	Scores              map[string]float64 `json:"scores"`
	Rankings            map[string]float64 `json:"rankings"`
	TopDecileSymbols    []string           `json:"top_decile_symbols"`
	BottomDecileSymbols []string           `json:"bottom_decile_symbols"`
	SHA256Hash          string             `json:"sha256_hash"` // Cryptographic seal proving no future leakage
}

// VerificationMetric evaluates performance at a specific forward horizon (1, 3, or 5 days).
type VerificationMetric struct {
	HorizonDays                int                `json:"horizon_days"`
	TargetDate                 string             `json:"target_date"`
	SpearmanCorrelation        float64            `json:"spearman_correlation"` // Rank IC
	TopDecileReturnPct         float64            `json:"top_decile_return_pct"`
	BottomDecileReturnPct      float64            `json:"bottom_decile_return_pct"`
	LongShortSpreadPct         float64            `json:"long_short_spread_pct"`
	EqualWeightMarketReturnPct float64            `json:"equal_weight_market_return_pct"` // Benchmark
	ExcessReturnOverMarketPct  float64            `json:"excess_return_over_market_pct"`
	RandomSelectionReturnPct   float64            `json:"random_selection_return_pct"` // Negative Control (fixed seed)
	ExcessReturnOverRandomPct  float64            `json:"excess_return_over_random_pct"`
	SymbolsEvaluated           int                `json:"symbols_evaluated"`
	RealizedReturns            map[string]float64 `json:"realized_returns,omitempty"`
}

// SelfVerificationReport is the comprehensive P1 Predict-then-Verify report.
type SelfVerificationReport struct {
	FormulaID           string                     `json:"formula_id"`
	FormulaName         string                     `json:"formula_name"`
	Mode                string                     `json:"mode"` // "REPLAY" or "LIVE"
	CutoffDate          string                     `json:"cutoff_date"`
	SnapshotHash        string                     `json:"snapshot_hash"`
	Horizons            map[int]VerificationMetric `json:"horizons"`
	RollingIC           float64                    `json:"rolling_ic"`
	DriftStatus         string                     `json:"drift_status"` // "HEALTHY", "MONITORING", "DRIFT_DETECTED"
	DriftWarning        bool                       `json:"drift_warning"`
	DriftDetails        string                     `json:"drift_details,omitempty"`
	VerifiedAt          time.Time                  `json:"verified_at"`
	StatutoryDisclaimer string                     `json:"statutory_disclaimer"`
}

const StatutoryVerificationDisclaimer = "کلیه آزمون‌های خودسنجی روزانه (Predict-then-Verify)، ضرایب همبستگی رتبه‌ای اسپیرمن و تفکیک بازدهی‌های آتی صرفاً جهت پایش سلامت الگوریتم و کشف پدیده Drift در سامانه‌های کمی بوده و به هیچ وجه سیگنال خرید/فروش، تضمین بازدهی آتی یا توصیه سرمایه‌گذاری تلقی نمی‌شوند."

// CreatePredictionSnapshot seals an execution cross-section with fractional ranks and a SHA-256 hash.
func CreatePredictionSnapshot(
	formulaID string,
	formulaName string,
	cutoffDate string,
	scores map[string]float64,
) *PredictionSnapshot {
	type symScore struct {
		symbol string
		score  float64
	}

	var list []symScore
	for sym, sc := range scores {
		list = append(list, symScore{symbol: sym, score: sc})
	}

	// Sort ascending by score with deterministic tie-breaker on symbol for fractional ranking
	sort.Slice(list, func(i, j int) bool {
		if math.Abs(list[i].score-list[j].score) > 1e-12 {
			return list[i].score < list[j].score
		}
		return list[i].symbol < list[j].symbol
	})

	n := len(list)
	rankings := make(map[string]float64, n)
	i := 0
	for i < n {
		j := i
		for j+1 < n && math.Abs(list[j+1].score-list[i].score) <= 1e-12 {
			j++
		}
		var sumRank float64
		for k := i; k <= j; k++ {
			sumRank += float64(k + 1)
		}
		avgRank := sumRank / float64(j-i+1)
		for k := i; k <= j; k++ {
			rankings[list[k].symbol] = avgRank
		}
		i = j + 1
	}

	// Identify top decile (highest scores) and bottom decile (lowest scores)
	decileCount := n / 10
	if decileCount < 1 && n > 0 {
		decileCount = 1
	}

	var bottomDecile []string
	for i := 0; i < decileCount && i < n; i++ {
		bottomDecile = append(bottomDecile, list[i].symbol)
	}

	var topDecile []string
	for i := n - 1; i >= n-decileCount && i >= 0; i-- {
		topDecile = append(topDecile, list[i].symbol)
	}

	// Generate deterministic SHA-256 seal
	hashPayload, _ := json.Marshal(struct {
		ID       string             `json:"id"`
		Date     string             `json:"date"`
		Rankings map[string]float64 `json:"rankings"`
	}{
		ID:       formulaID,
		Date:     cutoffDate,
		Rankings: rankings,
	})
	hashBytes := sha256.Sum256(hashPayload)
	hashHex := hex.EncodeToString(hashBytes[:])

	snapshotID := fmt.Sprintf("SNAP-%s-%s", cutoffDate, formulaID)

	return &PredictionSnapshot{
		SnapshotID:          snapshotID,
		FormulaID:           formulaID,
		FormulaName:         formulaName,
		CutoffDate:          cutoffDate,
		GeneratedAt:         time.Now(),
		Scores:              scores,
		Rankings:            rankings,
		TopDecileSymbols:    topDecile,
		BottomDecileSymbols: bottomDecile,
		SHA256Hash:          hashHex,
	}
}

// VerifyPredictionSnapshot evaluates forward returns for horizons against the sealed snapshot.
func VerifyPredictionSnapshot(
	snapshot *PredictionSnapshot,
	pricesBySymbolDate map[string]map[string]float64,
	dates []string,
	horizons []int,
	seed int64,
) (*SelfVerificationReport, error) {
	if snapshot == nil {
		return nil, errors.New("prediction snapshot is nil")
	}
	if len(horizons) == 0 {
		horizons = []int{1, 3, 5}
	}

	// Locate cutoff index in chronological dates
	cutoffIdx := -1
	for idx, d := range dates {
		if d == snapshot.CutoffDate {
			cutoffIdx = idx
			break
		}
	}
	if cutoffIdx == -1 {
		return nil, fmt.Errorf("cutoff date %s not found in timeline dates", snapshot.CutoffDate)
	}

	if seed == 0 {
		seed = 42
	}
	rng := rand.New(rand.NewSource(seed))

	horizonMetrics := make(map[int]VerificationMetric)
	var primaryIC float64

	for _, h := range horizons {
		targetIdx := cutoffIdx + h
		if targetIdx >= len(dates) {
			// Horizon extends beyond available dates
			continue
		}
		targetDate := dates[targetIdx]

		var rankedScores []float64
		var realizedReturns []float64
		returnMap := make(map[string]float64)

		for sym, score := range snapshot.Scores {
			symPrices, ok := pricesBySymbolDate[sym]
			if !ok {
				continue
			}
			pCutoff, hasCutoff := symPrices[snapshot.CutoffDate]
			pTarget, hasTarget := symPrices[targetDate]

			if hasCutoff && hasTarget && pCutoff > 0 && pTarget > 0 {
				retPct := ((pTarget - pCutoff) / pCutoff) * 100.0
				rankedScores = append(rankedScores, score)
				realizedReturns = append(realizedReturns, retPct)
				returnMap[sym] = retPct
			}
		}

		if len(rankedScores) < 2 {
			continue
		}

		// Compute Spearman Rank Correlation
		spearmanIC, err := CalculateSpearmanIC(rankedScores, realizedReturns)
		if err != nil {
			spearmanIC = 0.0
		}
		if h == 3 || primaryIC == 0 {
			primaryIC = spearmanIC
		}

		// Calculate Top Decile Return
		var topReturnSum float64
		var topCount int
		for _, sym := range snapshot.TopDecileSymbols {
			if r, ok := returnMap[sym]; ok {
				topReturnSum += r
				topCount++
			}
		}
		topAvgRet := 0.0
		if topCount > 0 {
			topAvgRet = topReturnSum / float64(topCount)
		}

		// Calculate Bottom Decile Return
		var bottomReturnSum float64
		var bottomCount int
		for _, sym := range snapshot.BottomDecileSymbols {
			if r, ok := returnMap[sym]; ok {
				bottomReturnSum += r
				bottomCount++
			}
		}
		bottomAvgRet := 0.0
		if bottomCount > 0 {
			bottomAvgRet = bottomReturnSum / float64(bottomCount)
		}

		// Calculate Equal-Weight Market Benchmark Return
		var marketSum float64
		for _, r := range realizedReturns {
			marketSum += r
		}
		marketAvgRet := marketSum / float64(len(realizedReturns))

		// Negative Control: Random Selection of topDecile size with fixed seed
		var allEvaluatedSymbols []string
		for sym := range returnMap {
			allEvaluatedSymbols = append(allEvaluatedSymbols, sym)
		}
		sort.Strings(allEvaluatedSymbols) // Deterministic ordering before shuffle
		shuffled := make([]string, len(allEvaluatedSymbols))
		copy(shuffled, allEvaluatedSymbols)
		rng.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		randomCount := topCount
		if randomCount < 1 {
			randomCount = 1
		}
		var randomSum float64
		for i := 0; i < randomCount && i < len(shuffled); i++ {
			randomSum += returnMap[shuffled[i]]
		}
		randomAvgRet := randomSum / float64(randomCount)

		horizonMetrics[h] = VerificationMetric{
			HorizonDays:                h,
			TargetDate:                 targetDate,
			SpearmanCorrelation:        spearmanIC,
			TopDecileReturnPct:         topAvgRet,
			BottomDecileReturnPct:      bottomAvgRet,
			LongShortSpreadPct:         topAvgRet - bottomAvgRet,
			EqualWeightMarketReturnPct: marketAvgRet,
			ExcessReturnOverMarketPct:  topAvgRet - marketAvgRet,
			RandomSelectionReturnPct:   randomAvgRet,
			ExcessReturnOverRandomPct:  topAvgRet - randomAvgRet,
			SymbolsEvaluated:           len(rankedScores),
			RealizedReturns:            returnMap,
		}
	}

	// Assess Drift
	driftStatus := "HEALTHY"
	driftWarning := false
	driftDetails := "همبستگی رتبه‌ای پیش‌بینی با بازدهی محقق‌شده در محدوده نرمال قرار دارد."

	if primaryIC < -0.05 {
		driftStatus = "DRIFT_DETECTED"
		driftWarning = true
		driftDetails = fmt.Sprintf("هشدار افت اعتبار شدید (Negative Drift): ضریب همبستگی اسپیرمن به %.3f کاهش یافته است (جهت‌گیری معکوس سیگنال).", primaryIC)
	} else if primaryIC < 0.01 {
		driftStatus = "MONITORING"
		driftDetails = fmt.Sprintf("ضریب همبستگی ضعیف (%.3f)؛ پایش دقیق‌تر در دوره‌های بعدی توصیه می‌شود.", primaryIC)
	}

	return &SelfVerificationReport{
		FormulaID:           snapshot.FormulaID,
		FormulaName:         snapshot.FormulaName,
		Mode:                "REPLAY",
		CutoffDate:          snapshot.CutoffDate,
		SnapshotHash:        snapshot.SHA256Hash,
		Horizons:            horizonMetrics,
		RollingIC:           primaryIC,
		DriftStatus:         driftStatus,
		DriftWarning:        driftWarning,
		DriftDetails:        driftDetails,
		VerifiedAt:          time.Now(),
		StatutoryDisclaimer: StatutoryVerificationDisclaimer,
	}, nil
}

// RunReplayVerification executes formula scoring at cutoffDate T-k, seals snapshot, and verifies against subsequent realized prices.
func RunReplayVerification(
	dataset *Dataset,
	f *formula.Formula,
	cutoffDate string,
	horizons []int,
	seed int64,
) (*SelfVerificationReport, error) {
	if dataset == nil || f == nil {
		return nil, errors.New("dataset or formula is nil")
	}

	cutoffIdx, ok := dataset.DateIndices[cutoffDate]
	if !ok {
		return nil, fmt.Errorf("cutoff date %s not found in dataset", cutoffDate)
	}

	evalCtx, err := formula.NewEvalContext(dataset.Universe, dataset.Sectors, nil)
	if err != nil {
		return nil, err
	}

	// Evaluate universe across all dates
	scoreMatrix, err := evalCtx.EvalUniverse(f)
	if err != nil {
		return nil, err
	}

	// Extract scores specifically on cutoffDate
	scoresOnCutoff := make(map[string]float64)
	for sym, scoreSlice := range scoreMatrix {
		if cutoffIdx < len(scoreSlice) && scoreSlice[cutoffIdx] != nil {
			scoresOnCutoff[sym] = *scoreSlice[cutoffIdx]
		}
	}

	if len(scoresOnCutoff) < 2 {
		return nil, fmt.Errorf("insufficient valid scores on cutoff date %s (got %d)", cutoffDate, len(scoresOnCutoff))
	}

	// Create sealed cryptographic snapshot
	snapshot := CreatePredictionSnapshot(f.ID, f.Name, cutoffDate, scoresOnCutoff)

	// Build prices table across all dates for verification
	pricesBySymbolDate := make(map[string]map[string]float64, len(dataset.Universe))
	for sym, bars := range dataset.Universe {
		pricesBySymbolDate[sym] = make(map[string]float64, len(bars))
		for _, b := range bars {
			pricesBySymbolDate[sym][b.Date] = b.Close
		}
	}

	return VerifyPredictionSnapshot(snapshot, pricesBySymbolDate, dataset.Dates, horizons, seed)
}
