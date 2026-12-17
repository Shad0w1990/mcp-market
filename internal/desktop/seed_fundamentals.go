package desktop

import (
	"encoding/json"
	"time"

	"mcp-market/internal/analysis/fundamentals"
	"mcp-market/internal/provider/codal"
)

const demoFooladTracingNo int64 = 1605314

// seedDefaultFundamentals pre-populates the fundamental store with the anonymized Codal sample fixture for Foolad.
func seedDefaultFundamentals(store fundamentals.Store) {
	if store == nil {
		return
	}

	var bsSheet, isSheet, cfSheet codal.RawFinancialSheet
	_ = json.Unmarshal([]byte(codal.SampleRawBalanceSheetJSON), &bsSheet)
	_ = json.Unmarshal([]byte(codal.SampleRawIncomeStatementJSON), &isSheet)
	_ = json.Unmarshal([]byte(codal.SampleRawCashFlowJSON), &cfSheet)

	fooladMeta := fundamentals.ReportMetadata{
		TracingNo:           demoFooladTracingNo,
		Symbol:              "فولاد",
		CompanyName:         "فولاد مبارکه اصفهان",
		Title:               "اطلاعات و صورت‌های مالی میاندوره‌ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده - نمونه آفلاین)",
		LetterCode:          "ن-۳۱",
		PeriodMonths:        6,
		PeriodEndDateShamsi: "1403/06/31",
		PublishDateTime:     "1403/07/28 14:35:10",
		AvailableFromTime:   time.Date(2024, 10, 19, 11, 5, 10, 0, time.UTC),
		IsAudited:           true,
		IsConsolidated:      false,
		UnitScale:           "million_rials",
		ScaleFactor:         1000000.0,
		WebURL:              "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
	}

	fooladRep, err := fundamentals.ParseReport(fooladMeta, []codal.RawFinancialSheet{bsSheet, isSheet, cfSheet}, nil)
	if err == nil && fooladRep != nil {
		_, _ = store.SaveReport(fooladRep)
	}
}
