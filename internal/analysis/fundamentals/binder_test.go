package fundamentals_test

import (
	"math"
	"testing"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/fundamentals"
)

func createSampleParsedReport(tracingNo int64, symbol, pubDateTime, endDateShamsi string, periodMonths int, totAssets, totLiab, totEquity, netIncome, rev float64) *fundamentals.ParsedReport {
	itemsMap := map[string]*float64{
		"total_assets":        &totAssets,
		"total_liabilities":   &totLiab,
		"total_equity":        &totEquity,
		"capital":             ptrFloat(1000000000000.0), // 1 Trillion capital = 1 Billion shares
		"operating_revenue":   &rev,
		"net_income":          &netIncome,
		"current_assets":      ptrFloat(totAssets * 0.4),
		"current_liabilities": ptrFloat(totLiab * 0.5),
	}

	var items []fundamentals.LineItem
	for k, v := range itemsMap {
		items = append(items, fundamentals.LineItem{
			CanonicalKey: k,
			ValueRials:   v,
		})
	}

	return &fundamentals.ParsedReport{
		Metadata: fundamentals.ReportMetadata{
			TracingNo:           tracingNo,
			Symbol:              symbol,
			CompanyName:         "فولاد مبارکه اصفهان",
			PublishDateTime:     pubDateTime,
			PeriodEndDateShamsi: endDateShamsi,
			PeriodMonths:        periodMonths,
			IsAudited:           false,
			IsConsolidated:      true,
		},
		IsValid: true,
		Items:   items,
		ItemMap: itemsMap,
	}
}

func ptrFloat(v float64) *float64 {
	return &v
}

func TestPopulateBarsFundamentalsPointInTime(t *testing.T) {
	store := fundamentals.NewMemoryStore()

	// Report 1: 3-month interim report published on 1402/04/28 14:00:00
	rep3M := createSampleParsedReport(1001, "فولاد", "1402/04/28 14:00:00", "1402/03/31", 3, 500e9, 200e9, 300e9, 45e9, 150e9)
	if _, err := store.SaveReport(rep3M); err != nil {
		t.Fatal(err)
	}

	// Report 2: 6-month interim report published on 1402/07/25 15:30:00
	rep6M := createSampleParsedReport(1002, "فولاد", "1402/07/25 15:30:00", "1402/06/31", 6, 600e9, 250e9, 350e9, 100e9, 320e9)
	if _, err := store.SaveReport(rep6M); err != nil {
		t.Fatal(err)
	}

	// Construct trading bars spanning before report 1, between report 1 and 2, and after report 2
	datesShamsi := []string{
		"1402/04/10", // before rep3M
		"1402/04/27", // one day before rep3M
		"1402/04/28", // on publication day of rep3M
		"1402/05/15", // between rep3M and rep6M
		"1402/07/24", // one day before rep6M
		"1402/07/25", // on publication day of rep6M
		"1402/08/01", // after rep6M
	}

	bars := make([]features.Bar, len(datesShamsi))
	for i, d := range datesShamsi {
		bars[i] = features.Bar{
			Symbol:      "فولاد",
			DateShamsi:  d,
			Close:       5000.0,
			Volume:      1000000,
			SharesCount: 1000000000, // 1B shares
		}
	}

	policy := features.DefaultStalenessPolicy()
	if err := fundamentals.PopulateBarsFundamentals(bars, "فولاد", store, policy); err != nil {
		t.Fatal(err)
	}

	// Bar 0 & 1: before 1402/04/28 -> must have NIL fundamentals (no future leakage)
	for i := 0; i <= 1; i++ {
		if bars[i].Fundamentals != nil {
			t.Errorf("bar %d (%s) must have nil fundamentals, got: %+v", i, bars[i].DateShamsi, bars[i].Fundamentals)
		}
	}

	// Bar 2, 3, 4: on or after 1402/04/28 and before 1402/07/25 -> must see 3M report
	for i := 2; i <= 4; i++ {
		bf := bars[i].Fundamentals
		if bf == nil {
			t.Fatalf("bar %d (%s) expected non-nil fundamentals", i, bars[i].DateShamsi)
		}
		if bf.PeriodMonths != 3 {
			t.Errorf("bar %d (%s) expected 3M report, got %dM", i, bars[i].DateShamsi, bf.PeriodMonths)
		}
		if bf.IsStale {
			t.Errorf("bar %d (%s) should not be stale", i, bars[i].DateShamsi)
		}
		if bf.DebtToAssets == nil || math.Abs(*bf.DebtToAssets-(200e9/500e9)) > 1e-6 {
			t.Errorf("bar %d unexpected DebtToAssets: %v", i, bf.DebtToAssets)
		}
	}

	// Bar 5 & 6: on or after 1402/07/25 -> must see 6M report
	for i := 5; i <= 6; i++ {
		bf := bars[i].Fundamentals
		if bf == nil {
			t.Fatalf("bar %d (%s) expected non-nil fundamentals", i, bars[i].DateShamsi)
		}
		if bf.PeriodMonths != 6 {
			t.Errorf("bar %d (%s) expected 6M report, got %dM", i, bars[i].DateShamsi, bf.PeriodMonths)
		}
		if bf.DebtToAssets == nil || math.Abs(*bf.DebtToAssets-(250e9/600e9)) > 1e-6 {
			t.Errorf("bar %d unexpected DebtToAssets: %v", i, bf.DebtToAssets)
		}
	}
}

