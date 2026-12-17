package formulalab

import (
	"fmt"
	"testing"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
)

func TestCreatePredictionSnapshot_HashIntegrity(t *testing.T) {
	scores := map[string]float64{
		"فولاد": 1.85,
		"فملی":  2.40,
		"شپنا":  0.95,
		"خساپا": 1.20,
		"وبملت": 3.10,
	}

	snap1 := CreatePredictionSnapshot("form_01", "Formula 1", "2025-06-15", scores)
	snap2 := CreatePredictionSnapshot("form_01", "Formula 1", "2025-06-15", scores)

	if snap1.SHA256Hash == "" || len(snap1.SHA256Hash) != 64 {
		t.Fatalf("expected valid 64-char sha256 hash, got %s", snap1.SHA256Hash)
	}

	if snap1.SHA256Hash != snap2.SHA256Hash {
		t.Errorf("expected deterministic hash across identical runs, got %s vs %s", snap1.SHA256Hash, snap2.SHA256Hash)
	}

	if len(snap1.TopDecileSymbols) == 0 {
		t.Errorf("expected non-empty top decile symbols")
	}
	if len(snap1.BottomDecileSymbols) == 0 {
		t.Errorf("expected non-empty bottom decile symbols")
	}

	// وبملت has the highest score (3.10), so it should be in top decile
	if snap1.TopDecileSymbols[0] != "وبملت" {
		t.Errorf("expected وبملت in top decile, got %s", snap1.TopDecileSymbols[0])
	}
	// شپنا has lowest score (0.95), so it should be in bottom decile
	if snap1.BottomDecileSymbols[0] != "شپنا" {
		t.Errorf("expected شپنا in bottom decile, got %s", snap1.BottomDecileSymbols[0])
	}
}

func TestVerifyPredictionSnapshot_HorizonsAndMetrics(t *testing.T) {
	scores := map[string]float64{
		"SYM_A": 1.0,
		"SYM_B": 2.0,
		"SYM_C": 3.0,
		"SYM_D": 4.0,
		"SYM_E": 5.0,
	}

	snap := CreatePredictionSnapshot("test_f", "Test Formula", "2025-01-05", scores)

	dates := []string{
		"2025-01-01", "2025-01-02", "2025-01-03", "2025-01-04", "2025-01-05", // Cutoff date is index 4
		"2025-01-06", "2025-01-07", "2025-01-08", "2025-01-09", "2025-01-10",
	}

	// Perfectly correlated forward prices: higher score symbols have higher returns
	prices := map[string]map[string]float64{
		"SYM_A": {"2025-01-05": 1000, "2025-01-06": 1010, "2025-01-08": 1020, "2025-01-10": 1030},
		"SYM_B": {"2025-01-05": 1000, "2025-01-06": 1020, "2025-01-08": 1040, "2025-01-10": 1060},
		"SYM_C": {"2025-01-05": 1000, "2025-01-06": 1030, "2025-01-08": 1060, "2025-01-10": 1090},
		"SYM_D": {"2025-01-05": 1000, "2025-01-06": 1040, "2025-01-08": 1080, "2025-01-10": 1120},
		"SYM_E": {"2025-01-05": 1000, "2025-01-06": 1050, "2025-01-08": 1100, "2025-01-10": 1150},
	}

	horizons := []int{1, 3, 5}
	report, err := VerifyPredictionSnapshot(snap, prices, dates, horizons, 42)
	if err != nil {
		t.Fatalf("verification failed: %v", err)
	}

	if len(report.Horizons) != 3 {
		t.Fatalf("expected 3 horizons verified, got %d", len(report.Horizons))
	}

	m1 := report.Horizons[1]
	if m1.SpearmanCorrelation < 0.99 {
		t.Errorf("expected near 1.0 Spearman correlation for monotonically rising returns, got %f", m1.SpearmanCorrelation)
	}
	if m1.TopDecileReturnPct <= m1.BottomDecileReturnPct {
		t.Errorf("expected top decile return (%f) > bottom decile (%f)", m1.TopDecileReturnPct, m1.BottomDecileReturnPct)
	}
	if report.DriftStatus != "HEALTHY" {
		t.Errorf("expected HEALTHY drift status, got %s", report.DriftStatus)
	}
}

