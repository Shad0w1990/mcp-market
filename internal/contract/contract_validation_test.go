package contract

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestContract_JSONValidityAndTypes verifies the universal envelope schema and type consistency.
func TestContract_JSONValidityAndTypes(t *testing.T) {
	meta := NewMeta("tsetmc")
	meta.Units["price"] = "IRR"
	meta.Units["volume"] = "SHARES"

	type DummyPayload struct {
		Ticker string  `json:"ticker"`
		Price  float64 `json:"price"`
	}

	payload := DummyPayload{
		Ticker: "فولاد",
		Price:  4520.0,
	}

	resp := Success(payload, &meta)
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Verify required keys
	for _, key := range []string{"schema_version", "status", "data", "meta", "warnings", "error"} {
		if _, exists := raw[key]; !exists {
			t.Errorf("Missing root contract key %q", key)
		}
	}

	if raw["schema_version"] != CurrentSchemaVersion {
		t.Errorf("schema_version = %v, want %v", raw["schema_version"], CurrentSchemaVersion)
	}
	if raw["status"] != "success" {
		t.Errorf("status = %v, want 'success'", raw["status"])
	}
	if raw["error"] != nil {
		t.Errorf("error = %v, want null", raw["error"])
	}
}

// TestContract_NullableVsOmitted verifies nullable fields serialize as explicit null.
func TestContract_NullableVsOmitted(t *testing.T) {
	meta := NewMeta("tsetmc")
	meta.AsOf = nil
	meta.TradingDate = nil

	type NullableTestStruct struct {
		InsCode     string   `json:"ins_code"`
		EnglishName *string  `json:"english_name"`
		MinPrice    *float64 `json:"min_price"`
	}

	item := NullableTestStruct{
		InsCode:     "35700344742885862",
		EnglishName: nil,
		MinPrice:    nil,
	}

	resp := Success(item, &meta)
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	raw := string(b)
	if !strings.Contains(raw, `"as_of":null`) {
		t.Errorf("as_of must be explicit null: %s", raw)
	}
	if !strings.Contains(raw, `"trading_date":null`) {
		t.Errorf("trading_date must be explicit null: %s", raw)
	}
	if !strings.Contains(raw, `"english_name":null`) {
		t.Errorf("english_name must be explicit null: %s", raw)
	}
	if !strings.Contains(raw, `"min_price":null`) {
		t.Errorf("min_price must be explicit null: %s", raw)
	}
}

// TestContract_EmptyListSerialization verifies zero-result collections serialize as [] not null.
func TestContract_EmptyListSerialization(t *testing.T) {
	meta := NewMeta("tsetmc")

	type ListContainer struct {
		Items []string `json:"items"`
	}

	// Non-nil empty slice
	container := ListContainer{
		Items: []string{},
	}

	resp := Success(container, &meta)
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	raw := string(b)
	if !strings.Contains(raw, `"items":[]`) {
		t.Errorf("empty items must serialize as [], got: %s", raw)
	}
	if !strings.Contains(raw, `"warnings":[]`) {
		t.Errorf("warnings must serialize as [], got: %s", raw)
	}
}

// TestContract_LargeIntegerSafety verifies 17-digit InsCode remains string to prevent precision loss.
func TestContract_LargeIntegerSafety(t *testing.T) {
	insCode := "35700344742885862" // 17 digits, exceeds JavaScript Number.MAX_SAFE_INTEGER (9007199254740991)

	type InstrumentRef struct {
		InsCode string `json:"ins_code"`
	}

	meta := NewMeta("tsetmc")
	resp := Success(InstrumentRef{InsCode: insCode}, &meta)
	b, _ := json.Marshal(resp)

	raw := string(b)
	// Must be enclosed in quotes
	if !strings.Contains(raw, `"ins_code":"35700344742885862"`) {
		t.Errorf("ins_code must be serialized as string to avoid IEEE-754 precision loss: %s", raw)
	}
}

// TestContract_FinancialNumbersNoCommas verifies numeric values have no formatting commas or string types.
func TestContract_FinancialNumbersNoCommas(t *testing.T) {
	type FinancialData struct {
		Price  float64 `json:"price"`
		Volume int64   `json:"volume"`
		Value  float64 `json:"value"`
	}

	data := FinancialData{
		Price:  12500.5,
		Volume: 15400300,
		Value:  192503750000.0,
	}

	meta := NewMeta("tsetmc")
	resp := Success(data, &meta)
	b, _ := json.Marshal(resp)

	var parsed map[string]any
	_ = json.Unmarshal(b, &parsed)
	dataMap := parsed["data"].(map[string]any)

	// Ensure they unmarshal as numeric types (float64 in generic JSON maps)
	if _, ok := dataMap["price"].(float64); !ok {
		t.Errorf("price should be numeric, got %T", dataMap["price"])
	}
	if _, ok := dataMap["volume"].(float64); !ok {
		t.Errorf("volume should be numeric, got %T", dataMap["volume"])
	}
	if _, ok := dataMap["value"].(float64); !ok {
		t.Errorf("value should be numeric, got %T", dataMap["value"])
	}

	raw := string(b)
	if strings.Contains(raw, "15,400,300") || strings.Contains(raw, "12,500") {
		t.Errorf("JSON contains formatted number with commas: %s", raw)
	}
}

