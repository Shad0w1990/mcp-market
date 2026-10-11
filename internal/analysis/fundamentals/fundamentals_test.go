package fundamentals_test

import (
	"encoding/json"
	"math"
	"testing"

	"mcp-market/internal/analysis/fundamentals"
	"mcp-market/internal/provider/codal"
)

func TestMappingRegistry(t *testing.T) {
	reg := fundamentals.NewMappingRegistry()

	tests := []struct {
		input       string
		expectedKey string
	}{
		{"موجودی نقد", "cash_and_equivalents"},
		{"موجودی‌نقد", "cash_and_equivalents"}, // with zwnj
		{"دریافتنی‌های تجاری و سایر دریافتنی‌ها", "trade_receivables"},
		{"جمع دارایی‌ها", "total_assets"},
		{"سرمایه", "stated_capital"},
		{"سود (زیان) انباشته", "retained_earnings"},
		{"درآمدهای عملیاتی", "operating_revenue"},
		{"بهای تمام‌شده درآمدهای عملیاتی", "cogs"},
		{"سود (زیان) خالص", "net_income"},
		{"جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های عملیاتی", "operating_cash_flow"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			key, ok := reg.Resolve(tt.input)
			if !ok {
				t.Fatalf("failed to resolve Persian label %q", tt.input)
			}
			if key != tt.expectedKey {
				t.Errorf("expected canonical key %s, got %s", tt.expectedKey, key)
			}
		})
	}
}

func TestParseReportValidBalanceSheet(t *testing.T) {
	var rawSheet codal.RawFinancialSheet
	if err := json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &rawSheet); err != nil {
		t.Fatal(err)
	}

	meta := fundamentals.ReportMetadata{
		TracingNo:           1605314,
		Symbol:              "فولاد",
		CompanyName:         "فولاد مبارکه اصفهان",
		Title:               "اطلاعات و صورت‌های مالی ۶ ماهه",
		PeriodMonths:        6,
		PeriodEndDateShamsi: "1403/06/31",
		PublishDateTime:     "1403/07/28 14:35:10",
		IsAudited:           true,
		UnitScale:           "million_rials",
		ScaleFactor:         1000000.0,
	}

	parsed, err := fundamentals.ParseReport(meta, []codal.RawFinancialSheet{rawSheet}, nil)
	if err != nil {
		t.Fatalf("unexpected error parsing report: %v", err)
	}

	if !parsed.IsValid {
		t.Errorf("expected parsed report to be valid, but got flags: %+v", parsed.QualityFlags)
	}

	totalAssets := parsed.GetItem("total_assets")
	if totalAssets == nil {
		t.Fatal("expected non-nil total_assets")
	}

	expectedAssetsRials := 664320000.0 * 1000000.0
	if math.Abs(*totalAssets-expectedAssetsRials) > 1e-4 {
		t.Errorf("expected total assets %v, got %v", expectedAssetsRials, *totalAssets)
	}
}

func TestParseReportUnbalancedBalanceSheet(t *testing.T) {
	var rawSheet codal.RawFinancialSheet
	if err := json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &rawSheet); err != nil {
		t.Fatal(err)
	}

	// Tamper with total_assets to violate accounting balance equation
	for i := range rawSheet.Items {
		if rawSheet.Items[i].CanonicalKey == "total_assets" {
			tampered := 999999999.0
			rawSheet.Items[i].RawValue = &tampered
		}
	}

	meta := fundamentals.ReportMetadata{
		TracingNo:       9999,
		Symbol:          "فولاد",
		PublishDateTime: "1403/07/28 14:35:10",
		UnitScale:       "million_rials",
		ScaleFactor:     1000000.0,
	}

	parsed, err := fundamentals.ParseReport(meta, []codal.RawFinancialSheet{rawSheet}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if parsed.IsValid {
		t.Error("expected parsed report with unbalanced balance sheet to be invalid (IsValid=false)")
	}

	hasUnbalancedFlag := false
	for _, f := range parsed.QualityFlags {
		if f.FlagType == fundamentals.FlagBalanceSheetUnbalanced && f.Severity == "ERROR" {
			hasUnbalancedFlag = true
			break
		}
	}

	if !hasUnbalancedFlag {
		t.Errorf("expected FlagBalanceSheetUnbalanced flag, got flags: %+v", parsed.QualityFlags)
	}
}

func TestStorePointInTimeRetrieval(t *testing.T) {
	store := fundamentals.NewMemoryStore()

	// 1. Report 1: 6M published on 1403/07/28
	var sheet6M codal.RawFinancialSheet
	_ = json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &sheet6M)

	meta1 := fundamentals.ReportMetadata{
		TracingNo:           1605314,
		Symbol:              "فولاد",
		PeriodMonths:        6,
		PeriodEndDateShamsi: "1403/06/31",
		PublishDateTime:     "1403/07/28 14:35:10",
		IsAudited:           true,
		UnitScale:           "million_rials",
		ScaleFactor:         1000000.0,
	}
	report1, _ := fundamentals.ParseReport(meta1, []codal.RawFinancialSheet{sheet6M}, nil)
	_, err := store.SaveReport(report1)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Report 2: 9M published on 1403/10/25
	meta2 := fundamentals.ReportMetadata{
		TracingNo:           1620000,
		Symbol:              "فولاد",
		PeriodMonths:        9,
		PeriodEndDateShamsi: "1403/09/30",
		PublishDateTime:     "1403/10/25 15:00:00",
		IsAudited:           false,
		UnitScale:           "million_rials",
		ScaleFactor:         1000000.0,
	}
	report2, _ := fundamentals.ParseReport(meta2, []codal.RawFinancialSheet{sheet6M}, nil)
	_, err = store.SaveReport(report2)
	if err != nil {
		t.Fatal(err)
	}

	// Case A: Before Report 1 was published (1403/07/20) -> Must return error (Point-in-Time discipline)
	_, errBefore := store.GetLatestAvailableReport("فولاد", "1403/07/20")
	if errBefore == nil {
		t.Fatal("expected error for date before disclosure, but got report (future leakage!)")
	}

	// Case B: Between Report 1 and Report 2 (e.g. 1403/08/15) -> Must return Report 1 (TracingNo 1605314)
	repMid, errMid := store.GetLatestAvailableReport("فولاد", "1403/08/15")
	if errMid != nil {
		t.Fatalf("unexpected error: %v", errMid)
	}
	if repMid.Metadata.TracingNo != 1605314 {
		t.Errorf("expected Report 1 (1605314), got %d", repMid.Metadata.TracingNo)
	}

	// Case C: After Report 2 is published (e.g. 1403/11/01) -> Must return Report 2 (TracingNo 1620000)
	repAfter, errAfter := store.GetLatestAvailableReport("فولاد", "1403/11/01")
	if errAfter != nil {
		t.Fatalf("unexpected error: %v", errAfter)
	}
	if repAfter.Metadata.TracingNo != 1620000 {
		t.Errorf("expected Report 2 (1620000), got %d", repAfter.Metadata.TracingNo)
	}
}
