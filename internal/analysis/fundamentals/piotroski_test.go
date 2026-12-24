package fundamentals_test

import (
	"testing"

	"mcp-market/internal/analysis/fundamentals"
)

func makeReport(months int, items map[string]float64) *fundamentals.ParsedReport {
	m := make(map[string]*float64, len(items))
	for k, v := range items {
		val := v
		m[k] = &val
	}
	return &fundamentals.ParsedReport{
		Metadata: fundamentals.ReportMetadata{Symbol: "فولاد", PeriodMonths: months},
		ItemMap:  m,
	}
}

func TestComputePiotroskiFScore_AllPass(t *testing.T) {
	prev := makeReport(12, map[string]float64{
		"net_income":                100,
		"operating_cash_flow":       120,
		"total_assets":              1000,
		"long_term_borrowings":      200,
		"total_current_assets":      400,
		"total_current_liabilities": 250,
		"gross_profit":              300,
		"operating_revenue":         1000,
		"stated_capital":            500,
	})
	cur := makeReport(12, map[string]float64{
		"net_income":                150,
		"operating_cash_flow":       200,
		"total_assets":              1100,
		"long_term_borrowings":      180,
		"total_current_assets":      500,
		"total_current_liabilities": 250,
		"gross_profit":              420,
		"operating_revenue":         1200,
		"stated_capital":            500,
	})
	got := fundamentals.ComputePiotroskiFScore(cur, prev, 1000, 1000)
	if !got.IsComplete || got.AvailableCount != 9 || got.Score != 9 {
		t.Fatalf("got score=%d avail=%d complete=%v want 9/9/true", got.Score, got.AvailableCount, got.IsComplete)
	}
}

func TestComputePiotroskiFScore_PartialWithoutPrev(t *testing.T) {
	cur := makeReport(12, map[string]float64{
		"net_income":          100,
		"operating_cash_flow": 50,
		"total_assets":        1000,
	})
	got := fundamentals.ComputePiotroskiFScore(cur, nil, 0, 0)
	if got.IsComplete {
		t.Fatalf("expected incomplete result without prior report")
	}
	if got.AvailableCount != 3 || got.Score != 2 {
		t.Fatalf("got score=%d avail=%d want 2/3 (ROA+, OCF+, OCF<=NI)", got.Score, got.AvailableCount)
	}
}
