package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcp-market/internal/contract"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/ratelimit"

	"github.com/mark3labs/mcp-go/mcp"
)

func setupMockCodalClient(t *testing.T) (*codal.Client, func()) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/search/v2/q", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(codal.SampleCodalSearchJSON))
	})

	srv := httptest.NewServer(mux)

	client := codal.NewClient(codal.ClientOptions{
		BaseURL:    srv.URL,
		WebBaseURL: "https://codal.ir",
		HTTPClient: srv.Client(),
		Limiter:    ratelimit.NewLimiter(10, 10, 5),
	})

	cleanup := func() {
		srv.Close()
	}

	return client, cleanup
}

func TestSearchCodalDisclosuresHandler(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := SearchCodalDisclosuresHandler(client)
	ctx := context.Background()

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol": "فولاد",
				"page":   float64(1),
			},
		},
	}

	res, err := handler(ctx, req)
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error result: %v", res.Content)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[codal.SearchDisclosuresResult]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if env.SchemaVersion != "1.0.0" {
		t.Errorf("schema_version = %v, want 1.0.0", env.SchemaVersion)
	}
	if env.Status != contract.StatusSuccess {
		t.Errorf("status = %v, want success", env.Status)
	}
	if env.Data == nil || len(env.Data.Results) == 0 {
		t.Errorf("expected search disclosures results")
	}
	if env.Meta.Calendar != "solar_hijri" {
		t.Errorf("meta.calendar = %v, want solar_hijri", env.Meta.Calendar)
	}
}

func TestGetCodalDisclosureHandler(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := GetCodalDisclosureHandler(client)
	ctx := context.Background()

	// 1. Success case
	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"tracing_no": float64(1605314),
			},
		},
	}

	res, err := handler(ctx, req)
	if err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error: %v", res.Content)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[codal.Disclosure]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}
	if env.Data == nil || env.Data.TracingNo != 1605314 {
		t.Errorf("expected tracing number 1605314: %+v", env.Data)
	}

	// 2. Validation error case (missing tracing_no)
	reqMissing := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{},
		},
	}
	resMissing, _ := handler(ctx, reqMissing)
	if !resMissing.IsError {
		t.Fatalf("expected error result for missing tracing_no, got success")
	}

	badText := resMissing.Content[0].(mcp.TextContent).Text
	var badEnv contract.Response[any]
	if err := json.Unmarshal([]byte(badText), &badEnv); err != nil {
		t.Fatalf("failed to unmarshal error envelope: %v", err)
	}
	if badEnv.Error == nil || badEnv.Error.Code != contract.ErrCodeInvalidArgument {
		t.Errorf("expected INVALID_ARGUMENT error code, got: %+v", badEnv.Error)
	}
}

func TestGetCodalFinancialReportsHandler(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := GetCodalFinancialReportsHandler(client)
	ctx := context.Background()

	// 1. Success
	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol": "فولاد",
			},
		},
	}

	res, err := handler(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error: %v", res.Content)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[codal.FinancialReportsResult]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}
	if env.Data == nil || len(env.Data.Reports) == 0 {
		t.Errorf("expected financial reports in data")
	}

	// 2. Missing symbol
	reqBad := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{},
		},
	}
	resBad, _ := handler(ctx, reqBad)
	if !resBad.IsError {
		t.Fatalf("expected validation error for missing symbol")
	}
}

func TestGetCodalAnnouncementSummaryHandler(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := GetCodalAnnouncementSummaryHandler(client)
	ctx := context.Background()

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"tracing_no": float64(1605314),
			},
		},
	}

	res, err := handler(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error: %v", res.Content)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[codal.AnnouncementSummary]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}
	if env.Data == nil || env.Data.TracingNo != 1605314 {
		t.Errorf("expected announcement summary tracing_no 1605314")
	}
}

func TestGetCodalCompanyReportsHandler(t *testing.T) {
	client, cleanup := setupMockCodalClient(t)
	defer cleanup()

	handler := GetCodalCompanyReportsHandler(client)
	ctx := context.Background()

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"symbol": "فولاد",
			},
		},
	}

	res, err := handler(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("expected success, got error: %v", res.Content)
	}

	textContent := res.Content[0].(mcp.TextContent)
	var env contract.Response[codal.CompanyReportsResult]
	if err := json.Unmarshal([]byte(textContent.Text), &env); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}
	if env.Data == nil || env.Data.Symbol != "فولاد" {
		t.Errorf("expected company reports for فولاد")
	}
}
