package formulalab_test

import (
	"testing"

	"mcp-market/internal/analysis/formula"
	"mcp-market/internal/analysis/formulalab"
)

func TestLifecycleStateMachineAndOwnerAuthorization(t *testing.T) {
	lm := formulalab.NewLifecycleManager()

	f := &formula.Formula{
		ID:   "f_alpha_01",
		Name: "Alpha Value Momentum",
		Root: &formula.CrossSectionalNode{
			Op:  formula.OpRank,
			Arg: &formula.FeatureNode{Name: "pe_raw"},
		},
	}

	mf, err := lm.Register(f)
	if err != nil {
		t.Fatal(err)
	}
	if mf.Status != formulalab.StatusProposed {
		t.Fatalf("expected status proposed, got %s", mf.Status)
	}

	// 1. Proposed -> Screened
	if err := lm.Transition("f_alpha_01", formulalab.StatusScreened, "system"); err != nil {
		t.Fatalf("transition to screened failed: %v", err)
	}

	// 2. Screened -> Validated
	if err := lm.Transition("f_alpha_01", formulalab.StatusValidated, "system"); err != nil {
		t.Fatalf("transition to validated failed: %v", err)
	}

	// 3. Validated -> HoldoutPassed
	if err := lm.Transition("f_alpha_01", formulalab.StatusHoldoutPassed, "system"); err != nil {
		t.Fatalf("transition to holdout_passed failed: %v", err)
	}

	// 4. HoldoutPassed -> PaperTracking
	if err := lm.Transition("f_alpha_01", formulalab.StatusPaperTracking, "system"); err != nil {
		t.Fatalf("transition to paper_tracking failed: %v", err)
	}

	// 5. Try jumping to AwaitingApproval prematurely before min paper days (should fail)
	if err := lm.Transition("f_alpha_01", formulalab.StatusAwaitingApproval, "system"); err == nil {
		t.Fatal("expected error jumping to awaiting_approval prematurely, but got nil!")
	}

	// Simulate 10 paper days
	for i := 0; i < 10; i++ {
		if err := lm.IncrementPaperDay("f_alpha_01"); err != nil {
			t.Fatalf("increment paper day %d failed: %v", i, err)
		}
	}

	// Now status should have automatically transitioned to AwaitingApproval
	mf, _ = lm.Get("f_alpha_01")
	if mf.Status != formulalab.StatusAwaitingApproval {
		t.Fatalf("expected awaiting_approval after 10 paper days, got %s", mf.Status)
	}

	// 6. Security & Policy: Unauthorized activation attempt by LLM or non-owner MUST FAIL
	errUnauthorized := lm.Transition("f_alpha_01", formulalab.StatusActive, "llm_agent")
	if errUnauthorized == nil {
		t.Fatal("CRITICAL SECURITY FLAW: Non-owner actor was able to activate a formula!")
	}

	// 7. Legitimate activation by Project Owner MUST SUCCEED
	if err := lm.Transition("f_alpha_01", formulalab.StatusActive, "owner"); err != nil {
		t.Fatalf("owner activation failed: %v", err)
	}

	mf, _ = lm.Get("f_alpha_01")
	if mf.Status != formulalab.StatusActive {
		t.Fatalf("expected status active, got %s", mf.Status)
	}
	if mf.ActivatedAt == nil {
		t.Fatal("expected non-nil ActivatedAt timestamp")
	}

	// 8. Record Daily Runs and verify Active Lock
	run := formulalab.DailyRun{
		FormulaID: "f_alpha_01",
		Date:      "1402/10/01",
		SymbolScores: map[string]float64{
			"FOOLAD": 1.25,
			"SHASTA": 0.85,
		},
		TopDecile: []string{"FOOLAD"},
	}

	dailyIC := 0.12
	mf.ValidationResult = &formulalab.EvaluationResult{
		PrimaryICIR: 0.15,
	}

	if err := lm.RecordDailyRun(run, &dailyIC); err != nil {
		t.Fatalf("record daily run failed: %v", err)
	}

	runs := lm.ListRuns("f_alpha_01")
	if len(runs) != 1 {
		t.Fatalf("expected 1 run, got %d", len(runs))
	}

	// 9. Drift monitoring check
	badIC := -0.05
	run2 := formulalab.DailyRun{
		FormulaID: "f_alpha_01",
		Date:      "1402/10/02",
	}
	_ = lm.RecordDailyRun(run2, &badIC)
	mf, _ = lm.Get("f_alpha_01")
	if !mf.DriftWarning {
		t.Error("expected drift warning for severe negative IC")
	}

	// 10. Owner retirement
	if err := lm.Transition("f_alpha_01", formulalab.StatusRetired, "owner"); err != nil {
		t.Fatalf("owner retirement failed: %v", err)
	}

	mf, _ = lm.Get("f_alpha_01")
	if mf.Status != formulalab.StatusRetired {
		t.Fatalf("expected status retired, got %s", mf.Status)
	}

	// 11. Cannot transition out of retired (terminal state)
	if err := lm.Transition("f_alpha_01", formulalab.StatusActive, "owner"); err == nil {
		t.Fatal("expected error transitioning out of retired, got nil")
	}
}
