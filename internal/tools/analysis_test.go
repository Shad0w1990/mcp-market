package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"
)

func TestAnalyzeSymbolTechnicalsTool_Spec(t *testing.T) {
	tool := AnalyzeSymbolTechnicalsTool()
	if tool.Name != "analyze_symbol_technicals" {
		t.Errorf("expected tool name 'analyze_symbol_technicals', got %q", tool.Name)
	}

	if tool.Description == "" {
		t.Errorf("tool description is empty")
	}

	// Verify required properties
	props := tool.InputSchema.Properties
	if _, ok := props["symbol_or_inscode"]; !ok {
		t.Errorf("missing property 'symbol_or_inscode'")
	}
	if _, ok := props["limit"]; !ok {
		t.Errorf("missing property 'limit'")
	}
	if _, ok := props["price_source"]; !ok {
		t.Errorf("missing property 'price_source'")
	}
	if _, ok := props["rsi_period"]; !ok {
		t.Errorf("missing property 'rsi_period'")
	}
	if _, ok := props["macd_fast"]; !ok {
		t.Errorf("missing property 'macd_fast'")
	}

	foundRequired := false
	for _, req := range tool.InputSchema.Required {
		if req == "symbol_or_inscode" {
			foundRequired = true
			break
		}
	}
	if !foundRequired {
		t.Errorf("expected 'symbol_or_inscode' in Required array")
	}
}

func TestAnalyzeSymbolTechnicalsHandler_SuccessAndContract(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := AnalyzeSymbolTechnicalsHandler(client)

	// Call tool with mock instrument
	res, err := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"limit":             60,
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error result: %v", res.Content[0])
	}

	rawText := res.Content[0].(mcp.TextContent).Text
	var envelope contract.Response[technical.AnalysisResult]
	if err := json.Unmarshal([]byte(rawText), &envelope); err != nil {
		t.Fatalf("failed to parse JSON envelope: %v", err)
	}

	// Validate envelope contract
	if envelope.SchemaVersion != contract.CurrentSchemaVersion {
		t.Errorf("schema_version = %q, want %q", envelope.SchemaVersion, contract.CurrentSchemaVersion)
	}
	if envelope.Data == nil {
		t.Fatalf("expected non-nil data in envelope")
	}
	if envelope.Meta == nil {
		t.Fatalf("expected non-nil meta in envelope")
	}
	if envelope.Meta.Source != "tsetmc.com" {
		t.Errorf("meta.source = %q, want 'tsetmc.com'", envelope.Meta.Source)
	}
	if envelope.Meta.Timezone != "Asia/Tehran" {
		t.Errorf("meta.timezone = %q, want 'Asia/Tehran'", envelope.Meta.Timezone)
	}

	// Validate analysis content
	data := envelope.Data
	if data.Symbol == "" && data.InsCode == "" {
		t.Errorf("both symbol and ins_code are empty")
	}
	if data.CandleCount <= 0 {
		t.Errorf("expected positive candle count, got %d", data.CandleCount)
	}
	if data.IsAdjusted {
		t.Errorf("expected is_adjusted = false for raw exchange data")
	}
	if data.Disclaimer == "" {
		t.Errorf("disclaimer is empty")
	}

	// Verify warnings
	hasUnadjustedWarning := false
	for _, w := range envelope.Warnings {
		if w.Code == "UNADJUSTED_PRICE" {
			hasUnadjustedWarning = true
			break
		}
	}
	if !hasUnadjustedWarning {
		t.Errorf("missing UNADJUSTED_PRICE warning in envelope")
	}
}

func TestAnalyzeSymbolTechnicalsHandler_CustomParameters(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := AnalyzeSymbolTechnicalsHandler(client)

	res, err := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"limit":             50,
				"price_source":      "last_trade",
				"rsi_period":        10,
				"bb_period":         15,
				"bb_std_mult":       1.8,
				"macd_fast":         8,
				"macd_slow":         21,
				"macd_signal":       5,
				"atr_period":        10,
				"volume_sma_period": 10,
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error result")
	}

	var envelope contract.Response[technical.AnalysisResult]
	rawText := res.Content[0].(mcp.TextContent).Text
	if err := json.Unmarshal([]byte(rawText), &envelope); err != nil {
		t.Fatalf("JSON parse error: %v", err)
	}

	data := envelope.Data
	if data.PriceSourceUsed != "last_trade" {
		t.Errorf("price_source_used = %q, want 'last_trade'", data.PriceSourceUsed)
	}
	if data.ConfigUsed.RSIPeriod != 10 {
		t.Errorf("RSIPeriod = %d, want 10", data.ConfigUsed.RSIPeriod)
	}
	if data.ConfigUsed.BBPeriod != 15 {
		t.Errorf("BBPeriod = %d, want 15", data.ConfigUsed.BBPeriod)
	}
}

func TestAnalyzeSymbolTechnicalsHandler_ValidationErrors(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := AnalyzeSymbolTechnicalsHandler(client)

	// 1. Missing symbol_or_inscode
	res, _ := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{}},
	})
	if !res.IsError {
		t.Errorf("expected error for missing symbol_or_inscode")
	}

	// 2. Invalid price source
	res, _ = handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"price_source":      "invalid_source",
			},
		},
	})
	if !res.IsError {
		t.Errorf("expected error for invalid price_source")
	}

	// 3. Invalid MACD fast >= slow
	res, _ = handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"macd_fast":         26,
				"macd_slow":         12,
			},
		},
	})
	if !res.IsError {
		t.Errorf("expected error when MACD fast >= slow")
	}

	// 4. Non-existent symbol
	res, _ = handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "SYMBOL_NOT_FOUND",
			},
		},
	})
	if !res.IsError {
		t.Errorf("expected error for not found symbol")
	}

	// 5. Canceled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, _ = handler(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
			},
		},
	})
	if !res.IsError {
		t.Errorf("expected error on canceled context")
	}
	var errEnvelope contract.Response[any]
	_ = json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &errEnvelope)
	if errEnvelope.Error == nil || errEnvelope.Error.Code != contract.ErrUpstreamTimeout {
		t.Errorf("expected ErrUpstreamTimeout, got %v", errEnvelope.Error)
	}
}

func TestAnalyzeSymbolTechnicalsHandler_SkippedInvalidRecordsWarning(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceDailyList/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Mix of valid candles and invalid candles (pClosing <= 0)
		body := `{
			"closingPriceDaily": [
				{"pClosing": 100.0, "pDrCotVal": 100.0, "dEven": 20260101, "priceMax": 105.0, "priceMin": 95.0, "qTotTran5J": 1000},
				{"pClosing": 0.0, "pDrCotVal": 0.0, "dEven": 20260102, "priceMax": 0.0, "priceMin": 0.0, "qTotTran5J": 0},
				{"pClosing": 102.0, "pDrCotVal": 102.0, "dEven": 20260103, "priceMax": 106.0, "priceMin": 98.0, "qTotTran5J": 1200}
			]
		}`
		_, _ = w.Write([]byte(body))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := tsetmc.NewClient(opts)
	handler := AnalyzeSymbolTechnicalsHandler(client)

	res, err := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"limit":             15,
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed contract.Response[technical.AnalysisResult]
	_ = json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &parsed)

	foundWarning := false
	for _, w := range parsed.Warnings {
		if w.Code == "SKIPPED_INVALID_RECORDS" {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Errorf("expected SKIPPED_INVALID_RECORDS warning when invalid records exist")
	}
}
