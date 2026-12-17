package research

import (
	"testing"

	"mcp-market/internal/analysis/backtest"
	"mcp-market/internal/analysis/features"
)

func TestValidateHypothesis(t *testing.T) {
	reg := features.DefaultRegistry()

	// 1. Valid hypothesis
	validHyp := &ResearchHypothesis{
		ID:               "hyp_01",
		Title:            "فرضیه تقاطع میانگین متحرک",
		Rationale:        "بررسی سیگنال مومنتوم در نمادهای بازار اول",
		RequiredFeatures: []string{"sma_20"},
		FormulaASTJSON:   `{"id":"f1","root":{"type":"feature","name":"sma_20"}}`,
		Parameters:       map[string]float64{"period": 20},
	}

	form, err := ValidateHypothesis(validHyp, reg)
	if err != nil {
		t.Fatalf("expected valid hypothesis to pass, got err: %v", err)
	}
	if form.Root == nil {
		t.Errorf("expected non-nil root node")
	}

	// 2. Invalid hypothesis: unregistered feature
	badFeatureHyp := &ResearchHypothesis{
		ID:               "hyp_bad_feat",
		Title:            "ویژگی نامعتبر",
		Rationale:        "تست اعتبارسنجی",
		RequiredFeatures: []string{"non_existent_feature_123"},
		FormulaASTJSON:   `{"id":"f2","root":{"type":"feature","name":"sma_20"}}`,
	}
	_, err = ValidateHypothesis(badFeatureHyp, reg)
	if err == nil {
		t.Errorf("expected rejection of non-existent feature")
	}

	// 3. Invalid hypothesis: malformed JSON AST
	malformedHyp := &ResearchHypothesis{
		ID:             "hyp_malformed",
		Title:          "فرم گرامری خراب",
		Rationale:      "تست گرامر",
		FormulaASTJSON: `{"root": {invalid json`,
	}
	_, err = ValidateHypothesis(malformedHyp, reg)
	if err == nil {
		t.Errorf("expected rejection of malformed JSON AST")
	}
}

func TestApproveByOwner(t *testing.T) {
	h := &ResearchHypothesis{
		ID:            "hyp_auth_test",
		Title:         "تست مجوز مالک",
		OwnerApproved: false,
	}

	if h.OwnerApproved {
		t.Errorf("hypothesis must not be pre-approved")
	}

	err := h.ApproveByOwner()
	if err != nil {
		t.Fatalf("first approval failed: %v", err)
	}
	if !h.OwnerApproved {
		t.Errorf("expected OwnerApproved=true after approval")
	}
	if h.ApprovedAt == nil {
		t.Errorf("expected non-nil ApprovedAt timestamp")
	}

	// Second approval attempt should error out
	err = h.ApproveByOwner()
	if err == nil {
		t.Errorf("expected error on duplicate approval")
	}
}

func TestWalkForwardRunner(t *testing.T) {
	// Generate 120 days of synthetic data
	symbols := []string{"FOOLAD", "FAMELI", "KHODRO"}
	universe := backtest.GenerateRandomWalkUniverse(symbols, 120, 5000, 0.25, 1234)

	cfg := WalkForwardConfig{
		TrainWindowDays: 40,
		TestWindowDays:  20,
		StepDays:        20,
		FeeModel:        backtest.DefaultFeeModel(),
		InitialCapital:  1_000_000_000,
		MaxPositions:    3,
	}

	hyp := &ResearchHypothesis{
		ID:    "hyp_wf_test",
		Title: "آزمون پیشرو الگوریتم SMA",
		Parameters: map[string]float64{
			"fast_period": 5,
			"slow_period": 15,
		},
	}

	strat := backtest.ResolveStrategy("sma_crossover")
	runner := NewWalkForwardRunner(cfg.FeeModel)

	res, err := runner.Run(cfg, hyp, universe, strat)
	if err != nil {
		t.Fatalf("walk-forward run failed: %v", err)
	}

	if len(res.Windows) == 0 {
		t.Fatalf("expected non-empty walk-forward windows")
	}

	if res.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer in walk-forward result")
	}

	for _, w := range res.Windows {
		if w.TrainStartDate == "" || w.TestStartDate == "" {
			t.Errorf("expected valid window dates in window %d", w.WindowIndex)
		}
	}

	// Verify baseline comparison
	baselines := CompareWithBaselines(res, universe)
	if len(baselines) < 3 {
		t.Errorf("expected at least 3 baseline comparisons, got %d", len(baselines))
	}
	for _, b := range baselines {
		if b.IsEstimated {
			t.Errorf("expected real computed baseline for %s, got IsEstimated=true", b.ID)
		}
	}
}
