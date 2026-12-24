package fundamentals

import (
	"math"
	"testing"
)

func fptr(v float64) *float64 { return &v }

func TestComputeNormalizedMetrics_TTMAndNonRecurring(t *testing.T) {
	cur := &ParsedReport{
		Metadata: ReportMetadata{Symbol: "فولاد", PeriodMonths: 6, PeriodEndDateShamsi: "1405/06/31"},
		ItemMap: map[string]*float64{
			"operating_revenue":       fptr(600),
			"net_income":              fptr(150),
			"non_operating_items":     fptr(30), // one-off gain
			"operating_cash_flow":     fptr(170),
			"total_assets":            fptr(1000),
			"total_equity":            fptr(500),
			"total_current_assets":    fptr(400),
			"total_current_liabilities": fptr(200),
			"long_term_borrowings":    fptr(100),
			"gross_profit":            fptr(250),
			"stated_capital":          fptr(100_000),
		},
	}
	prior12 := &ParsedReport{
		Metadata: ReportMetadata{Symbol: "فولاد", PeriodMonths: 12, PeriodEndDateShamsi: "1404/12/29"},
		ItemMap: map[string]*float64{
			"operating_revenue":   fptr(1000),
			"net_income":          fptr(220),
			"non_operating_items": fptr(20),
		},
	}
	prior6 := &ParsedReport{
		Metadata: ReportMetadata{Symbol: "فولاد", PeriodMonths: 6, PeriodEndDateShamsi: "1404/06/31"},
		ItemMap: map[string]*float64{
			"operating_revenue":         fptr(450),
			"net_income":                fptr(100),
			"non_operating_items":       fptr(10),
			"total_assets":              fptr(950),
			"total_current_assets":      fptr(350),
			"total_current_liabilities": fptr(210),
			"long_term_borrowings":      fptr(120),
			"gross_profit":              fptr(170),
			"stated_capital":            fptr(100_000),
		},
	}

	got := ComputeNormalizedMetrics(cur, prior12, prior6, 20.0, 100, 100)
	if got.Basis != "ttm_computed" {
		t.Fatalf("Basis = %s, want ttm_computed", got.Basis)
	}
	// NetIncomeTTM = 150 + 220 - 100 = 270
	if got.NetIncomeTTM == nil || *got.NetIncomeTTM != 270 {
		t.Fatalf("NetIncomeTTM = %v, want 270", got.NetIncomeTTM)
	}
	// NonOperatingItemsTTM = 30 + 20 - 10 = 40 -> NormalizedNetIncTTM = 230
	if got.NormalizedNetIncTTM == nil || *got.NormalizedNetIncTTM != 230 {
		t.Fatalf("NormalizedNetIncTTM = %v, want 230", got.NormalizedNetIncTTM)
	}
	if got.NormalizedEPS == nil || math.Abs(*got.NormalizedEPS-2.3) > 1e-4 {
		t.Errorf("NormalizedEPS = %v, want 2.3", got.NormalizedEPS)
	}
	if got.Piotroski.MaxScore != 9 || got.Piotroski.AvailableCount == 0 {
		t.Errorf("expected populated Piotroski result, got %+v", got.Piotroski)
	}
	if !got.Piotroski.IsComplete {
		t.Errorf("expected complete 9/9 Piotroski, got %d/9: %+v", got.Piotroski.AvailableCount, got.Piotroski.Signals)
	}
}
