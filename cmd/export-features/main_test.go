package main

import (
	"math"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/provider/tsetmc"
)

func TestBuildSymbolRowsBandSwitchAndNoLeak(t *testing.T) {
	start := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	n := 80
	recs := make([]tsetmc.HistoryDailyRecord, 0, n)
	price := 10000.0
	d := start
	for len(recs) < n {
		// Jump right across the 2026-12-21 -> 2026-12-22 band schedule boundary.
		if len(recs) == n-2 {
			d = time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
		} else if len(recs) == n-1 {
			d = time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
		}
		prev := price
		price *= 1.01
		// Inject one unexplained corporate-action-like drop at bar 40.
		if len(recs) == 40 {
			price *= 0.65
		}
		recs = append(recs, tsetmc.HistoryDailyRecord{
			DateGregorian:  d.Format("2006-01-02"),
			DateShamsi:     "1405/09/01",
			FirstPrice:     prev,
			MaxPrice:       price * 1.005,
			MinPrice:       prev * 0.995,
			ClosingPrice:   price,
			LastTradePrice: price,
			YesterdayPrice: prev,
			TradeVolume:    1_000_000,
			TradeValue:     1_000_000 * price,
			TradeCount:     500,
		})
		d = d.AddDate(0, 0, 1)
	}

	it := tsetmc.MarketWatchItem{
		InsCode:     "12345",
		Symbol:      "TEST",
		SectorCode:  "27",
		PE:          7.5,
		TotalShares: 1_000_000_000,
	}

	rows := buildSymbolRows(it, recs, nil, nil, map[string]IndexRow{}, features.DefaultRegistry())
	if len(rows) != n {
		t.Fatalf("expected %d rows, got %d", n, len(rows))
	}

	// Band schedule check: 2026-12-21 = ±3%, 2026-12-22 = ±5%.
	if rows[n-2].BandPctAtT != 0.03 {
		t.Fatalf("expected band 0.03 on %s, got %v", rows[n-2].Date, rows[n-2].BandPctAtT)
	}
	if rows[n-1].BandPctAtT != 0.05 {
		t.Fatalf("expected band 0.05 on %s, got %v", rows[n-1].Date, rows[n-1].BandPctAtT)
	}

	// Unexplained gap at bar 40 must be flagged.
	if rows[40].GapFlag != 1 {
		t.Fatalf("expected GapFlag=1 on injected -35%% jump")
	}

	// PE snapshot must NOT leak backwards onto historical bars.
	if rows[n-2].PE != nil {
		t.Fatalf("expected nil PE on historical bar to prevent lookahead leakage")
	}
	if rows[n-1].PE == nil || *rows[n-1].PE != 7.5 {
		t.Fatalf("expected PE=7.5 on latest bar only")
	}

	// Raw price and forward-only features must never appear.
	last := rows[n-1].Features
	for _, banned := range []string{"orderbook_spread_eod", "sma_20", "sma_50", "rolling_vwap_20", "momentum_12_1", "buyer_power_ratio"} {
		if _, ok := last[banned]; ok {
			t.Fatalf("unexpected feature %q in export (banned or missing client-type)", banned)
		}
	}

	// Dimensionless ratios must be computed on warmed-up final bar.
	for _, req := range []string{"close_to_sma20_pct", "ma_cross_20_50", "close_to_vwap20_pct", "atr_14_pct", "rsi_14", "censored_vol_60"} {
		v, ok := last[req]
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("missing or invalid required feature %q", req)
		}
	}
}
