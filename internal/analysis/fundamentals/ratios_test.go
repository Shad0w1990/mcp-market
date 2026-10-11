package fundamentals_test

import (
	"encoding/json"
	"math"
	"testing"

	"mcp-market/internal/analysis/fundamentals"
	"mcp-market/internal/provider/codal"
)

func createStandardReport() *fundamentals.ParsedReport {
	var rawSheet codal.RawFinancialSheet
	_ = json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &rawSheet)

	var incomeSheet codal.RawFinancialSheet
	_ = json.Unmarshal([]byte(codal.SampleRawIncomeStatementJSON), &incomeSheet)

	var cashSheet codal.RawFinancialSheet
	_ = json.Unmarshal([]byte(codal.SampleRawCashFlowJSON), &cashSheet)

	meta := fundamentals.ReportMetadata{
		TracingNo:           1605314,
		Symbol:              "فولاد",
		CompanyName:         "فولاد مبارکه اصفهان",
		PeriodMonths:        6,
		PeriodEndDateShamsi: "1403/06/31",
		PublishDateTime:     "1403/07/28 14:35:10",
		UnitScale:           "million_rials",
		ScaleFactor:         1000000.0,
	}

	report, _ := fundamentals.ParseReport(meta, []codal.RawFinancialSheet{rawSheet, incomeSheet, cashSheet}, nil)
	return report
}

func TestComputeAssetBreakdown(t *testing.T) {
	report := createStandardReport()
	ab := fundamentals.ComputeAssetBreakdown(report)

	if ab.TotalAssetsRials == nil || *ab.TotalAssetsRials <= 0 {
		t.Fatal("expected non-nil TotalAssetsRials")
	}

	sumPct := 0.0
	for _, p := range []*float64{
		ab.CashAndEquivalentsPct, ab.ShortTermInvestPct, ab.ReceivablesPct,
		ab.InventoryPct, ab.PrepaymentsPct, ab.FixedAssetsPct,
		ab.LongTermInvestPct, ab.OtherAssetsPct,
	} {
		if p != nil {
			sumPct += *p
		}
	}

	if math.Abs(sumPct-100.0) > 0.01 {
		t.Fatalf("Asset breakdown percentages must sum to 100%%, got %v%%", sumPct)
	}

	// Verify specific components
	// Cash = 45,120,000 / 664,320,000 ≈ 6.79%
	expectedCashPct := (45120000.0 / 664320000.0) * 100.0
	if math.Abs(*ab.CashAndEquivalentsPct-expectedCashPct) > 1e-4 {
		t.Errorf("expected cash pct %v, got %v", expectedCashPct, *ab.CashAndEquivalentsPct)
	}
}

func TestComputeRatiosStandard(t *testing.T) {
	report := createStandardReport()
	marketPrice := 5500.0
	sharesCount := int64(300000000000) // 300 billion shares

	r := fundamentals.ComputeRatios(report, nil, marketPrice, sharesCount, "metals")

	if r.CurrentRatio == nil {
		t.Fatal("expected non-nil CurrentRatio")
	}
	// Current Assets = 299,320,000, Current Liab = 135,500,000 -> CR ≈ 2.209
	expectedCR := 299320000.0 / 135500000.0
	if math.Abs(*r.CurrentRatio-expectedCR) > 1e-4 {
		t.Errorf("expected CurrentRatio %v, got %v", expectedCR, *r.CurrentRatio)
	}

	// Debt to Equity: Total Liab = 195,500,000, Total Equity = 468,820,000 -> D/E ≈ 0.417
	expectedDE := 195500000.0 / 468820000.0
	if math.Abs(*r.DebtToEquity-expectedDE) > 1e-4 {
		t.Errorf("expected DebtToEquity %v, got %v", expectedDE, *r.DebtToEquity)
	}

	// Gross Margin: Gross Profit = 60,000,000, Revenue = 180,000,000 -> 33.33%
	expectedGM := (60000000.0 / 180000000.0) * 100.0
	if math.Abs(*r.GrossMargin-expectedGM) > 1e-4 {
		t.Errorf("expected GrossMargin %v, got %v", expectedGM, *r.GrossMargin)
	}

	// Book Value Per Share: Total Equity = 468,820,000 M Rials = 468.82 Trillion Rials
	// BVPS = 468,820,000,000,000 / 300,000,000,000 = 1562.73 Rials
	expectedBVPS := (468820000.0 * 1000000.0) / float64(sharesCount)
	if math.Abs(*r.BookValuePerShare-expectedBVPS) > 1e-4 {
		t.Errorf("expected BVPS %v, got %v", expectedBVPS, *r.BookValuePerShare)
	}

	// Price to Book: 5500 / 1562.73 ≈ 3.519
	expectedPB := marketPrice / expectedBVPS
	if math.Abs(*r.PriceToBook-expectedPB) > 1e-4 {
		t.Errorf("expected P/B %v, got %v", expectedPB, *r.PriceToBook)
	}
	if r.PriceBasisNote != "UNADJUSTED_PRICE" {
		t.Errorf("expected price basis note UNADJUSTED_PRICE, got %s", r.PriceBasisNote)
	}
}

func TestIndustryBankingTemplate(t *testing.T) {
	report := createStandardReport()
	r := fundamentals.ComputeRatios(report, nil, 1000, 1000000, "57") // Banking sector 57

	if r.IndustryType != "banking" {
		t.Fatalf("expected industry banking, got %s", r.IndustryType)
	}

	// In banking, CurrentRatio, QuickRatio, and GrossMargin are not applicable and MUST be nil
	if r.CurrentRatio != nil {
		t.Errorf("expected nil CurrentRatio for bank, got %v", *r.CurrentRatio)
	}
	if r.QuickRatio != nil {
		t.Errorf("expected nil QuickRatio for bank, got %v", *r.QuickRatio)
	}
	if r.GrossMargin != nil {
		t.Errorf("expected nil GrossMargin for bank, got %v", *r.GrossMargin)
	}

	// ROA and ROE should still be computed
	if r.ROA == nil || r.ROE == nil {
		t.Error("expected non-nil ROA and ROE for bank")
	}
}

func TestIndustryMedians(t *testing.T) {
	makeRatios := func(sym string, cr, gm, roe float64) fundamentals.FinancialRatios {
		return fundamentals.FinancialRatios{
			Symbol:       sym,
			CurrentRatio: &cr,
			GrossMargin:  &gm,
			ROE:          &roe,
		}
	}

	peers := []fundamentals.FinancialRatios{
		makeRatios("SYM_A", 1.5, 20.0, 15.0),
		makeRatios("SYM_B", 2.0, 30.0, 25.0),
		makeRatios("SYM_C", 3.0, 40.0, 35.0),
	}

	medians := fundamentals.ComputeIndustryMedians("metals", peers)

	if medians.PeerCount != 3 {
		t.Errorf("expected peer count 3, got %d", medians.PeerCount)
	}
	if medians.MedianCurrentRatio == nil || *medians.MedianCurrentRatio != 2.0 {
		t.Errorf("expected median CR 2.0, got %v", medians.MedianCurrentRatio)
	}
	if medians.MedianGrossMargin == nil || *medians.MedianGrossMargin != 30.0 {
		t.Errorf("expected median GM 30.0, got %v", medians.MedianGrossMargin)
	}
	if medians.MedianROE == nil || *medians.MedianROE != 25.0 {
		t.Errorf("expected median ROE 25.0, got %v", medians.MedianROE)
	}
}
