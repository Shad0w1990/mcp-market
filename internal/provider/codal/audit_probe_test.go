package codal_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"mcp-market/internal/provider/codal"
)

func TestCodalBalanceSheetIntegrity(t *testing.T) {
	var sheet codal.RawFinancialSheet
	if err := json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &sheet); err != nil {
		t.Fatalf("failed to unmarshal sample balance sheet: %v", err)
	}

	if sheet.SheetType != "balance_sheet" {
		t.Errorf("expected sheet_type balance_sheet, got %s", sheet.SheetType)
	}
	if sheet.PeriodMonths != 6 {
		t.Errorf("expected 6 months period, got %d", sheet.PeriodMonths)
	}
	if !sheet.IsAudited {
		t.Error("expected is_audited=true")
	}
	if sheet.IsConsolidated {
		t.Error("expected is_consolidated=false for standalone sheet")
	}

	itemMap := make(map[string]float64)
	for _, it := range sheet.Items {
		if it.RawValue != nil {
			itemMap[it.CanonicalKey] = *it.RawValue
		}
	}

	totalAssets, hasAssets := itemMap["total_assets"]
	totalLiab, hasLiab := itemMap["total_liabilities"]
	totalEquity, hasEquity := itemMap["total_equity"]
	totalLiabAndEquity, hasLiabEquity := itemMap["total_liabilities_and_equity"]

	if !hasAssets || !hasLiab || !hasEquity || !hasLiabEquity {
		t.Fatalf("missing essential total items in balance sheet: assets=%v, liab=%v, equity=%v, liabEquity=%v",
			hasAssets, hasLiab, hasEquity, hasLiabEquity)
	}

	// Double-entry accounting equality: Assets == Liabilities + Equity
	calculatedSum := totalLiab + totalEquity
	if math.Abs(totalAssets-calculatedSum) > 1e-4 {
		t.Fatalf("Accounting balance sheet equation violation: TotalAssets (%v) != TotalLiabilities (%v) + TotalEquity (%v) [diff: %v]",
			totalAssets, totalLiab, totalEquity, totalAssets-calculatedSum)
	}

	if math.Abs(totalAssets-totalLiabAndEquity) > 1e-4 {
		t.Fatalf("Balance sheet equality mismatch: TotalAssets (%v) != TotalLiabilitiesAndEquity (%v)",
			totalAssets, totalLiabAndEquity)
	}

	// Current assets sum verification
	currentAssetsSum := itemMap["cash_and_equivalents"] +
		itemMap["short_term_investments"] +
		itemMap["trade_receivables"] +
		itemMap["inventory"] +
		itemMap["prepayments"]

	reportedCurrentAssets := itemMap["total_current_assets"]
	if math.Abs(reportedCurrentAssets-currentAssetsSum) > 1e-4 {
		t.Fatalf("Current assets subtotal mismatch: reported %v, calculated %v",
			reportedCurrentAssets, currentAssetsSum)
	}

	// Scale factor conversion to Rials
	scale := sheet.ScaleFactor
	if scale != 1000000.0 {
		t.Fatalf("expected million_rials scale factor 1e6, got %v", scale)
	}

	capitalInRials := itemMap["stated_capital"] * scale
	expectedRials := 300000000.0 * 1000000.0 // 300,000,000 Million Rials = 300 Trillion Rials
	if math.Abs(capitalInRials-expectedRials) > 1e-4 {
		t.Errorf("scale normalization error: got %v Rials, expected %v", capitalInRials, expectedRials)
	}
}

func TestCodalIncomeStatementIntegrity(t *testing.T) {
	var sheet codal.RawFinancialSheet
	if err := json.Unmarshal([]byte(codal.SampleRawIncomeStatementJSON), &sheet); err != nil {
		t.Fatalf("failed to unmarshal sample income statement: %v", err)
	}

	itemMap := make(map[string]float64)
	for _, it := range sheet.Items {
		if it.RawValue != nil {
			itemMap[it.CanonicalKey] = *it.RawValue
		}
	}

	rev := itemMap["operating_revenue"]
	cogs := itemMap["cogs"] // negative
	gross := itemMap["gross_profit"]

	if math.Abs((rev+cogs)-gross) > 1e-4 {
		t.Fatalf("Gross profit mismatch: %v + (%v) != %v", rev, cogs, gross)
	}

	sga := itemMap["sga_expenses"] // negative
	otherOp := itemMap["other_operating_income"]
	opProfit := itemMap["operating_profit"]

	if math.Abs((gross+sga+otherOp)-opProfit) > 1e-4 {
		t.Fatalf("Operating profit mismatch: %v + (%v) + %v != %v", gross, sga, otherOp, opProfit)
	}

	finExp := itemMap["financial_expenses"] // negative
	nonOp := itemMap["non_operating_items"]
	preTax := itemMap["pre_tax_profit"]

	if math.Abs((opProfit+finExp+nonOp)-preTax) > 1e-4 {
		t.Fatalf("Pre-tax profit mismatch: %v + (%v) + %v != %v", opProfit, finExp, nonOp, preTax)
	}

	tax := itemMap["income_tax"] // negative
	net := itemMap["net_income"]

	if math.Abs((preTax+tax)-net) > 1e-4 {
		t.Fatalf("Net income mismatch: %v + (%v) != %v", preTax, tax, net)
	}
}

func TestCodalPointInTimeDiscipline(t *testing.T) {
	var searchRes codal.RawSearchResponse
	if err := json.Unmarshal([]byte(codal.SampleCodalSearchJSON), &searchRes); err != nil {
		t.Fatal(err)
	}

	if len(searchRes.Letters) == 0 {
		t.Fatal("expected letters in sample")
	}

	first := searchRes.Letters[0]

	// SentDateTime: when company sent it (1403/07/28 14:32:00)
	// PublishDateTime: when Codal officially made it public (1403/07/28 14:35:10)
	if first.SentDateTime == "" || first.PublishDateTime == "" {
		t.Fatalf("missing timestamp fields in disclosure: sent=%s, pub=%s", first.SentDateTime, first.PublishDateTime)
	}

	// Official Point-in-Time rule: only PublishDateTime counts as public disclosure date!
	pubTimeStr := first.PublishDateTime
	if pubTimeStr <= first.SentDateTime {
		t.Errorf("publish time (%s) must be strictly >= sent time (%s)", pubTimeStr, first.SentDateTime)
	}

	// Verify that IsAttacker triggers properly
	var botRes codal.RawSearchResponse
	if err := json.Unmarshal([]byte(codal.SampleCodalBotDetectedJSON), &botRes); err != nil {
		t.Fatal(err)
	}
	if !botRes.IsAttacker {
		t.Error("expected IsAttacker=true for bot response fixture")
	}
}

func TestCodalRateLimitingBounds(t *testing.T) {
	opts := codal.ClientOptions{
		RateLimitRPS:  2.0,
		Burst:         4,
		MaxConcurrent: 2,
		CacheTTL:      5 * time.Minute,
	}
	client := codal.NewClient(opts)
	if client == nil {
		t.Fatal("expected non-nil client")
	}
}