// TestContract_UnadjustedPriceWarning verifies warning code and presence for raw price outputs.
func TestContract_UnadjustedPriceWarning(t *testing.T) {
	meta := NewMeta("tsetmc")
	warn := Warning{
		Code:     "UNADJUSTED_PRICE",
		Message:  "Price values are raw and unadjusted for corporate actions or capital increases (بدون تعدیل)",
		Severity: "info",
	}

	type PricePayload struct {
		IsAdjusted bool    `json:"is_adjusted"`
		Price      float64 `json:"price"`
	}

	data := PricePayload{
		IsAdjusted: false,
		Price:      3300.0,
	}

	resp := Success(data, &meta, warn)
	b, _ := json.Marshal(resp)

	raw := string(b)
	if !strings.Contains(raw, `"is_adjusted":false`) {
		t.Errorf("is_adjusted must be false: %s", raw)
	}
	if !strings.Contains(raw, `"code":"UNADJUSTED_PRICE"`) {
		t.Errorf("warnings must contain UNADJUSTED_PRICE: %s", raw)
	}
}

// TestContract_ErrorStructureAndNoSecrets verifies error envelopes convey machine-readable codes without leaking secrets.
func TestContract_ErrorStructureAndNoSecrets(t *testing.T) {
	callResult, err := ToErrorToolResultWithSource(
		ErrCodeNotFound,
		"Symbol 'UNKNOWN_XYZ' not found in Tehran Stock Exchange registry",
		false,
		"tsetmc",
		map[string]any{"symbol": "UNKNOWN_XYZ"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !callResult.IsError {
		t.Fatalf("expected CallToolResult.IsError = true")
	}

	textContent, ok := callResult.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected mcp.TextContent, got %T", callResult.Content[0])
	}
	text := textContent.Text
	if strings.Contains(text, "password") || strings.Contains(text, "token") || strings.Contains(text, "secret") {
		t.Errorf("leaked sensitive info in error response: %s", text)
	}
	if strings.Contains(text, ".go:") || strings.Contains(text, "goroutine ") {
		t.Errorf("leaked stack trace in error response: %s", text)
	}

	var parsed Response[any]
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		t.Fatalf("error response is not valid JSON: %v", err)
	}
	if parsed.Error == nil {
		t.Fatalf("expected non-nil ErrorInfo in error response")
	}
	if parsed.Error.Code != ErrCodeNotFound {
		t.Errorf("error.code = %v, want %v", parsed.Error.Code, ErrCodeNotFound)
	}
	if parsed.Error.Retryable != false {
		t.Errorf("expected retryable = false for not found error")
	}
}

// TestContract_TimestampRFC3339 verifies fetched_at is in valid ISO-8601 / RFC-3339 UTC format.
func TestContract_TimestampRFC3339(t *testing.T) {
	meta := NewMeta("tsetmc")
	_, err := time.Parse(time.RFC3339, meta.FetchedAt)
	if err != nil {
		t.Errorf("FetchedAt is not valid RFC3339: %s (%v)", meta.FetchedAt, err)
	}
}

// TestContract_PartialSuccessAndQualityWarnings verifies partial success state and warning inclusion.
func TestContract_PartialSuccessAndQualityWarnings(t *testing.T) {
	meta := NewMeta("codal")
	warn := Warning{
		Code:     "MISSING_SECTION",
		Message:  "Auditor's detailed notes are not available in search metadata",
		Severity: "info",
	}

	payload := map[string]string{"symbol": "فولاد"}
	resp := PartialSuccess(payload, &meta, warn)

	if resp.Status != StatusPartialSuccess {
		t.Errorf("expected status 'partial_success', got %s", resp.Status)
	}
	if !resp.Meta.IsPartial {
		t.Errorf("expected meta.IsPartial = true")
	}
	if len(resp.Warnings) != 1 || resp.Warnings[0].Code != "MISSING_SECTION" {
		t.Errorf("expected MISSING_SECTION warning")
	}
}

// TestContract_PersianUTF8Integrity verifies Persian characters are preserved across serialization.
func TestContract_PersianUTF8Integrity(t *testing.T) {
	type CompanyProfile struct {
		Name   string `json:"name"`
		Sector string `json:"sector"`
	}

	profile := CompanyProfile{
		Name:   "شرکت فولاد مبارکه اصفهان (سهامی عام)",
		Sector: "فلزات اساسی و استخراج کانه‌های فلزی",
	}

	meta := NewMeta("tsetmc")
	resp := Success(profile, &meta)
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var parsed Response[CompanyProfile]
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if parsed.Data.Name != profile.Name {
		t.Errorf("name mismatch: got %q, want %q", parsed.Data.Name, profile.Name)
	}
	if parsed.Data.Sector != profile.Sector {
		t.Errorf("sector mismatch: got %q, want %q", parsed.Data.Sector, profile.Sector)
	}
}

// TestContract_DualCalendarAndLeapYears verifies dual calendar dates serialize properly.
func TestContract_DualCalendarAndLeapYears(t *testing.T) {
	type CalendarRecord struct {
		DateShamsi    string `json:"date_shamsi"`
		DateGregorian string `json:"date_gregorian"`
		IsLeapYear    bool   `json:"is_leap_year"`
	}

	record := CalendarRecord{
		DateShamsi:    "1403/12/30",
		DateGregorian: "2025-03-20",
		IsLeapYear:    true,
	}

	meta := NewMeta("tsetmc")
	resp := Success(record, &meta)
	b, _ := json.Marshal(resp)

	raw := string(b)
	if !strings.Contains(raw, `"date_shamsi":"1403/12/30"`) {
		t.Errorf("missing date_shamsi: %s", raw)
	}
	if !strings.Contains(raw, `"date_gregorian":"2025-03-20"`) {
		t.Errorf("missing date_gregorian: %s", raw)
	}
}