func TestVerifyPredictionSnapshot_DriftWarning(t *testing.T) {
	// Negative correlation: high score predicts negative forward return
	scores := map[string]float64{
		"SYM_1": 1.0,
		"SYM_2": 2.0,
		"SYM_3": 3.0,
		"SYM_4": 4.0,
		"SYM_5": 5.0,
	}

	snap := CreatePredictionSnapshot("drift_f", "Drifting Formula", "2025-02-01", scores)

	dates := []string{"2025-02-01", "2025-02-02", "2025-02-04", "2025-02-06"}
	prices := map[string]map[string]float64{
		"SYM_1": {"2025-02-01": 1000, "2025-02-02": 1100, "2025-02-04": 1200},
		"SYM_2": {"2025-02-01": 1000, "2025-02-02": 1050, "2025-02-04": 1100},
		"SYM_3": {"2025-02-01": 1000, "2025-02-02": 1000, "2025-02-04": 1000},
		"SYM_4": {"2025-02-01": 1000, "2025-02-02": 950, "2025-02-04": 900},
		"SYM_5": {"2025-02-01": 1000, "2025-02-02": 900, "2025-02-04": 800},
	}

	report, err := VerifyPredictionSnapshot(snap, prices, dates, []int{1, 3}, 42)
	if err != nil {
		t.Fatalf("verification failed: %v", err)
	}

	if !report.DriftWarning {
		t.Errorf("expected DriftWarning=true on strong negative correlation")
	}
	if report.DriftStatus != "DRIFT_DETECTED" {
		t.Errorf("expected DRIFT_DETECTED status, got %s", report.DriftStatus)
	}
}

func TestRunReplayVerification(t *testing.T) {
	// Build minimal dataset
	symbols := []string{"SYM_X", "SYM_Y", "SYM_Z"}
	universe := make(map[string][]features.Bar)

	for _, sym := range symbols {
		var bars []features.Bar
		for d := 1; d <= 30; d++ {
			dateStr := fmt.Sprintf("2025-03-%02d", d)
			bars = append(bars, features.Bar{
				Date:   dateStr,
				Close:  float64(5000 + d*10),
				Open:   float64(5000 + d*10),
				Volume: 100000,
			})
		}
		universe[sym] = bars
	}

	ds, err := NewDataset(universe, map[string]string{"SYM_X": "SEC1", "SYM_Y": "SEC1", "SYM_Z": "SEC2"}, 0.7)
	if err != nil {
		t.Fatalf("dataset creation failed: %v", err)
	}

	// Formula: returns close price
	form := &formula.Formula{
		ID:   "f_test_replay",
		Name: "Test Close Replay",
		Root: &formula.FeatureNode{
			Name: "sma_20",
		},
	}

	cutoffDate := ds.Dates[22] // Choose a date with forward dates available
	report, err := RunReplayVerification(ds, form, cutoffDate, []int{1, 3, 5}, 42)
	if err != nil {
		t.Fatalf("RunReplayVerification failed: %v", err)
	}

	if report.SnapshotHash == "" {
		t.Errorf("expected sealed snapshot hash in report")
	}
	if len(report.Horizons) == 0 {
		t.Errorf("expected verified horizons in report")
	}
}

func TestCreatePredictionSnapshot_DeterministicTiedFractionalRanks(t *testing.T) {
	scores := map[string]float64{
		"SYM_B": 1.0,
		"SYM_A": 1.0,
		"SYM_C": 2.5,
		"SYM_D": 2.5,
	}

	first := CreatePredictionSnapshot("tied_f", "Tied Formula", "2025-04-01", scores)
	for i := 0; i < 20; i++ {
		snap := CreatePredictionSnapshot("tied_f", "Tied Formula", "2025-04-01", scores)
		if snap.SHA256Hash != first.SHA256Hash {
			t.Fatalf("non-deterministic snapshot hash on iteration %d: %s vs %s", i, snap.SHA256Hash, first.SHA256Hash)
		}
	}

	if first.Rankings["SYM_A"] != 1.5 || first.Rankings["SYM_B"] != 1.5 {
		t.Errorf("expected fractional average rank 1.5 for tied lowest scores, got A=%v B=%v", first.Rankings["SYM_A"], first.Rankings["SYM_B"])
	}
	if first.Rankings["SYM_C"] != 3.5 || first.Rankings["SYM_D"] != 3.5 {
		t.Errorf("expected fractional average rank 3.5 for tied highest scores, got C=%v D=%v", first.Rankings["SYM_C"], first.Rankings["SYM_D"])
	}
}
