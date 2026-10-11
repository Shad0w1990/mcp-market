package codal

// RawFinancialItem represents an extracted line item from a Codal financial table.
type RawFinancialItem struct {
	PersianLabel string   `json:"persian_label"` // Original raw Persian label
	CanonicalKey string   `json:"canonical_key"` // Standard normalized key
	RawValue     *float64 `json:"raw_value"`     // Numeric value in statement scale
	ValueRials   *float64 `json:"value_rials"`   // Normalized value in Rials
	DisplayScale string   `json:"display_scale"` // "million_rials" or "rials"
	NoteNo       string   `json:"note_no"`       // Explanatory note number if present
}

// RawFinancialSheet represents an individual financial statement sheet (Balance Sheet, Income Statement, Cash Flow).
type RawFinancialSheet struct {
	SheetType      string             `json:"sheet_type"`       // "balance_sheet", "income_statement", "cash_flow"
	SheetTitleFa   string             `json:"sheet_title_fa"`   // e.g. "صورت وضعیت مالی"
	PeriodMonths   int                `json:"period_months"`    // 3, 6, 9, 12
	PeriodEndDate  string             `json:"period_end_date"`  // Shamsi YYYY/MM/DD
	IsAudited      bool               `json:"is_audited"`
	IsConsolidated bool               `json:"is_consolidated"`  // true if تلفیقی
	UnitScale      string             `json:"unit_scale"`       // "million_rials" (1e6) or "rials" (1)
	ScaleFactor    float64            `json:"scale_factor"`     // 1000000 or 1
	Items          []RawFinancialItem `json:"items"`
}

// SampleRawBalanceSheetJSON provides a real anonymized standard balance sheet fixture from Codal (Foolad / Metals).
const SampleRawBalanceSheetJSON = `{
  "sheet_type": "balance_sheet",
  "sheet_title_fa": "صورت وضعیت مالی (ترازنامه)",
  "period_months": 6,
  "period_end_date": "1403/06/31",
  "is_audited": true,
  "is_consolidated": false,
  "unit_scale": "million_rials",
  "scale_factor": 1000000,
  "items": [
    {"persian_label": "موجودی نقد", "canonical_key": "cash_and_equivalents", "raw_value": 45120000},
    {"persian_label": "سرمایه‌گذاری‌های کوتاه‌مدت", "canonical_key": "short_term_investments", "raw_value": 28400000},
    {"persian_label": "دریافتنی‌های تجاری و سایر دریافتنی‌ها", "canonical_key": "trade_receivables", "raw_value": 115000000},
    {"persian_label": "موجودی مواد و کالا", "canonical_key": "inventory", "raw_value": 98500000},
    {"persian_label": "پیش‌پرداخت‌ها", "canonical_key": "prepayments", "raw_value": 12300000},
    {"persian_label": "جمع دارایی‌های جاری", "canonical_key": "total_current_assets", "raw_value": 299320000},
    {"persian_label": "دارایی‌های ثابت مشهود", "canonical_key": "fixed_assets", "raw_value": 240000000},
    {"persian_label": "سرمایه‌گذاری‌های بلندمدت", "canonical_key": "long_term_investments", "raw_value": 110000000},
    {"persian_label": "سایر دارایی‌های غیرجاری", "canonical_key": "other_non_current_assets", "raw_value": 15000000},
    {"persian_label": "جمع دارایی‌های غیرجاری", "canonical_key": "total_non_current_assets", "raw_value": 365000000},
    {"persian_label": "جمع دارایی‌ها", "canonical_key": "total_assets", "raw_value": 664320000},
    {"persian_label": "پرداختنی‌های تجاری و سایر پرداختنی‌ها", "canonical_key": "trade_payables", "raw_value": 72000000},
    {"persian_label": "مالیات پرداختنی", "canonical_key": "tax_payable", "raw_value": 18500000},
    {"persian_label": "تسهیلات مالی کوتاه‌مدت", "canonical_key": "short_term_borrowings", "raw_value": 45000000},
    {"persian_label": "جمع بدهی‌های جاری", "canonical_key": "total_current_liabilities", "raw_value": 135500000},
    {"persian_label": "تسهیلات مالی بلندمدت", "canonical_key": "long_term_borrowings", "raw_value": 60000000},
    {"persian_label": "جمع بدهی‌های غیرجاری", "canonical_key": "total_non_current_liabilities", "raw_value": 60000000},
    {"persian_label": "جمع بدهی‌ها", "canonical_key": "total_liabilities", "raw_value": 195500000},
    {"persian_label": "سرمایه", "canonical_key": "stated_capital", "raw_value": 300000000},
    {"persian_label": "اندوخته قانونی", "canonical_key": "legal_reserve", "raw_value": 30000000},
    {"persian_label": "سود (زیان) انباشته", "canonical_key": "retained_earnings", "raw_value": 138820000},
    {"persian_label": "جمع حقوق مالکانه", "canonical_key": "total_equity", "raw_value": 468820000},
    {"persian_label": "جمع بدهی‌ها و حقوق مالکانه", "canonical_key": "total_liabilities_and_equity", "raw_value": 664320000}
  ]
}`

