package codal

// RawSearchResponse represents the top-level JSON response from search.codal.ir/api/search/v2/q
type RawSearchResponse struct {
	Page       int         `json:"Page"`
	Total      int         `json:"Total"`
	Letters    []RawLetter `json:"Letters"`
	IsAttacker bool        `json:"IsAttacker"`
}

// RawSuperVision represents the supervision metadata attached to a letter
type RawSuperVision struct {
	UnderSupervision int      `json:"UnderSupervision"`
	AdditionalInfo   string   `json:"AdditionalInfo"`
	Reasons          []string `json:"Reasons"`
}

// RawLetter represents an individual letter item from the Codal search API
type RawLetter struct {
	Id               int64           `json:"Id"`
	Symbol           string          `json:"Symbol"`
	CompanyName      string          `json:"CompanyName"`
	Title            string          `json:"Title"`
	LetterCode       string          `json:"LetterCode"`
	SentDateTime     string          `json:"SentDateTime"`
	PublishDateTime  string          `json:"PublishDateTime"`
	HasHtml          bool            `json:"HasHtml"`
	HasExcel         bool            `json:"HasExcel"`
	HasPdf           bool            `json:"HasPdf"`
	HasXbrl          bool            `json:"HasXbrl"`
	HasAttachment    bool            `json:"HasAttachment"`
	Url              string          `json:"Url"`
	PdfUrl           string          `json:"PdfUrl"`
	ExcelUrl         string          `json:"ExcelUrl"`
	XbrlUrl          string          `json:"XbrlUrl"`
	AttachmentUrl    string          `json:"AttachmentUrl"`
	UnderSupervision int             `json:"UnderSupervision"`
	Audited          bool            `json:"Audited"`
	IsEstimate       bool            `json:"IsEstimate"`
	TracingNo        int64           `json:"TracingNo"`
	SuperVision      *RawSuperVision `json:"SuperVision,omitempty"`
}
