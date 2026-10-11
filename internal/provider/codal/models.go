package codal

import (
	"time"
)

// SearchDisclosuresParams defines the query parameters for searching Codal disclosures.
type SearchDisclosuresParams struct {
	Symbol      string `json:"symbol,omitempty"`
	CompanyName string `json:"company_name,omitempty"`
	Category    int    `json:"category"` // -1 for All, 1: Financial Statements, 2: Monthly Activity, 3: Assemblies, 4: Capital Increase, 5: Material Disclosures, 6: MD&A
	LetterCode  string `json:"letter_code,omitempty"`
	FromDate    string `json:"from_date,omitempty"` // Shamsi YYYY/MM/DD
	ToDate      string `json:"to_date,omitempty"`   // Shamsi YYYY/MM/DD
	Page        int    `json:"page"`                // 1-indexed
	PageSize    int    `json:"page_size,omitempty"` // Max 20 for LLM context limits
	TracingNo   int64  `json:"tracing_no,omitempty"`
	AuditedOnly bool   `json:"audited_only,omitempty"`
}

// AttachmentInfo specifies available report formats, links, and extractability status.
type AttachmentInfo struct {
	Format      string `json:"format"`      // "html", "pdf", "excel", "xbrl", "attachment"
	URL         string `json:"url"`         // Full accessible URL
	Extractable bool   `json:"extractable"` // true if structured extraction is possible without OCR
	Description string `json:"description"` // Human-readable description
}

// Disclosure represents a normalized, typed Codal announcement record.
type Disclosure struct {
	TracingNo             int64             `json:"tracing_no"`
	Symbol                string            `json:"symbol"`
	CompanyName           string            `json:"company_name"`
	Title                 string            `json:"title"`
	LetterCode            string            `json:"letter_code"`
	PublishDateShamsi     string            `json:"publish_date_shamsi"`
	PublishDateGregorian  *string           `json:"publish_date_gregorian"`
	SentDateShamsi        *string           `json:"sent_date_shamsi"`
	SentDateGregorian     *string           `json:"sent_date_gregorian"`
	FinancialPeriodShamsi *string           `json:"financial_period_shamsi"`
	FinancialPeriodISO    *string           `json:"financial_period_iso"`
	WebURL                string            `json:"web_url"`
	PdfURL                *string           `json:"pdf_url"`
	ExcelURL              *string           `json:"excel_url"`
	HasHTML               bool              `json:"has_html"`
	HasPDF                bool              `json:"has_pdf"`
	HasExcel              bool              `json:"has_excel"`
	IsAudited             bool              `json:"is_audited"`
	IsEstimate            bool              `json:"is_estimate"`
	UnderSupervision      bool              `json:"under_supervision"`
	SupervisionDesc       *string           `json:"supervision_desc"`
	AttachmentType        string            `json:"attachment_type"`       // "html", "pdf", "excel", "multiple", "none"
	ExtractionCapability  string            `json:"extraction_capability"` // Explanation of extractable formats
	Provenance            map[string]string `json:"provenance"`            // Provenance mapping (source vs transformed)
	FetchedAt             time.Time         `json:"fetched_at"`
	FromCache             bool              `json:"from_cache"`
	CacheAgeSec           float64           `json:"cache_age_seconds"`
}

// SearchDisclosuresResult represents the paginated result of a disclosure search.
type SearchDisclosuresResult struct {
	Page         int          `json:"page"`
	PageSize     int          `json:"page_size"`
	TotalResults int          `json:"total_results"`
	TotalPages   int          `json:"total_pages"`
	Count        int          `json:"count"`
	Results      []Disclosure `json:"results"` // always [] if empty, never null
	FetchedAt    time.Time    `json:"fetched_at"`
	FromCache    bool         `json:"from_cache"`
	CacheAgeSec  float64      `json:"cache_age_seconds"`
}

// FinancialReport represents a periodic financial statement or interim report.
type FinancialReport struct {
	TracingNo             int64     `json:"tracing_no"`
	Symbol                string    `json:"symbol"`
	CompanyName           string    `json:"company_name"`
	Title                 string    `json:"title"`
	ReportPeriod          string    `json:"report_period"`           // e.g. "3 Months", "6 Months", "9 Months", "12 Months (Annual)"
	FinancialPeriodShamsi *string   `json:"financial_period_shamsi"` // e.g. "1403/06/31"
	FinancialPeriodISO    *string   `json:"financial_period_iso"`    // e.g. "2024-09-21"
	IsAudited             bool      `json:"is_audited"`
	AuditStatus           string    `json:"audit_status"` // "Audited" or "Unaudited"
	PublishDateShamsi     string    `json:"publish_date_shamsi"`
	PublishDateGregorian  *string   `json:"publish_date_gregorian"`
	WebURL                string    `json:"web_url"`
	ExcelURL              *string   `json:"excel_url"`
	PdfURL                *string   `json:"pdf_url"`
	Currency              string    `json:"currency"`   // "IRR" (Rials)
	ScaleNote             string    `json:"scale_note"` // Scale warning
	AvailableFormats      []string  `json:"available_formats"`
	ExtractionStatus      string    `json:"extraction_status"`
	FetchedAt             time.Time `json:"fetched_at"`
}

// FinancialReportsResult represents a list of periodic financial statements.
type FinancialReportsResult struct {
	Symbol      string            `json:"symbol"`
	TotalFound  int               `json:"total_found"`
	Page        int               `json:"page"`
	Currency    string            `json:"currency"`
	ScaleNote   string            `json:"scale_note"`
	Reports     []FinancialReport `json:"reports"` // always [] if empty, never null
	FetchedAt   time.Time         `json:"fetched_at"`
	FromCache   bool              `json:"from_cache"`
	CacheAgeSec float64           `json:"cache_age_seconds"`
}

// AnnouncementSummary represents a structured, safe summary of an announcement with clear boundaries.
type AnnouncementSummary struct {
	TracingNo            int64            `json:"tracing_no"`
	Symbol               string           `json:"symbol"`
	CompanyName          string           `json:"company_name"`
	Title                string           `json:"title"`
	LetterCode           string           `json:"letter_code"`
	Category             string           `json:"category"`
	PublishDateShamsi    string           `json:"publish_date_shamsi"`
	PublishDateGregorian *string          `json:"publish_date_gregorian"`
	WebURL               string           `json:"web_url"`
	VerifiedMetadata     map[string]any   `json:"verified_metadata"`
	MissingData          []string         `json:"missing_data"`
	AvailableAttachments []AttachmentInfo `json:"available_attachments"`
	SafetyNotice         string           `json:"safety_notice"`
	FetchedAt            time.Time        `json:"fetched_at"`
	FromCache            bool             `json:"from_cache"`
	CacheAgeSec          float64          `json:"cache_age_seconds"`
}

// CompanyReportsResult represents all disclosures for a single company.
type CompanyReportsResult struct {
	Symbol      string       `json:"symbol"`
	CompanyName *string      `json:"company_name"`
	TotalFound  int          `json:"total_found"`
	Page        int          `json:"page"`
	Disclosures []Disclosure `json:"disclosures"` // always [] if empty, never null
	FetchedAt   time.Time    `json:"fetched_at"`
	FromCache   bool         `json:"from_cache"`
	CacheAgeSec float64      `json:"cache_age_seconds"`
}
