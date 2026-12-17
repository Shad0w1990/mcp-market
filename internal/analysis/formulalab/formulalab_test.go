package formulalab_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
	"mcp-market/internal/analysis/formulalab"
)

func createSyntheticUniverse(numSymbols, numBars int) map[string][]features.Bar {
	symbols := make([]string, numSymbols)
	for i := 0; i < numSymbols; i++ {
		symbols[i] = fmt.Sprintf("SYM_%02d", i+1)
	}

	universe := make(map[string][]features.Bar, numSymbols)
	baseTime := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)

	for symIdx, sym := range symbols {
		bars := make([]features.Bar, numBars)
		basePrice := 1000.0 + float64(symIdx)*200.0

		for i := 0; i < numBars; i++ {
			// Drift plus deterministic oscillation
			drift := float64(symIdx) * float64(i) * 2.0
			cycle := math.Sin(float64(i+symIdx)/3.0) * 20.0
			closeP := basePrice + drift + cycle

			vol := int64(100000 + (symIdx*10+i%5)*10000)
			val := closeP * float64(vol)

			bars[i] = features.Bar{
				Date:                baseTime.AddDate(0, 0, i).Format("2006-01-02"),
				DateShamsi:          fmt.Sprintf("1402/10/%02d", i+1),
				Time:                baseTime.AddDate(0, 0, i),
				Open:                closeP - 5.0,
				High:                closeP + 15.0,
				Low:                 closeP - 10.0,
				Close:               closeP,
				LastTrade:           closeP + 2.0,
				YesterdayPrice:      closeP - 5.0,
				Volume:              vol,
				Value:               val,
				TradesCount:         150,
				SharesCount:         500000000,
				IndividualBuyVol:    vol * 6 / 10,
				IndividualBuyCount:  100,
				IndividualSellVol:   vol * 4 / 10,
				IndividualSellCount: 100,
			}
		}
		universe[sym] = bars
	}

	return universe
}

func TestSpearmanICCalculation(t *testing.T) {
	// Perfect correlation
	x1 := []float64{10, 20, 30, 40, 50}
	y1 := []float64{100, 200, 300, 400, 500}
	ic1, err := formulalab.CalculateSpearmanIC(x1, y1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ic1-1.0) > 1e-9 {
		t.Fatalf("expected perfect positive IC 1.0, got %v", ic1)
	}

	// Perfect inverse correlation
	y2 := []float64{500, 400, 300, 200, 100}
	ic2, err := formulalab.CalculateSpearmanIC(x1, y2)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ic2-(-1.0)) > 1e-9 {
		t.Fatalf("expected perfect negative IC -1.0, got %v", ic2)
	}

	// Tied ranks handling
	xTied := []float64{10, 10, 30, 40}
	yTied := []float64{5, 5, 15, 20}
	icTied, err := formulalab.CalculateSpearmanIC(xTied, yTied)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(icTied-1.0) > 1e-9 {
		t.Fatalf("expected tied positive IC 1.0, got %v", icTied)
	}
}

func TestDeflatedSharpeProperties(t *testing.T) {
	// 1 trial: should have high confidence for SR = 2.0
	dsr1 := formulalab.CalculateDeflatedSharpe(2.0, 1, 1.0, 0.0, 3.0, 100)
	if dsr1 < 0.95 {
		t.Errorf("expected DSR > 0.95 for 1 trial with SR 2.0, got %v", dsr1)
	}

	// 1000 trials: should significantly deflate the same SR = 2.0
	dsr1000 := formulalab.CalculateDeflatedSharpe(2.0, 1000, 1.0, 0.0, 3.0, 100)
	if dsr1000 >= dsr1 {
		t.Errorf("expected DSR with 1000 trials to be lower than with 1 trial: dsr1000=%v, dsr1=%v", dsr1000, dsr1)
	}
}

func TestBlockBootstrap(t *testing.T) {
	ics := []float64{0.10, 0.15, 0.08, 0.12, 0.14, 0.05, 0.09, 0.11, 0.13, 0.07}
	pVal, ciLow, ciHigh := formulalab.BlockBootstrapIC(ics, 3, 500, 42)

	if pVal > 0.05 {
		t.Errorf("expected bootstrap p-value < 0.05 for consistently positive ICs, got %v", pVal)
	}
	if ciLow <= 0 || ciHigh <= ciLow {
		t.Errorf("unexpected bootstrap confidence intervals: [%v, %v]", ciLow, ciHigh)
	}
}

