package macro

import (
	"context"
	"testing"
	"time"
)

func TestMemoryProvider_GetSnapshot(t *testing.T) {
	p := NewMemoryProvider()
	ctx := context.Background()

	snapshot, err := p.GetSnapshot(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(snapshot.Indicators) < 8 {
		t.Errorf("expected at least 8 macro indicators, got %d", len(snapshot.Indicators))
	}

	if len(snapshot.CandidateFeatureKeys) < 8 {
		t.Errorf("expected candidate feature keys, got %d", len(snapshot.CandidateFeatureKeys))
	}

	if snapshot.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer to be non-empty")
	}

	foundUSD := false
	for _, ind := range snapshot.Indicators {
		if ind.ID == "USD_FREE" {
			foundUSD = true
			if ind.Value <= 0 {
				t.Errorf("expected USD_FREE value > 0, got %f", ind.Value)
			}
			if ind.Source == "" {
				t.Errorf("expected USD_FREE source to be documented")
			}
			if !ind.IsAvailable {
				t.Errorf("expected USD_FREE to be available")
			}
		}
	}
	if !foundUSD {
		t.Errorf("expected USD_FREE indicator in snapshot")
	}
}

func TestMemoryProvider_GetHistory(t *testing.T) {
	p := NewMemoryProvider()
	ctx := context.Background()

	// 1. Success case
	series, err := p.GetHistory(ctx, "BRENT_OIL", 10)
	if err != nil {
		t.Fatalf("GetHistory failed: %v", err)
	}
	if series.IndicatorID != "BRENT_OIL" {
		t.Errorf("expected BRENT_OIL, got %s", series.IndicatorID)
	}
	if len(series.Points) != 10 {
		t.Errorf("expected 10 points due to limit, got %d", len(series.Points))
	}

	// 2. Not found case
	_, errNotFound := p.GetHistory(ctx, "NON_EXISTENT", 10)
	if errNotFound == nil {
		t.Errorf("expected error for non-existent indicator")
	}
}

func TestCalculateTradingSessionEffective(t *testing.T) {
	tehranLoc := time.FixedZone("Asia/Tehran", 3*3600+1800)

	// Morning at 10:00 -> SAME_DAY
	morning := time.Date(2026, 10, 12, 10, 0, 0, 0, tehranLoc)
	if res := CalculateTradingSessionEffective(morning, 12, 30); res != "SAME_DAY" {
		t.Errorf("expected SAME_DAY for 10:00, got %s", res)
	}

	// Afternoon at 15:00 -> NEXT_TRADING_SESSION
	afternoon := time.Date(2026, 10, 12, 15, 0, 0, 0, tehranLoc)
	if res := CalculateTradingSessionEffective(afternoon, 12, 30); res != "NEXT_TRADING_SESSION" {
		t.Errorf("expected NEXT_TRADING_SESSION for 15:00, got %s", res)
	}
}