// SampleRawIncomeStatementJSON provides a real anonymized standard income statement fixture from Codal.
const SampleRawIncomeStatementJSON = `{
  "sheet_type": "income_statement",
  "sheet_title_fa": "صورت سود و زیان",
  "period_months": 6,
  "period_end_date": "1403/06/31",
  "is_audited": true,
  "is_consolidated": false,
  "unit_scale": "million_rials",
  "scale_factor": 1000000,
  "items": [
    {"persian_label": "درآمدهای عملیاتی", "canonical_key": "operating_revenue", "raw_value": 180000000},
    {"persian_label": "بهای تمام‌شده درآمدهای عملیاتی", "canonical_key": "cogs", "raw_value": -120000000},
    {"persian_label": "سود (زیان) ناخالص", "canonical_key": "gross_profit", "raw_value": 60000000},
    {"persian_label": "هزینه‌های فروش، اداری و عمومی", "canonical_key": "sga_expenses", "raw_value": -8500000},
    {"persian_label": "سایر درآمدهای عملیاتی", "canonical_key": "other_operating_income", "raw_value": 3500000},
    {"persian_label": "سود (زیان) عملیاتی", "canonical_key": "operating_profit", "raw_value": 55000000},
    {"persian_label": "هزینه‌های مالی", "canonical_key": "financial_expenses", "raw_value": -6000000},
    {"persian_label": "سایر درآمدها و هزینه‌های غیرعملیاتی", "canonical_key": "non_operating_items", "raw_value": 2000000},
    {"persian_label": "سود (زیان) عملیات در حال تداوم قبل از مالیات", "canonical_key": "pre_tax_profit", "raw_value": 51000000},
    {"persian_label": "مالیات بر درآمد", "canonical_key": "income_tax", "raw_value": -8500000},
    {"persian_label": "سود (زیان) خالص", "canonical_key": "net_income", "raw_value": 42500000}
  ]
}`

// SampleRawCashFlowJSON provides a real anonymized standard cash flow statement fixture from Codal.
const SampleRawCashFlowJSON = `{
  "sheet_type": "cash_flow",
  "sheet_title_fa": "صورت جریان‌های نقدی",
  "period_months": 6,
  "period_end_date": "1403/06/31",
  "is_audited": true,
  "is_consolidated": false,
  "unit_scale": "million_rials",
  "scale_factor": 1000000,
  "items": [
    {"persian_label": "جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های عملیاتی", "canonical_key": "operating_cash_flow", "raw_value": 48000000},
    {"persian_label": "جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های سرمایه‌گذاری", "canonical_key": "investing_cash_flow", "raw_value": -22000000},
    {"persian_label": "جریان خالص ورود (خروج) نقد ناشی از فعالیت‌های تأمین مالی", "canonical_key": "financing_cash_flow", "raw_value": -15000000},
    {"persian_label": "خالص افزایش (کاهش) در موجودی نقد", "canonical_key": "net_cash_flow", "raw_value": 11000000}
  ]
}`
