package screener

import (
	"math"
	"testing"
)

func TestEngine_WinsorizedPercentileMissingAndTopN(t *testing.T) {
	universe := []SymbolData{
		{Symbol: "A", Value: 100, Metrics: map[string]float64{"pe_ratio": 5, "rsi_14": 60}},
		{Symbol: "B", Value: 100, Metrics: map[string]float64{"pe_ratio": 8, "rsi_14": 55}},
		{Symbol: "C", Value: 100, Metrics: map[string]float64{"pe_ratio": 10, "rsi_14": 50}},
		{Symbol: "D", Value: 100, Metrics: map[string]float64{"pe_ratio": 500, "rsi_14": 45}}, // extreme outlier
		{
			Symbol:          "E",
			Value:           100,
			Metrics:         map[string]float64{"pe_ratio": 6, "rsi_14": 58},
			MissingOrWarmup: []string{"piotroski_f_score"},
		},
	}

	eng := NewEngine()
	cfg := ScreenerConfig{
		Normalization: "winsorized",
		TopN:          3,
		Ranking: []RankingFactor{
			{Field: "pe_ratio", Weight: 1.0, HigherIsBetter: false},
			{Field: "rsi_14", Weight: 1.0, HigherIsBetter: true},
			{Field: "piotroski_f_score", Weight: 1.0, HigherIsBetter: true},
		},
	}

	res, err := eng.Screen(universe, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.PassedCount != 5 {
		t.Fatalf("PassedCount = %d, want 5", res.PassedCount)
	}
	if len(res.Results) != 3 {
		t.Fatalf("TopN truncated length = %d, want 3", len(res.Results))
	}
	if res.Results[0].Symbol != "A" {
		t.Errorf("rank 1 = %s, want A", res.Results[0].Symbol)
	}
	if math.Abs(res.Results[0].FactorCoverage-0.6667) > 0.01 {
		t.Errorf("FactorCoverage = %v, want ~0.6667", res.Results[0].FactorCoverage)
	}
	if len(res.Results[0].MissingFactors) != 1 || res.Results[0].MissingFactors[0] != "piotroski_f_score" {
		t.Errorf("MissingFactors = %v, want [piotroski_f_score]", res.Results[0].MissingFactors)
	}

	// Percentile normalization check
	cfg.Normalization = "percentile"
	cfg.TopN = 0
	resP, err := eng.Screen(universe, cfg)
	if err != nil {
		t.Fatalf("percentile screen error: %v", err)
	}
	if resP.Results[0].Symbol != "A" {
		t.Errorf("percentile rank 1 = %s, want A", resP.Results[0].Symbol)
	}
}