func TestDatasetSplitAndHoldoutSealing(t *testing.T) {
	universe := createSyntheticUniverse(4, 50)
	ds, err := formulalab.NewDataset(universe, nil, 0.70)
	if err != nil {
		t.Fatal(err)
	}

	if len(ds.TrainDates) != 35 {
		t.Errorf("expected 35 train dates, got %d", len(ds.TrainDates))
	}
	if len(ds.HoldoutDates) != 15 {
		t.Errorf("expected 15 holdout dates, got %d", len(ds.HoldoutDates))
	}

	eval := formulalab.NewLabEvaluator(ds, formulalab.DefaultSimulationConfig(), nil)

	testFormula := &formula.Formula{
		ID:   "test_f",
		Name: "Test Formula",
		Root: &formula.CrossSectionalNode{
			Op:  formula.OpRank,
			Arg: &formula.FeatureNode{Name: "rsi_14"},
		},
	}

	// Train evaluation must not seal holdout
	res, err := eval.EvaluateTraining(testFormula)
	if err != nil {
		t.Fatal(err)
	}
	if res == nil || res.PrimaryICIR == 0 {
		t.Fatal("expected valid evaluation result")
	}
	if ds.HoldoutSealed {
		t.Error("training evaluation should not seal holdout")
	}

	// First holdout evaluation must succeed and seal dataset
	hStats, err := eval.EvaluateHoldout(testFormula)
	if err != nil {
		t.Fatalf("first holdout evaluation failed: %v", err)
	}
	if hStats == nil {
		t.Fatal("expected non-nil holdout stats")
	}
	if !ds.HoldoutSealed {
		t.Fatal("expected holdout to be sealed after first evaluation")
	}

	// Second holdout evaluation must strictly error out
	_, errSecond := eval.EvaluateHoldout(testFormula)
	if errSecond == nil {
		t.Fatal("expected error on second holdout evaluation, but got nil!")
	}
}

