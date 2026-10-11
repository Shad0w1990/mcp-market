package contract

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestEnvelope_SuccessSerialization(t *testing.T) {
	meta := NewMeta("tsetmc")
	asOf := "12:30:00"
	tradingDate := "2026-10-11"
	meta.AsOf = &asOf
	meta.TradingDate = &tradingDate
	meta.Units["price"] = "IRR"

	type SampleData struct {
		Symbol string   `json:"symbol"`
		Items  []string `json:"items"`
	}

	data := SampleData{
		Symbol: "فولاد",
		Items:  []string{},
	}

	resp := Success(data, &meta)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal success response: %v", err)
	}

	raw := string(bytes)
	if !strings.Contains(raw, `"schema_version":"1.0.0"`) {
		t.Errorf("missing schema_version in JSON: %s", raw)
	}
	if !strings.Contains(raw, `"status":"success"`) {
		t.Errorf("missing status success: %s", raw)
	}
	if !strings.Contains(raw, `"warnings":[]`) {
		t.Errorf("warnings should be empty array, not null: %s", raw)
	}
	if !strings.Contains(raw, `"error":null`) {
		t.Errorf("error should be null: %s", raw)
	}
	if !strings.Contains(raw, `"as_of":"12:30:00"`) {
		t.Errorf("missing as_of: %s", raw)
	}
}

func TestEnvelope_PartialSuccessWithWarnings(t *testing.T) {
	meta := NewMeta("tsetmc")
	data := map[string]string{"key": "value"}
	warn := Warning{
		Code:    "UNADJUSTED_PRICE",
		Message: "Historical prices are raw unadjusted trading prices",
	}

	resp := PartialSuccess(data, &meta, warn)
	if resp.Status != StatusPartialSuccess {
		t.Errorf("expected status partial_success, got %s", resp.Status)
	}
	if len(resp.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(resp.Warnings))
	}
	if !resp.Meta.IsPartial {
		t.Errorf("meta.IsPartial should be true")
	}
}

func TestEnvelope_ErrorSerialization(t *testing.T) {
	callResult, err := ToErrorToolResultWithSource(
		ErrCodeNotFound,
		"Symbol 'XYZ' not found",
		false,
		"tsetmc",
		map[string]any{"symbol": "XYZ"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !callResult.IsError {
		t.Fatalf("expected callResult.IsError = true")
	}

	textContent, ok := callResult.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected mcp.TextContent, got %T", callResult.Content[0])
	}
	text := textContent.Text
	var parsed Response[any]
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		t.Fatalf("failed to parse error json: %v", err)
	}

	if parsed.Status != StatusError {
		t.Errorf("status = %s, want error", parsed.Status)
	}
	if parsed.Error == nil {
		t.Fatalf("expected non-nil ErrorInfo")
	}
	if parsed.Error.Code != ErrCodeNotFound {
		t.Errorf("code = %s, want NOT_FOUND", parsed.Error.Code)
	}
	if parsed.Error.Retryable != false {
		t.Errorf("retryable should be false")
	}
	if parsed.Data != nil {
		t.Errorf("data should be null on error")
	}
}
