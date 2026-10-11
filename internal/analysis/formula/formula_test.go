package formula_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
)

func generateUniverse() (map[string][]features.Bar, map[string]string) {
	symbols := []string{"FOOLAD", "SHASTA", "KHODRO"}
	sectors := map[string]string{
		"FOOLAD": "METALS",
		"SHASTA": "INVESTMENT",
		"KHODRO": "AUTO",
	}

	universe := make(map[string][]features.Bar)
	baseTime := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)

	for symIdx, sym := range symbols {
		bars := make([]features.Bar, 40)
		for i := 0; i < 40; i++ {
			p := 1000.0 + float64(symIdx)*500.0 + float64(i)*15.0
			vol := int64(100000 * (symIdx + 1))
			bars[i] = features.Bar{
				Date:                baseTime.AddDate(0, 0, i).Format("2006-01-02"),
				DateShamsi:          fmt.Sprintf("1402/10/%02d", i+1),
				Time:                baseTime.AddDate(0, 0, i),
				Open:                p,
				High:                p + 20,
				Low:                 p - 10,
				Close:               p + 5,
				LastTrade:           p + 6,
				YesterdayPrice:      p - 15,
				Volume:              vol,
				Value:               p * float64(vol),
				TradesCount:         100,
				IndividualBuyVol:    vol * 6 / 10,
				IndividualBuyCount:  100,
				IndividualSellVol:   vol * 4 / 10,
				IndividualSellCount: 100,
			}
		}
		universe[sym] = bars
	}

	return universe, sectors
}

func TestParserValidFormulas(t *testing.T) {
	reg := features.DefaultRegistry()

	jsonFormula := `{
		"id": "momentum_cross",
		"name": "SMA Momentum Cross",
		"root": {
			"type": "binary",
			"op": "-",
			"left": {"type": "feature", "name": "sma_20"},
			"right": {"type": "feature", "name": "sma_50"}
		}
	}`

	f, err := formula.ParseFormula([]byte(jsonFormula), reg)
	if err != nil {
		t.Fatalf("unexpected error parsing formula: %v", err)
	}

	if f.ID != "momentum_cross" {
		t.Errorf("expected ID 'momentum_cross', got '%s'", f.ID)
	}
	if f.Root.Type() != formula.NodeBinary {
		t.Errorf("expected root type binary, got '%s'", f.Root.Type())
	}

	refs := formula.ExtractReferencedFeatures(f.Root)
	if len(refs) != 2 || refs[0] != "sma_20" || refs[1] != "sma_50" {
		t.Errorf("unexpected extracted features: %v", refs)
	}
}