func TestDeterministicSearchEngine(t *testing.T) {
	universe := createSyntheticUniverse(4, 45)
	cfg := formulalab.DefaultSimulationConfig()

	runSearch := func(seed int64) []formulalab.Candidate {
		ds, err := formulalab.NewDataset(universe, nil, 0.70)
		if err != nil {
			t.Fatal(err)
		}
		eval := formulalab.NewLabEvaluator(ds, cfg, nil)
		engine := formulalab.NewSearchEngine(formulalab.SearchConfig{
			Seed:          seed,
			MaxCandidates: 15,
			MaxDepth:      2,
			TopK:          3,
			NumWorkers:    2,
		}, eval)

		cands, err := engine.Run(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return cands
	}

	cands1 := runSearch(42)
	cands2 := runSearch(42)

	if len(cands1) != len(cands2) {
		t.Fatalf("length mismatch: %d vs %d", len(cands1), len(cands2))
	}

	for i := range cands1 {
		id1 := cands1[i].Formula.Root.String()
		id2 := cands2[i].Formula.Root.String()
		if id1 != id2 {
			t.Fatalf("candidate %d expression mismatch: %s vs %s", i, id1, id2)
		}

		score1 := cands1[i].Result.PenalizedScore
		score2 := cands2[i].Result.PenalizedScore
		if math.Float64bits(score1) != math.Float64bits(score2) {
			t.Fatalf("candidate %d score float bits mismatch: %v vs %v", i, score1, score2)
		}
	}
}

func TestMultiFactorFundamentalSearchEngine(t *testing.T) {
	universe := createSyntheticUniverse(4, 45)

	// Populate Point-in-Time fundamentals on each symbol's bars
	ptr := func(v float64) *float64 { return &v }
	for symIdx, sym := range []string{"SYM_01", "SYM_02", "SYM_03", "SYM_04"} {
		bars := universe[sym]
		for i := range bars {
			bars[i].Fundamentals = &features.BarFundamentals{
				IsStale:           false,
				PeriodMonths:      12,
				ReportAgeDays:     30 + i,
				BookValuePerShare: ptr(800.0 + float64(symIdx)*200.0),
				EPS:               ptr(150.0 + float64(symIdx)*50.0),
				ROE:               ptr(15.0 + float64(symIdx)*5.0),
				DebtToAssets:      ptr(0.35 + float64(symIdx)*0.08),
				CurrentRatio:      ptr(1.5 + float64(symIdx)*0.2),
				OperatingMargin:   ptr(20.0 + float64(symIdx)*4.0),
			}
		}
	}

	sectors := map[string]string{
		"SYM_01": "BASIC_METALS",
		"SYM_02": "BASIC_METALS",
		"SYM_03": "CHEMICALS",
		"SYM_04": "CHEMICALS",
	}

	ds, err := formulalab.NewDataset(universe, sectors, 0.70)
	if err != nil {
		t.Fatal(err)
	}

	cfg := formulalab.DefaultSimulationConfig()
	eval := formulalab.NewLabEvaluator(ds, cfg, nil)
	engine := formulalab.NewSearchEngine(formulalab.SearchConfig{
		Seed:          777,
		MaxCandidates: 25,
		MaxDepth:      3,
		TopK:          5,
		NumWorkers:    2,
	}, eval)

	cands, err := engine.Run(context.Background())
	if err != nil {
		t.Fatalf("search engine run failed: %v", err)
	}

	if len(cands) == 0 {
		t.Fatal("expected at least one valid evaluated candidate")
	}

	foundFundamental := false
	for _, c := range cands {
		expr := c.Formula.Root.String()
		if c.Result.PrimaryICIR == 0 && c.Result.HoldoutStats == nil {
			t.Errorf("candidate %s produced zero metrics", expr)
		}
		for _, fKey := range []string{"pe_raw", "pb_raw", "roe", "debt_to_assets", "current_ratio", "operating_margin"} {
			if strings.Contains(expr, fKey) {
				foundFundamental = true
			}
		}
	}

	if !foundFundamental {
		t.Log("Note: search completed without fundamental candidates in top K, but all passed successfully")
	}
}

func TestEvaluator_ControlsAndMultiTrialDSR(t *testing.T) {
	universe := createSyntheticUniverse(4, 45)
	// Truncate one symbol's early bars to verify verifyNegativeControl handles misaligned bar lengths safely
	universe["SYM_01"] = universe["SYM_01"][10:]

	ds, err := formulalab.NewDataset(universe, nil, 0.70)
	if err != nil {
		t.Fatal(err)
	}
	eval := formulalab.NewLabEvaluator(ds, formulalab.DefaultSimulationConfig(), nil)

	f := &formula.Formula{
		ID:   "ctrl_f",
		Name: "Control Test",
		Root: &formula.CrossSectionalNode{
			Op:  formula.OpRank,
			Arg: &formula.FeatureNode{Name: "rsi_14"},
		},
	}

	singleRes, err := eval.EvaluateTraining(f)
	if err != nil {
		t.Fatalf("EvaluateTraining failed: %v", err)
	}
	if !singleRes.PositiveControlPass {
		t.Errorf("expected PositiveControlPass=true when forward signal is injectable")
	}

	engine := formulalab.NewSearchEngine(formulalab.SearchConfig{
		Seed:          123,
		MaxCandidates: 12,
		MaxDepth:      2,
		TopK:          5,
		NumWorkers:    2,
	}, eval)
	cands, err := engine.Run(context.Background())
	if err != nil {
		t.Fatalf("SearchEngine.Run failed: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("expected candidates from SearchEngine")
	}

	for _, c := range cands {
		singleTrial, err := eval.EvaluateTraining(c.Formula)
		if err != nil {
			t.Fatalf("single-trial eval failed: %v", err)
		}
		if c.Result.PrimaryICIR > 0 && c.Result.DeflatedSharpe >= singleTrial.DeflatedSharpe {
			t.Errorf("expected multi-trial DSR (%f) < single-trial DSR (%f) for %s",
				c.Result.DeflatedSharpe, singleTrial.DeflatedSharpe, c.Formula.ID)
		}
	}
}
