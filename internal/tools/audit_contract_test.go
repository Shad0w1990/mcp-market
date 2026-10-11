package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"mcp-market/internal/config"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestAudit_All15ToolsSuccessContract executes all 15 tool handlers against mock fixtures
// and validates the universal Output Contract rigorously.
func TestAudit_All15ToolsSuccessContract(t *testing.T) {
	tsetmcClient, cleanupTsetmc := setupMockClient(t)
	defer cleanupTsetmc()

	codalClient, cleanupCodal := setupMockCodalClient(t)
	defer cleanupCodal()

	cfg := config.DefaultConfig()
	startTime := time.Now().Add(-1 * time.Hour)

	// All 15 registered tools and their test execution requests
	toolsToAudit := []struct {
		name         string
		handler      func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
		args         map[string]any
		wantSource   string
		wantCalendar string
		wantTimezone string
	}{
		// 1. health_check
		{
			name:         "health_check",
			handler:      HealthCheckHandler(startTime),
			args:         map[string]any{},
			wantSource:   "IranMarketMCP Engine",
			wantCalendar: "gregorian",
			wantTimezone: "UTC",
		},
		// 2. get_server_info
		{
			name:         "get_server_info",
			handler:      ServerInfoHandler(cfg),
			args:         map[string]any{},
			wantSource:   "IranMarketMCP Engine",
			wantCalendar: "gregorian",
			wantTimezone: "UTC",
		},
		// 3. search_symbols
		{
			name:         "search_symbols",
			handler:      SearchSymbolsHandler(tsetmcClient),
			args:         map[string]any{"query": "فولاد"},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 4. get_market_overview
		{
			name:         "get_market_overview",
			handler:      MarketOverviewHandler(tsetmcClient),
			args:         map[string]any{"market_id": 1},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 5. get_symbol_info
		{
			name:         "get_symbol_info",
			handler:      SymbolInfoHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862"},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 6. get_symbol_price
		{
			name:         "get_symbol_price",
			handler:      SymbolPriceHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862"},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 7. get_symbol_order_book
		{
			name:         "get_symbol_order_book",
			handler:      SymbolOrderBookHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862"},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 8. get_symbol_client_type
		{
			name:         "get_symbol_client_type",
			handler:      SymbolClientTypeHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862"},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 9. get_symbol_history
		{
			name:         "get_symbol_history",
			handler:      SymbolHistoryHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862", "limit": 30},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
		// 10. search_codal_disclosures
		{
			name:         "search_codal_disclosures",
			handler:      SearchCodalDisclosuresHandler(codalClient),
			args:         map[string]any{"page_size": 10},
			wantSource:   "codal.ir",
			wantCalendar: "solar_hijri",
			wantTimezone: "Asia/Tehran",
		},
		// 11. get_codal_disclosure
		{
			name:         "get_codal_disclosure",
			handler:      GetCodalDisclosureHandler(codalClient),
			args:         map[string]any{"tracing_no": 1605314},
			wantSource:   "codal.ir",
			wantCalendar: "solar_hijri",
			wantTimezone: "Asia/Tehran",
		},
		// 12. get_codal_financial_reports
		{
			name:         "get_codal_financial_reports",
			handler:      GetCodalFinancialReportsHandler(codalClient),
			args:         map[string]any{"symbol": "فولاد"},
			wantSource:   "codal.ir",
			wantCalendar: "solar_hijri",
			wantTimezone: "Asia/Tehran",
		},
		// 13. get_codal_announcement_summary
		{
			name:         "get_codal_announcement_summary",
			handler:      GetCodalAnnouncementSummaryHandler(codalClient),
			args:         map[string]any{"tracing_no": 1605314},
			wantSource:   "codal.ir",
			wantCalendar: "solar_hijri",
			wantTimezone: "Asia/Tehran",
		},
		// 14. get_codal_company_reports
		{
			name:         "get_codal_company_reports",
			handler:      GetCodalCompanyReportsHandler(codalClient),
			args:         map[string]any{"symbol": "فولاد"},
			wantSource:   "codal.ir",
			wantCalendar: "solar_hijri",
			wantTimezone: "Asia/Tehran",
		},
		// 15. analyze_symbol_technicals
		{
			name:         "analyze_symbol_technicals",
			handler:      AnalyzeSymbolTechnicalsHandler(tsetmcClient),
			args:         map[string]any{"symbol_or_inscode": "35700344742885862", "limit": 60},
			wantSource:   "tsetmc.com",
			wantCalendar: "gregorian",
			wantTimezone: "Asia/Tehran",
		},
	}

	if len(toolsToAudit) != 15 {
		t.Fatalf("Expected exactly 15 tools to audit, got %d", len(toolsToAudit))
	}

	ctx := context.Background()

	for _, tt := range toolsToAudit {
		t.Run(tt.name, func(t *testing.T) {
			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      tt.name,
					Arguments: tt.args,
				},
			}

			res, err := tt.handler(ctx, req)
			if err != nil {
				t.Fatalf("[%s] unexpected handler error: %v", tt.name, err)
			}
			if res == nil {
				t.Fatalf("[%s] nil CallToolResult returned", tt.name)
			}
			if res.IsError {
				t.Fatalf("[%s] CallToolResult.IsError = true for valid request", tt.name)
			}
			if len(res.Content) == 0 {
				t.Fatalf("[%s] no content in CallToolResult", tt.name)
			}

			textContent, ok := res.Content[0].(mcp.TextContent)
			if !ok {
				t.Fatalf("[%s] content[0] is not TextContent", tt.name)
			}

			// Parse JSON envelope
			var raw map[string]any
			if err := json.Unmarshal([]byte(textContent.Text), &raw); err != nil {
				t.Fatalf("[%s] invalid JSON in tool result text: %v\nJSON:\n%s", tt.name, err, textContent.Text)
			}

			// 1. Verify schema_version
			if raw["schema_version"] != "1.0.0" {
				t.Errorf("[%s] schema_version = %v, want '1.0.0'", tt.name, raw["schema_version"])
			}

			// 2. Verify status
			status, ok := raw["status"].(string)
			if !ok || (status != "success" && status != "partial_success") {
				t.Errorf("[%s] status = %v, want 'success' or 'partial_success'", tt.name, raw["status"])
			}

			// 3. Verify error is null on success
			if raw["error"] != nil {
				t.Errorf("[%s] error must be null on success, got %v", tt.name, raw["error"])
			}

			// 4. Verify data is not null
			if raw["data"] == nil {
				t.Errorf("[%s] data must not be null on success", tt.name)
			}

			// 5. Verify warnings is an array
			if _, ok := raw["warnings"].([]any); !ok {
				t.Errorf("[%s] warnings must be a JSON array, got %T", tt.name, raw["warnings"])
			}

			// 6. Verify meta fields
			meta, ok := raw["meta"].(map[string]any)
			if !ok {
				t.Fatalf("[%s] meta is missing or not a JSON object", tt.name)
			}

			if meta["source"] != tt.wantSource {
				t.Errorf("[%s] meta.source = %v, want %q", tt.name, meta["source"], tt.wantSource)
			}

			// Critical audit check: calendar must NEVER be empty string
			cal, ok := meta["calendar"].(string)
			if !ok || cal == "" {
				t.Errorf("[%s] CRITICAL: meta.calendar must not be empty! Got %q", tt.name, cal)
			}
			if cal != tt.wantCalendar {
				t.Errorf("[%s] meta.calendar = %q, want %q", tt.name, cal, tt.wantCalendar)
			}

			// Critical audit check: timezone must NEVER be empty string
			tz, ok := meta["timezone"].(string)
			if !ok || tz == "" {
				t.Errorf("[%s] CRITICAL: meta.timezone must not be empty! Got %q", tt.name, tz)
			}
			if tz != tt.wantTimezone {
				t.Errorf("[%s] meta.timezone = %q, want %q", tt.name, tz, tt.wantTimezone)
			}

			// FetchedAt must be valid RFC-3339
			fetchedAtStr, ok := meta["fetched_at"].(string)
			if !ok || fetchedAtStr == "" {
				t.Errorf("[%s] meta.fetched_at is missing", tt.name)
			} else {
				if _, err := time.Parse(time.RFC3339, fetchedAtStr); err != nil {
					t.Errorf("[%s] meta.fetched_at is not valid RFC3339: %q (%v)", tt.name, fetchedAtStr, err)
				}
			}

			// Verify is_partial matches status
			isPartial, _ := meta["is_partial"].(bool)
			if status == "success" && isPartial {
				t.Errorf("[%s] meta.is_partial is true while status is 'success'", tt.name)
			}
			if status == "partial_success" && !isPartial {
				t.Errorf("[%s] meta.is_partial is false while status is 'partial_success'", tt.name)
			}
		})
	}
}

// TestAudit_CodalDisclosure1605314StrictAudit verifies that get_codal_disclosure for tracing_no 1605314
// returns exact fields matching the real fixture and Iranian local timezone (+03:30).
func TestAudit_CodalDisclosure1605314StrictAudit(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := GetCodalDisclosureHandler(client)
	res, err := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{"tracing_no": 1605314},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed contract.Response[codal.Disclosure]
	rawText := res.Content[0].(mcp.TextContent).Text
	if err := json.Unmarshal([]byte(rawText), &parsed); err != nil {
		t.Fatalf("JSON parse error: %v", err)
	}

	d := parsed.Data
	if d == nil {
		t.Fatalf("disclosure data is null")
	}

	// 1. Audit Title (Persian normalized)
	wantTitle := "اطلاعات و صورت های مالی میاندوره ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده)"
	if d.Title != wantTitle {
		t.Errorf("Title mismatch:\n got:  %q\n want: %q", d.Title, wantTitle)
	}

	// 2. Audit LetterCode (Persian normalized digits)
	if d.LetterCode != "ن-31" {
		t.Errorf("LetterCode = %q, want 'ن-31'", d.LetterCode)
	}

	// 3. Audit Audited flag
	if !d.IsAudited {
		t.Errorf("IsAudited = false, want true (حسابرسی شده)")
	}

	// 4. Audit URLs
	wantWebURL := "https://codal.ir/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6"
	if d.WebURL != wantWebURL {
		t.Errorf("WebURL mismatch:\n got:  %q\n want: %q", d.WebURL, wantWebURL)
	}

	if d.PdfURL == nil || !strings.Contains(*d.PdfURL, "id=1289456&type=pdf") {
		t.Errorf("PdfURL = %v, want containing 'id=1289456&type=pdf'", d.PdfURL)
	}

	if d.ExcelURL == nil || !strings.Contains(*d.ExcelURL, "id=1289456&type=excel") {
		t.Errorf("ExcelURL = %v, want containing 'id=1289456&type=excel'", d.ExcelURL)
	}

	// 5. Audit PublishDateGregorian has +03:30 (Iran Standard Time)
	if d.PublishDateGregorian == nil || !strings.HasSuffix(*d.PublishDateGregorian, "+03:30") {
		t.Errorf("PublishDateGregorian = %v, must have timezone offset '+03:30'", d.PublishDateGregorian)
	}
	if *d.PublishDateGregorian != "2024-10-19T14:35:10+03:30" {
		t.Errorf("PublishDateGregorian = %q, want '2024-10-19T14:35:10+03:30'", *d.PublishDateGregorian)
	}

	// 6. Audit Meta
	if parsed.Meta.Calendar != "solar_hijri" {
		t.Errorf("Calendar = %q, want 'solar_hijri'", parsed.Meta.Calendar)
	}
	if parsed.Meta.Timezone != "Asia/Tehran" {
		t.Errorf("Timezone = %q, want 'Asia/Tehran'", parsed.Meta.Timezone)
	}
}

// TestAudit_PriceCalculationConsistency verifies that price change amounts and percentages
// are strictly consistent with their respective price fields and yesterday_price denominator.
func TestAudit_PriceCalculationConsistency(t *testing.T) {
	client, cleanup := setupMockClient(t)
	defer cleanup()

	handler := SymbolPriceHandler(client)
	res, err := handler(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{"symbol_or_inscode": "35700344742885862"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed contract.Response[tsetmc.SymbolPriceOutput]
	rawText := res.Content[0].(mcp.TextContent).Text
	if err := json.Unmarshal([]byte(rawText), &parsed); err != nil {
		t.Fatalf("JSON parse error: %v", err)
	}

	p := parsed.Data
	if p == nil {
		t.Fatalf("price data is null")
	}

	// Fixture values: pClosing: 3300.0, pDrCotVal: 3240.0, priceYesterday: 3330.0
	expectedPriceChange := 3240.0 - 3330.0 // -90.0
	if p.PriceChange != expectedPriceChange {
		t.Errorf("PriceChange = %v, want %v", p.PriceChange, expectedPriceChange)
	}

	expectedPriceChangePct := (-90.0 / 3330.0) * 100.0
	if p.PriceChangePercent != expectedPriceChangePct {
		t.Errorf("PriceChangePercent = %v, want %v", p.PriceChangePercent, expectedPriceChangePct)
	}

	expectedClosingChange := 3300.0 - 3330.0 // -30.0
	if p.ClosingPriceChange != expectedClosingChange {
		t.Errorf("ClosingPriceChange = %v, want %v", p.ClosingPriceChange, expectedClosingChange)
	}

	expectedClosingChangePct := (-30.0 / 3330.0) * 100.0
	if p.ClosingPriceChangePercent != expectedClosingChangePct {
		t.Errorf("ClosingPriceChangePercent = %v, want %v", p.ClosingPriceChangePercent, expectedClosingChangePct)
	}
}

// TestAudit_ErrorContractConsistency verifies that error pathways across all tools
// return uniform ErrorInfo with valid machine-actionable codes and IsError=true.
func TestAudit_ErrorContractConsistency(t *testing.T) {
	tsetmcClient, cleanupTsetmc := setupMockClient(t)
	defer cleanupTsetmc()

	codalClient, cleanupCodal := setupMockCodalClient(t)
	defer cleanupCodal()

	errorCases := []struct {
		name     string
		handler  func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
		args     map[string]any
		wantCode contract.ErrorCode
	}{
		{
			name:     "get_symbol_price_missing_param",
			handler:  SymbolPriceHandler(tsetmcClient),
			args:     map[string]any{},
			wantCode: contract.ErrInvalidArgument,
		},
		{
			name:     "get_codal_disclosure_negative_tracing_no",
			handler:  GetCodalDisclosureHandler(codalClient),
			args:     map[string]any{"tracing_no": -1},
			wantCode: contract.ErrInvalidArgument,
		},
		{
			name:     "get_symbol_order_book_empty_param",
			handler:  SymbolOrderBookHandler(tsetmcClient),
			args:     map[string]any{"symbol_or_inscode": "  "},
			wantCode: contract.ErrInvalidArgument,
		},
		{
			name:     "get_codal_financial_reports_empty_symbol",
			handler:  GetCodalFinancialReportsHandler(codalClient),
			args:     map[string]any{"symbol": ""},
			wantCode: contract.ErrInvalidArgument,
		},
	}

	for _, tt := range errorCases {
		t.Run(tt.name, func(t *testing.T) {
			res, err := tt.handler(context.Background(), mcp.CallToolRequest{
				Params: mcp.CallToolParams{Arguments: tt.args},
			})
			if err != nil {
				t.Fatalf("[%s] handler should return nil Go error so MCP framing succeeds, got: %v", tt.name, err)
			}
			if !res.IsError {
				t.Errorf("[%s] CallToolResult.IsError must be true for error responses", tt.name)
			}

			var raw contract.Response[any]
			rawText := res.Content[0].(mcp.TextContent).Text
			if err := json.Unmarshal([]byte(rawText), &raw); err != nil {
				t.Fatalf("[%s] invalid JSON in error result: %v", tt.name, err)
			}

			if raw.Status != contract.StatusError {
				t.Errorf("[%s] status = %v, want 'error'", tt.name, raw.Status)
			}
			if raw.Data != nil {
				t.Errorf("[%s] data must be null in error response", tt.name)
			}
			if raw.Error == nil {
				t.Fatalf("[%s] error must not be null in error response", tt.name)
			}
			if raw.Error.Code != tt.wantCode {
				t.Errorf("[%s] error.code = %v, want %v", tt.name, raw.Error.Code, tt.wantCode)
			}
		})
	}
}

// TestContract_All15ToolsMetaCalendarEnum verifies that all 15 tools strictly return
// a meta.calendar value belonging to the allowed enum set: {"gregorian", "solar_hijri"}.
// No tool is allowed to return an empty string, null, or any undocumented calendar identifier.
func TestContract_All15ToolsMetaCalendarEnum(t *testing.T) {
	tsetmcClient, cleanupTsetmc := setupMockClient(t)
	defer cleanupTsetmc()

	codalClient, cleanupCodal := setupMockCodalClient(t)
	defer cleanupCodal()

	cfg := config.DefaultConfig()
	startTime := time.Now().Add(-1 * time.Hour)

	allowedCalendars := map[string]bool{
		"gregorian":   true,
		"solar_hijri": true,
	}

	all15Tools := []struct {
		name    string
		handler func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
		args    map[string]any
	}{
		{"health_check", HealthCheckHandler(startTime), map[string]any{}},
		{"get_server_info", ServerInfoHandler(cfg), map[string]any{}},
		{"search_symbols", SearchSymbolsHandler(tsetmcClient), map[string]any{"query": "فولاد"}},
		{"get_market_overview", MarketOverviewHandler(tsetmcClient), map[string]any{"market_id": 1}},
		{"get_symbol_info", SymbolInfoHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862"}},
		{"get_symbol_price", SymbolPriceHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862"}},
		{"get_symbol_order_book", SymbolOrderBookHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862"}},
		{"get_symbol_client_type", SymbolClientTypeHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862"}},
		{"get_symbol_history", SymbolHistoryHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862", "limit": 5}},
		{"search_codal_disclosures", SearchCodalDisclosuresHandler(codalClient), map[string]any{"page_size": 5}},
		{"get_codal_disclosure", GetCodalDisclosureHandler(codalClient), map[string]any{"tracing_no": 1605314}},
		{"get_codal_financial_reports", GetCodalFinancialReportsHandler(codalClient), map[string]any{"symbol": "فولاد"}},
		{"get_codal_announcement_summary", GetCodalAnnouncementSummaryHandler(codalClient), map[string]any{"tracing_no": 1605314}},
		{"get_codal_company_reports", GetCodalCompanyReportsHandler(codalClient), map[string]any{"symbol": "فولاد"}},
		{"analyze_symbol_technicals", AnalyzeSymbolTechnicalsHandler(tsetmcClient), map[string]any{"symbol_or_inscode": "35700344742885862", "limit": 40}},
	}

	if len(all15Tools) != 15 {
		t.Fatalf("Expected exactly 15 tools, got %d", len(all15Tools))
	}

	ctx := context.Background()

	for _, tt := range all15Tools {
		t.Run(tt.name, func(t *testing.T) {
			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      tt.name,
					Arguments: tt.args,
				},
			}

			res, err := tt.handler(ctx, req)
			if err != nil {
				t.Fatalf("[%s] handler error: %v", tt.name, err)
			}
			if len(res.Content) == 0 {
				t.Fatalf("[%s] empty content", tt.name)
			}

			textContent, ok := res.Content[0].(mcp.TextContent)
			if !ok {
				t.Fatalf("[%s] content is not TextContent", tt.name)
			}

			var envelope struct {
				Meta struct {
					Calendar string `json:"calendar"`
				} `json:"meta"`
			}
			if err := json.Unmarshal([]byte(textContent.Text), &envelope); err != nil {
				t.Fatalf("[%s] failed to unmarshal envelope: %v", tt.name, err)
			}

			cal := envelope.Meta.Calendar
			if cal == "" {
				t.Errorf("[%s] meta.calendar is empty", tt.name)
			}
			if !allowedCalendars[cal] {
				t.Errorf("[%s] meta.calendar %q is not in allowed enum {'gregorian', 'solar_hijri'}", tt.name, cal)
			}
		})
	}
}

