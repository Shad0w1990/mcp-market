package events

import (
	"testing"
	"time"
)

func TestAssessSystemicRisk_ExcludesStaleAndUnverified(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	rep := AssessSystemicRisk(SystemicRiskInput{
		Now: now,
		Events: []EventCard{
			{
				ID:           "evt_unverified",
				Title:        "Rumor headline",
				Category:     CatGeopoliticalStress,
				AnnouncedAt:  now.Add(-2 * time.Hour),
				Verification: VerificationReported,
			},
		},
		MacroAxes: []MacroAxisInput{
			{ID: "INTERBANK_RATE", Value: 23.85, Unit: "%", DataStatus: "stale", Source: "baseline"},
			{ID: "USD_FREE", Value: 650000, ChangePct: 0.2, Unit: "IRR", DataStatus: "live", Source: "tgju"},
		},
		Breadth: &BreadthSnapshot{
			SellingPressure: 20,
			PressureLabel:   PressureLow,
		},
	})

	if len(rep.UnverifiedEvents) != 1 || len(rep.ActiveEvents) != 0 {
		t.Fatalf("expected 1 unverified and 0 active events, got %d/%d", len(rep.UnverifiedEvents), len(rep.ActiveEvents))
	}
	if rep.HighRiskFlag {
		t.Errorf("unverified rumor + stale baseline must not escalate to high risk; got score=%v level=%s", rep.RiskScore, rep.RiskLevel)
	}
	foundStaleGap := false
	for _, g := range rep.DataGaps {
		if len(g) > 0 && g[:14] == "INTERBANK_RATE" {
			foundStaleGap = true
		}
	}
	if !foundStaleGap {
		t.Errorf("expected INTERBANK_RATE stale gap, got %v", rep.DataGaps)
	}
}
