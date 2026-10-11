package fundamentals

import (
	"time"
)

// SheetType identifies the financial statement category.
type SheetType string

const (
	SheetBalanceSheet   SheetType = "balance_sheet"
	SheetIncomeStatement SheetType = "income_statement"
	SheetCashFlow       SheetType = "cash_flow"
)

// ReportMetadata contains provenance and identification for a Codal financial disclosure.
type ReportMetadata struct {
	ID                  int64     `json:"id,omitempty"`
	TracingNo           int64     `json:"tracing_no"`             // Unique Codal tracing number (e.g. 1605314)
	Symbol              string    `json:"symbol"`                 // Normalized symbol name
	CompanyName         string    `json:"company_name"`           // Persian company title
	Title               string    `json:"title"`                  // Announcement title
	LetterCode          string    `json:"letter_code"`            // e.g. "ن-۳۱"
	PeriodMonths        int       `json:"period_months"`          // 3, 6, 9, 12
	PeriodEndDateShamsi string    `json:"period_end_date_shamsi"` // e.g. "1403/06/31"
	PublishDateTime     string    `json:"publish_datetime"`       // Official Point-in-Time disclosure timestamp
	AvailableFromTime   time.Time `json:"available_from_time"`    // Parsed UTC timestamp
	IsAudited           bool      `json:"is_audited"`             // True if audited
	IsConsolidated      bool      `json:"is_consolidated"`        // True if consolidated (تلفیقی)
	UnitScale           string    `json:"unit_scale"`             // "million_rials" or "rials"
	ScaleFactor         float64   `json:"scale_factor"`           // 1000000 or 1
	WebURL              string    `json:"web_url,omitempty"`
	ExcelURL            string    `json:"excel_url,omitempty"`
}

// LineItem represents an extracted financial metric with raw and normalized values.
type LineItem struct {
	ID           int64     `json:"id,omitempty"`
	ReportID     int64     `json:"report_id"`
	SheetType    SheetType `json:"sheet_type"`
	PersianLabel string    `json:"persian_label"` // Original verbatim Persian label
	CanonicalKey string    `json:"canonical_key"` // Standardized identifier (e.g. "total_assets")
	RawValue     *float64  `json:"raw_value"`     // As stated in report
	ValueRials   *float64  `json:"value_rials"`   // Normalized into Rials (RawValue * ScaleFactor)
	NoteNo       string    `json:"note_no,omitempty"`
}

// QualityFlagType categorizes data integrity and accounting balance issues.
type QualityFlagType string

const (
	FlagBalanceSheetUnbalanced QualityFlagType = "BALANCE_SHEET_UNBALANCED"
	FlagGrossProfitMismatch    QualityFlagType = "GROSS_PROFIT_MISMATCH"
	FlagOperatingProfitMismatch QualityFlagType = "OPERATING_PROFIT_MISMATCH"
	FlagNetIncomeMismatch      QualityFlagType = "NET_INCOME_MISMATCH"
	FlagScaleAnomaly           QualityFlagType = "SCALE_ANOMALY"
	FlagMissingEssentialItem   QualityFlagType = "MISSING_ESSENTIAL_ITEM"
)

// QualityFlag records auditing results and consistency check warnings.
type QualityFlag struct {
	ID        int64           `json:"id,omitempty"`
	ReportID  int64           `json:"report_id"`
	FlagType  QualityFlagType `json:"flag_type"`
	Severity  string          `json:"severity"` // "WARNING" or "ERROR"
	Details   string          `json:"details"`
	CreatedAt time.Time       `json:"created_at"`
}

// ParsedReport aggregates a report's metadata, items indexed by canonical key, and quality flags.
type ParsedReport struct {
	Metadata     ReportMetadata      `json:"metadata"`
	Items        []LineItem          `json:"items"`
	ItemMap      map[string]*float64 `json:"item_map"`      // canonicalKey -> ValueRials
	RawItemMap   map[string]*float64 `json:"raw_item_map"`  // canonicalKey -> RawValue
	QualityFlags []QualityFlag       `json:"quality_flags"`
	IsValid      bool                `json:"is_valid"`      // true if no blocking ERROR flags
}

// GetItem returns the normalized value in Rials for a given canonical key, or nil if missing.
func (pr *ParsedReport) GetItem(canonicalKey string) *float64 {
	if pr == nil || pr.ItemMap == nil {
		return nil
	}
	return pr.ItemMap[canonicalKey]
}
