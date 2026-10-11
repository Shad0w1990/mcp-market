package events

import (
	"context"
	"testing"
)

func TestEngine_GenerateReport(t *testing.T) {
	eng := NewEngine()
	ctx := context.Background()

	report := eng.GenerateReport(ctx)
	if len(report.Studies) == 0 {
		t.Errorf("expected studies in report, got 0")
	}
	if len(report.ActiveRiskFlags) == 0 {
		t.Errorf("expected active risk flags, got 0")
	}
	if len(report.RecentEvents) == 0 {
		t.Errorf("expected recent events, got 0")
	}
	if report.StatutoryDisclaimer == "" {
		t.Errorf("expected non-empty statutory disclaimer")
	}
}

func TestEngine_RiskFlags(t *testing.T) {
	eng := NewEngine()
	ctx := context.Background()

	flags := eng.GetRiskFlags(ctx)
	if len(flags) == 0 {
		t.Fatalf("expected at least 1 risk flag")
	}

	for _, f := range flags {
		// Strict regulatory guard: risk flags are strictly for stress-test scenarios, never direct scoring
		if !f.IsStressTestOnly {
			t.Errorf("flag %s MUST have IsStressTestOnly=true", f.ID)
		}
		if f.EstimatedMarketShockPct >= 0 {
			t.Errorf("flag %s should have negative stress shock percentage, got %f", f.ID, f.EstimatedMarketShockPct)
		}
	}
}

func TestEngine_SampleWarning(t *testing.T) {
	eng := NewEngine()
	ctx := context.Background()

	report := eng.GenerateReport(ctx)
	hasSampleWarning := false
	for _, s := range report.Studies {
		if s.EventCount < 10 && s.SampleWarning != "" {
			hasSampleWarning = true
			break
		}
	}

	if !hasSampleWarning {
		t.Errorf("expected sample warning for event studies with small sample sizes")
	}
}