func TestPopulateBarsFundamentalsStalenessEnforcement(t *testing.T) {
	store := fundamentals.NewMemoryStore()

	// 3-month interim report published on 1402/04/28
	rep := createSampleParsedReport(2001, "فولاد", "1402/04/28 10:00:00", "1402/03/31", 3, 500e9, 200e9, 300e9, 50e9, 150e9)
	_, _ = store.SaveReport(rep)

	// Create a bar 210 days later (e.g. 1402/11/25)
	barFresh := features.Bar{
		Symbol:     "فولاد",
		DateShamsi: "1402/06/15", // ~48 days later -> fresh
		Close:      5200.0,
	}

	barStale := features.Bar{
		Symbol:     "فولاد",
		DateShamsi: "1402/11/28", // ~210 days later -> exceeds 180-day interim limit
		Close:      5400.0,
	}

	bars := []features.Bar{barFresh, barStale}
	policy := features.StalenessPolicy{MaxInterimDays: 180, MaxAnnualDays: 365}

	if err := fundamentals.PopulateBarsFundamentals(bars, "فولاد", store, policy); err != nil {
		t.Fatal(err)
	}

	// Bar fresh
	if bars[0].Fundamentals == nil || bars[0].Fundamentals.IsStale {
		t.Fatalf("expected fresh bar to be non-stale, got: %+v", bars[0].Fundamentals)
	}
	if bars[0].Fundamentals.CurrentRatio == nil {
		t.Errorf("fresh bar must have non-nil CurrentRatio")
	}

	// Bar stale
	if bars[1].Fundamentals == nil || !bars[1].Fundamentals.IsStale {
		t.Fatalf("expected stale bar to have IsStale=true, got: %+v", bars[1].Fundamentals)
	}
	if bars[1].Fundamentals.CurrentRatio != nil {
		t.Errorf("stale bar must have nil CurrentRatio, got %v", *bars[1].Fundamentals.CurrentRatio)
	}
	if bars[1].Fundamentals.DebtToAssets != nil {
		t.Errorf("stale bar must have nil DebtToAssets, got %v", *bars[1].Fundamentals.DebtToAssets)
	}

	// Verify that registry features evaluate to nil on stale bar
	reg := features.DefaultRegistry()
	res, err := reg.Compute("debt_to_assets", bars)
	if err != nil {
		t.Fatal(err)
	}
	if res[0] == nil {
		t.Errorf("expected non-nil value for fresh bar")
	}
	if res[1] != nil {
		t.Errorf("expected strictly nil value for stale bar, got %v", *res[1])
	}
}

func TestPopulateBarsFundamentalsParValueFallback(t *testing.T) {
	store := fundamentals.NewMemoryStore()

	// Capital is 1,000,000,000,000 Rials -> with 1,000 Rials par, sharesCount is 1 Billion
	// Equity = 300,000,000,000 Rials -> BVPS = 300 Rials
	// Close = 3,000 Rials -> P/B = 3000 / 300 = 10.0
	// NetIncome = 50,000,000,000 (12M) -> EPS = 50 Rials
	// P/E = 3000 / 50 = 60.0
	rep := createSampleParsedReport(3001, "فولاد", "1402/04/28 10:00:00", "1402/03/31", 12, 500e9, 200e9, 300e9, 50e9, 150e9)
	_, _ = store.SaveReport(rep)

	bars := []features.Bar{
		{
			Symbol:      "فولاد",
			DateShamsi:  "1402/05/01",
			Close:       3000.0,
			SharesCount: 0, // Not provided -> should trigger par value fallback
		},
	}

	policy := features.DefaultStalenessPolicy()
	if err := fundamentals.PopulateBarsFundamentals(bars, "فولاد", store, policy); err != nil {
		t.Fatal(err)
	}

	bf := bars[0].Fundamentals
	if bf == nil {
		t.Fatal("expected non-nil fundamentals")
	}
	if bf.BookValuePerShare == nil || math.Abs(*bf.BookValuePerShare-300.0) > 1e-4 {
		t.Errorf("expected BVPS 300.0, got %v", bf.BookValuePerShare)
	}
	if bf.PriceToBook == nil || math.Abs(*bf.PriceToBook-10.0) > 1e-4 {
		t.Errorf("expected P/B 10.0, got %v", bf.PriceToBook)
	}
	if bf.EPS == nil || math.Abs(*bf.EPS-50.0) > 1e-4 {
		t.Errorf("expected EPS 50.0, got %v", bf.EPS)
	}
	if bf.PERatio == nil || math.Abs(*bf.PERatio-60.0) > 1e-4 {
		t.Errorf("expected P/E 60.0, got %v", bf.PERatio)
	}
}
