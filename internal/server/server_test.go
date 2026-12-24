package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mcp-market/internal/config"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/provider/tsetmc"
)

type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   any             `json:"error,omitempty"`
}

func setupMockAPIsForServerTest() (*httptest.Server, *httptest.Server) {
	tsetmcMux := http.NewServeMux()
	tsetmcMux.HandleFunc("/api/Index/GetIndexB1LastAll/SelectedIndexes/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureMarketOverviewJSON))
	})
	tsetmcMux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureInstrumentSearchJSON))
	})
	mockTSETMC := httptest.NewServer(tsetmcMux)

	codalMux := http.NewServeMux()
	codalMux.HandleFunc("/api/search/v2/q", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(codal.SampleCodalSearchJSON))
	})
	mockCodal := httptest.NewServer(codalMux)

	return mockTSETMC, mockCodal
}

func TestServerInitialization(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := NewServer(cfg)
	if srv == nil {
		t.Fatalf("expected non-nil server")
	}
	if srv.GetMCPServer() == nil {
		t.Fatalf("expected non-nil MCPServer")
	}
	if srv.GetTSETMCClient() == nil {
		t.Fatalf("expected non-nil TSETMC client")
	}
	if srv.GetCodalClient() == nil {
		t.Fatalf("expected non-nil Codal client")
	}
}

func TestServerProtocolHandshakeAndAllTools(t *testing.T) {
	mockTSETMC, mockCodal := setupMockAPIsForServerTest()
	defer mockTSETMC.Close()
	defer mockCodal.Close()

	cfg := config.DefaultConfig()
	cfg.TSETMCBaseURL = mockTSETMC.URL
	cfg.CodalBaseURL = mockCodal.URL
	srv := NewServer(cfg)

	serverStdinR, clientStdinW := io.Pipe()
	clientStdoutR, serverStdoutW := io.Pipe()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serverErrChan := make(chan error, 1)
	go func() {
		serverErrChan <- srv.ServeStdio(ctx, serverStdinR, serverStdoutW)
	}()

	scanner := bufio.NewScanner(clientStdoutR)
	writer := bufio.NewWriter(clientStdinW)

	sendMsg := func(method string, id any, params any) {
		req := jsonRPCRequest{
			JSONRPC: "2.0",
			ID:      id,
			Method:  method,
			Params:  params,
		}
		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("failed to marshal request: %v", err)
		}
		_, _ = writer.Write(data)
		_, _ = writer.WriteString("\n")
		_ = writer.Flush()
	}

	readResp := func() *jsonRPCResponse {
		if !scanner.Scan() {
			t.Fatalf("scanner failed or closed: %v", scanner.Err())
		}
		line := scanner.Bytes()
		var resp jsonRPCResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			t.Fatalf("failed to parse response '%s': %v", string(line), err)
		}
		return &resp
	}

	// 1. initialize
	initParams := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "TestClient",
			"version": "1.0.0",
		},
	}
	sendMsg("initialize", 1, initParams)
	initResp := readResp()
	if initResp.Error != nil {
		t.Fatalf("initialize returned error: %v", initResp.Error)
	}

	// 2. initialized notification
	notifyReq := map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	}
	notifyBytes, _ := json.Marshal(notifyReq)
	_, _ = writer.Write(notifyBytes)
	_, _ = writer.WriteString("\n")
	_ = writer.Flush()

	// 3. tools/list - should return all 14 tools
	sendMsg("tools/list", 2, map[string]any{})
	toolsResp := readResp()
	if toolsResp.Error != nil {
		t.Fatalf("tools/list returned error: %v", toolsResp.Error)
	}

	var toolsResult struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(toolsResp.Result, &toolsResult); err != nil {
		t.Fatalf("failed to unmarshal tools result: %v", err)
	}

	expectedTools := map[string]bool{
		"health_check":                   false,
		"get_server_info":                false,
		"search_symbols":                 false,
		"get_market_overview":            false,
		"get_market_breadth":             false,
		"get_index_history":              false,
		"get_symbol_info":                false,
		"get_symbol_price":               false,
		"get_symbol_order_book":          false,
		"get_symbol_client_type":         false,
		"get_symbol_history":             false,
		"search_codal_disclosures":       false,
		"get_codal_disclosure":           false,
		"get_codal_financial_reports":    false,
		"get_codal_announcement_summary": false,
		"get_codal_company_reports":      false,
		"analyze_symbol_technicals":      false,
		"record_corporate_action":        false,
		"list_corporate_actions":         false,
		"record_market_event":            false,
		"list_market_events":             false,
		"get_event_impact":               false,
		"get_macro_snapshot":             false,
		"record_macro_override":          false,
		"get_asset_macro_sensitivity":    false,
		"assess_systemic_risk":           false,
		"screen_stocks":                  false,
	}

	for _, tool := range toolsResult.Tools {
		if _, ok := expectedTools[tool.Name]; ok {
			expectedTools[tool.Name] = true
		}
	}

	for name, found := range expectedTools {
		if !found {
			t.Errorf("tool '%s' not found in tools/list response", name)
		}
	}

	// 4. Test calling search_symbols via MCP JSON-RPC
	sendMsg("tools/call", 3, map[string]any{
		"name": "search_symbols",
		"arguments": map[string]any{
			"query": "فولاد",
		},
	})
	callSearchResp := readResp()
	if callSearchResp.Error != nil {
		t.Fatalf("search_symbols call returned error: %v", callSearchResp.Error)
	}
	if !strings.Contains(string(callSearchResp.Result), "کگل") {
		t.Errorf("expected 'کگل' in search result, got: %s", string(callSearchResp.Result))
	}

	// 5. Test calling get_market_overview via MCP JSON-RPC
	sendMsg("tools/call", 4, map[string]any{
		"name": "get_market_overview",
		"arguments": map[string]any{
			"market_id": 1,
		},
	})
	callOverviewResp := readResp()
	if callOverviewResp.Error != nil {
		t.Fatalf("get_market_overview call returned error: %v", callOverviewResp.Error)
	}
	if !strings.Contains(string(callOverviewResp.Result), "2165219") {
		t.Errorf("expected overall index in result, got: %s", string(callOverviewResp.Result))
	}

	// 6. Test calling search_codal_disclosures via MCP JSON-RPC
	sendMsg("tools/call", 5, map[string]any{
		"name": "search_codal_disclosures",
		"arguments": map[string]any{
			"symbol": "فولاد",
			"page":   1,
		},
	})
	callCodalResp := readResp()
	if callCodalResp.Error != nil {
		t.Fatalf("search_codal_disclosures call returned error: %v", callCodalResp.Error)
	}
	if !strings.Contains(string(callCodalResp.Result), "1605314") {
		t.Errorf("expected tracing number 1605314 in codal search result, got: %s", string(callCodalResp.Result))
	}

	_ = clientStdinW.Close()
	_ = serverStdoutW.Close()
	cancel()
}

func TestStderrLoggingDoesNotPolluteStdout(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := NewServer(cfg)

	var stdoutBuf bytes.Buffer
	stdinBuf := bytes.NewBuffer([]byte{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_ = srv.ServeStdio(ctx, stdinBuf, &stdoutBuf)

	lines := strings.Split(strings.TrimSpace(stdoutBuf.String()), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			t.Errorf("found non-JSON message on stdout: %s", line)
		}
	}
}