func TestParserRejections(t *testing.T) {
	reg := features.DefaultRegistry()

	tests := []struct {
		name string
		json string
	}{
		{
			name: "Unknown operator",
			json: `{"root": {"type": "binary", "op": "INVALID", "left": {"type": "const", "value": 1}, "right": {"type": "const", "value": 2}}}`,
		},
		{
			name: "Unknown feature",
			json: `{"root": {"type": "feature", "name": "non_existent_feature_123"}}`,
		},
		{
			name: "Window size zero",
			json: `{"root": {"type": "series", "op": "lag", "window": 0, "arg": {"type": "feature", "name": "sma_20"}}}`,
		},
		{
			name: "Window size too large",
			json: `{"root": {"type": "series", "op": "lag", "window": 300, "arg": {"type": "feature", "name": "sma_20"}}}`,
		},
		{
			name: "Missing root",
			json: `{"id": "test"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := formula.ParseFormula([]byte(tt.json), reg)
			if err == nil {
				t.Errorf("expected error for case %s, got nil", tt.name)
			}
		})
	}
}

func TestSafeArithmeticAndNullPropagation(t *testing.T) {
	universe, sectors := generateUniverse()
	ctx, err := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	// 1. Division by zero must yield nil (null), never panic or Inf
	divZeroJSON := `{
		"root": {
			"type": "binary",
			"op": "/",
			"left": {"type": "const", "value": 100},
			"right": {"type": "const", "value": 0}
		}
	}`
	fDiv, err := formula.ParseFormula([]byte(divZeroJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	resDiv, err := ctx.EvalUniverse(fDiv)
	if err != nil {
		t.Fatal(err)
	}
	for sym, series := range resDiv {
		for tIdx, v := range series {
			if v != nil {
				t.Errorf("[%s] expected nil for division by zero at t=%d, got %v", sym, tIdx, *v)
			}
		}
	}

	// 2. Sqrt of negative number must yield nil
	sqrtNegJSON := `{
		"root": {
			"type": "unary",
			"op": "sqrt",
			"arg": {"type": "const", "value": -25}
		}
	}`
	fSqrt, err := formula.ParseFormula([]byte(sqrtNegJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	resSqrt, err := ctx.EvalUniverse(fSqrt)
	if err != nil {
		t.Fatal(err)
	}
	for sym, series := range resSqrt {
		for tIdx, v := range series {
			if v != nil {
				t.Errorf("[%s] expected nil for sqrt of negative at t=%d, got %v", sym, tIdx, *v)
			}
		}
	}

	// 3. Log of zero or negative must yield nil
	logNegJSON := `{
		"root": {
			"type": "unary",
			"op": "log",
			"arg": {"type": "const", "value": 0}
		}
	}`
	fLog, err := formula.ParseFormula([]byte(logNegJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	resLog, err := ctx.EvalUniverse(fLog)
	if err != nil {
		t.Fatal(err)
	}
	for sym, series := range resLog {
		for tIdx, v := range series {
			if v != nil {
				t.Errorf("[%s] expected nil for log(0) at t=%d, got %v", sym, tIdx, *v)
			}
		}
	}
}

func TestSeriesOperations(t *testing.T) {
	universe, sectors := generateUniverse()
	ctx, err := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	lagJSON := `{
		"root": {
			"type": "series",
			"op": "lag",
			"window": 2,
			"arg": {"type": "feature", "name": "sma_20"}
		}
	}`
	fLag, err := formula.ParseFormula([]byte(lagJSON), features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	resLag, err := ctx.EvalUniverse(fLag)
	if err != nil {
		t.Fatal(err)
	}

	// Calculate base sma_20
	fBase, _ := formula.ParseFormula([]byte(`{"root": {"type": "feature", "name": "sma_20"}}`), features.DefaultRegistry())
	resBase, _ := ctx.EvalUniverse(fBase)

	for sym := range universe {
		lagSeries := resLag[sym]
		baseSeries := resBase[sym]

		// At t < 2, lag must be nil
		if lagSeries[0] != nil || lagSeries[1] != nil {
			t.Errorf("[%s] expected nil for lag 2 at index 0 and 1", sym)
		}

		// At t >= 2, lagSeries[t] must equal baseSeries[t-2]
		for tIdx := 2; tIdx < len(ctx.Dates); tIdx++ {
			if (lagSeries[tIdx] == nil) != (baseSeries[tIdx-2] == nil) {
				t.Fatalf("[%s] nil mismatch at t=%d", sym, tIdx)
			}
			if lagSeries[tIdx] != nil && baseSeries[tIdx-2] != nil {
				if math.Abs(*lagSeries[tIdx]-*baseSeries[tIdx-2]) > 1e-9 {
					t.Fatalf("[%s] lag mismatch at t=%d: got %v, expected %v",
						sym, tIdx, *lagSeries[tIdx], *baseSeries[tIdx-2])
				}
			}
		}
	}
}

func TestCrossSectionalRankingAndZScore(t *testing.T) {
	universe, sectors := generateUniverse()
	ctx, err := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	rankJSON := `{
		"root": {
			"type": "cross_sectional",
			"op": "rank",
			"arg": {"type": "feature", "name": "sma_20"}
		}
	}`
	fRank, err := formula.ParseFormula([]byte(rankJSON), features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	resRank, err := ctx.EvalUniverse(fRank)
	if err != nil {
		t.Fatal(err)
	}

	// At dates after warmup (e.g. t = 35), all 3 symbols have sma_20.
	// FOOLAD (price ~1000), SHASTA (price ~1500), KHODRO (price ~2000)
	// So FOOLAD rank should be 0.0, SHASTA should be 0.5, KHODRO should be 1.0!
	tCheck := 35
	vFoolad := resRank["FOOLAD"][tCheck]
	vShasta := resRank["SHASTA"][tCheck]
	vKhodro := resRank["KHODRO"][tCheck]

	if vFoolad == nil || vShasta == nil || vKhodro == nil {
		t.Fatalf("expected non-nil ranks at t=%d", tCheck)
	}

	if math.Abs(*vFoolad-0.0) > 1e-6 {
		t.Errorf("expected FOOLAD rank 0.0, got %v", *vFoolad)
	}
	if math.Abs(*vShasta-0.5) > 1e-6 {
		t.Errorf("expected SHASTA rank 0.5, got %v", *vShasta)
	}
	if math.Abs(*vKhodro-1.0) > 1e-6 {
		t.Errorf("expected KHODRO rank 1.0, got %v", *vKhodro)
	}
}

func TestConditionalClip(t *testing.T) {
	universe, sectors := generateUniverse()
	ctx, err := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	clipJSON := `{
		"root": {
			"type": "conditional",
			"op": "clip",
			"arg": {"type": "feature", "name": "buyer_power_ratio"},
			"min": {"type": "const", "value": 0.5},
			"max": {"type": "const", "value": 2.5}
		}
	}`
	fClip, err := formula.ParseFormula([]byte(clipJSON), features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	resClip, err := ctx.EvalUniverse(fClip)
	if err != nil {
		t.Fatal(err)
	}

	for sym, series := range resClip {
		for tIdx, v := range series {
			if v != nil {
				if *v < 0.5 || *v > 2.5 {
					t.Fatalf("[%s] value %v outside clip bounds [0.5, 2.5] at t=%d", sym, *v, tIdx)
				}
			}
		}
	}
}

func TestDeterminism(t *testing.T) {
	universe, sectors := generateUniverse()
	compositeJSON := `{
		"root": {
			"type": "binary",
			"op": "+",
			"left": {
				"type": "cross_sectional",
				"op": "rank",
				"arg": {"type": "feature", "name": "rsi_14"}
			},
			"right": {
				"type": "cross_sectional",
				"op": "rank",
				"arg": {"type": "feature", "name": "buyer_power_ratio"}
			}
		}
	}`

	f, err := formula.ParseFormula([]byte(compositeJSON), features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	ctx1, _ := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	res1, err := ctx1.EvalUniverse(f)
	if err != nil {
		t.Fatal(err)
	}

	ctx2, _ := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	res2, err := ctx2.EvalUniverse(f)
	if err != nil {
		t.Fatal(err)
	}

	for sym := range universe {
		for tIdx := range ctx1.Dates {
			v1 := res1[sym][tIdx]
			v2 := res2[sym][tIdx]
			if (v1 == nil) != (v2 == nil) {
				t.Fatalf("determinism mismatch on nil at sym %s, t=%d", sym, tIdx)
			}
			if v1 != nil && v2 != nil {
				if math.Float64bits(*v1) != math.Float64bits(*v2) {
					t.Fatalf("determinism float bits mismatch at sym %s, t=%d: %v vs %v", sym, tIdx, *v1, *v2)
				}
			}
		}
	}
}

func TestNeutralizeSizeAndSector(t *testing.T) {
	universe, sectors := generateUniverse()
	ctx, err := formula.NewEvalContext(universe, sectors, features.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}

	// Neutralize by size
	fSize := &formula.Formula{
		ID:   "neut_size",
		Name: "Neutralize Size",
		Root: &formula.CrossSectionalNode{
			Op:      formula.OpNeutralize,
			GroupBy: "size",
			Arg: &formula.CrossSectionalNode{
				Op:  formula.OpRank,
				Arg: &formula.FeatureNode{Name: "rsi_14"},
			},
		},
	}

	resSize, err := ctx.EvalUniverse(fSize)
	if err != nil {
		t.Fatalf("size neutralization failed: %v", err)
	}
	if len(resSize) != len(universe) {
		t.Fatalf("expected results for %d symbols, got %d", len(universe), len(resSize))
	}

	// Neutralize by sector_and_size
	fBoth := &formula.Formula{
		ID:   "neut_both",
		Name: "Neutralize Sector and Size",
		Root: &formula.CrossSectionalNode{
			Op:      formula.OpNeutralize,
			GroupBy: "sector_and_size",
			Arg: &formula.CrossSectionalNode{
				Op:  formula.OpRank,
				Arg: &formula.FeatureNode{Name: "rsi_14"},
			},
		},
	}

	resBoth, err := ctx.EvalUniverse(fBoth)
	if err != nil {
		t.Fatalf("sector_and_size neutralization failed: %v", err)
	}
	if len(resBoth) != len(universe) {
		t.Fatalf("expected results for %d symbols, got %d", len(universe), len(resBoth))
	}
}
