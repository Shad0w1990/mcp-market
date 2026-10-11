package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
)

func setupMockClient(t *testing.T) (*tsetmc.Client, func()) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/Index/GetIndexB1LastAll/SelectedIndexes/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureMarketOverviewJSON))
	})

	mux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "NOT_FOUND") {
			_, _ = w.Write([]byte(`{"instrumentSearch": []}`))
			return
		}
		_, _ = w.Write([]byte(tsetmc.FixtureInstrumentSearchJSON))
	})

	mux.HandleFunc("/api/Instrument/GetInstrumentInfo/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureInstrumentInfoJSON))
	})

	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceInfo/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureClosingPriceInfoJSON))
	})

	mux.HandleFunc("/api/BestLimits/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureBestLimitsJSON))
	})

	mux.HandleFunc("/api/ClientType/GetClientType/35700344742885862/1/0", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureClientTypeJSON))
	})

	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceDailyList/35700344742885862/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureDailyHistoryJSON))
	})

	srv := httptest.NewServer(mux)

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := tsetmc.NewClient(opts)

	cleanup := func() {
		srv.Close()
	}
	return client, cleanup
}

func TestTool_SearchSymbols(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SearchSymbolsHandler(client)

	// 1. Valid call
	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"query": "فولاد",
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected successful call, got error: %+v", res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.SearchSymbolsOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.SchemaVersion != "1.0.0" {
		t.Errorf("schema_version = %v, want 1.0.0", env.SchemaVersion)
	}
	if env.Status != contract.StatusSuccess {
		t.Errorf("status = %v, want success", env.Status)
	}
	if env.Data == nil || env.Data.Query != "فولاد" {
		t.Errorf("unexpected query in data: %+v", env.Data)
	}
	if env.Meta.Source != "tsetmc.com" {
		t.Errorf("meta.source = %v, want tsetmc.com", env.Meta.Source)
	}

	// 2. Validation error (empty query)
	badReq := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"query": "",
			},
		},
	}
	badRes, err := handler(context.Background(), badReq)
	if err != nil {
		t.Fatalf("unexpected handler error on bad req: %v", err)
	}
	if !badRes.IsError {
		t.Errorf("expected IsError=true on empty query")
	}
}

func TestTool_MarketOverview(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := MarketOverviewHandler(client)

	// Valid call
	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"market_id": 1,
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("market overview failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.MarketOverviewOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Status != contract.StatusSuccess {
		t.Errorf("status = %v, want success", env.Status)
	}
	if env.Data == nil || env.Data.MarketID != 1 {
		t.Errorf("unexpected MarketID: %+v", env.Data)
	}

	// Validation error (invalid market_id)
	badReq := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"market_id": 5,
			},
		},
	}
	badRes, err := handler(context.Background(), badReq)
	if err != nil {
		t.Fatalf("unexpected handler error on bad req: %v", err)
	}
	if !badRes.IsError {
		t.Errorf("expected IsError=true on invalid market_id")
	}
}

func TestTool_SymbolInfo(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolInfoHandler(client)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("symbol info failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.SymbolInfoOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Data == nil || env.Data.Identity.Symbol != "کگل" {
		t.Errorf("unexpected symbol in info output: %+v", env.Data)
	}
}

func TestTool_SymbolPrice(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolPriceHandler(client)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("symbol price failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.SymbolPriceOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Data == nil || env.Data.IsAdjusted != false {
		t.Errorf("expected IsAdjusted=false, got: %+v", env.Data)
	}
	if len(env.Warnings) == 0 || env.Warnings[0].Code != "UNADJUSTED_PRICE" {
		t.Errorf("expected UNADJUSTED_PRICE warning, got: %+v", env.Warnings)
	}
}

func TestTool_SymbolOrderBook(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolOrderBookHandler(client)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("order book failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.OrderBookOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Data == nil || len(env.Data.Bids) == 0 {
		t.Errorf("expected non-empty bids order book: %+v", env.Data)
	}
}

func TestTool_SymbolClientType(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolClientTypeHandler(client)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("client type failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.ClientTypeOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Data == nil || env.Data.Individual.BuyVolume == 0 {
		t.Errorf("expected individual buy volume: %+v", env.Data)
	}
}

func TestTool_SymbolHistory(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolHistoryHandler(client)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol_or_inscode": "35700344742885862",
				"limit":             30,
			},
		},
	}
	res, err := handler(context.Background(), req)
	if err != nil || res.IsError {
		t.Fatalf("symbol history failed: err=%v, res=%+v", err, res)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[tsetmc.SymbolHistoryOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON envelope: %v", err)
	}
	if env.Data == nil || env.Data.ReturnedRecords != 2 {
		t.Errorf("expected 2 returned records: %+v", env.Data)
	}
	if len(env.Warnings) == 0 || env.Warnings[0].Code != "UNADJUSTED_PRICE" {
		t.Errorf("expected UNADJUSTED_PRICE warning on history, got: %+v", env.Warnings)
	}
}
