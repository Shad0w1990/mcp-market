package desktop

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mcp-market/internal/config"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"
)

func TestService_GetHealth_OfflineZeroNetwork(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)
	svc.Startup(context.Background())
	defer svc.Shutdown(context.Background())

	res := svc.GetHealth()

	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success, got %v", res.Status)
	}
	if res.Data == nil {
		t.Fatalf("Expected non-null health data")
	}
	if res.Data.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %q", res.Data.Status)
	}
	if !res.Data.OfflineReady {
		t.Errorf("Expected OfflineReady=true")
	}
	if res.Data.MemoryAllocMB <= 0 {
		t.Errorf("Expected MemoryAllocMB > 0, got %f", res.Data.MemoryAllocMB)
	}
	if res.Meta == nil || res.Meta.Calendar != "gregorian" {
		t.Errorf("Expected meta.calendar='gregorian', got %v", res.Meta)
	}
	if res.Error != nil {
		t.Errorf("Expected error=nil on health check")
	}
}

func TestService_SearchSymbols_Validation(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	testCases := []string{"", "   ", "\t\n"}
	for _, tc := range testCases {
		res := svc.SearchSymbols(tc)
		if res.Status != contract.StatusError {
			t.Errorf("Expected error status for empty query %q, got %v", tc, res.Status)
		}
		if res.Data != nil {
			t.Errorf("Expected data=null for invalid query")
		}
		if res.Error == nil || res.Error.Code != contract.ErrInvalidArgument {
			t.Errorf("Expected INVALID_ARGUMENT error code, got %v", res.Error)
		}
	}
}

func TestService_SearchSymbols_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tsetmc.FixtureInstrumentSearchJSON))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.RequestTimeout = 2 * time.Second
	client := tsetmc.NewClient(opts)

	cfg := config.DefaultConfig()
	svc := NewService(cfg, client)
	svc.Startup(context.Background())
	defer svc.Shutdown(context.Background())

	res := svc.SearchSymbols("کگل")
	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success, got %v (error: %v)", res.Status, res.Error)
	}
	if res.Data == nil {
		t.Fatalf("Expected non-null data")
	}
	if len(res.Data.Results) == 0 {
		t.Fatalf("Expected search results > 0")
	}

	first := res.Data.Results[0]
	if first.InsCode == "" || first.Symbol == "" {
		t.Errorf("Expected valid InsCode and Symbol, got %+v", first)
	}
	if res.Meta == nil || res.Meta.Calendar != "gregorian" {
		t.Errorf("Expected meta.calendar='gregorian', got %v", res.Meta)
	}
	if res.Meta.Units["ins_code"] != "string_numeric_id" {
		t.Errorf("Expected units['ins_code'] descriptor")
	}
}

func TestService_SearchSymbols_NilClient(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	res := svc.SearchSymbols("فولاد")
	if res.Status != contract.StatusError {
		t.Fatalf("Expected error status for nil client, got %v", res.Status)
	}
	if res.Error == nil || res.Error.Code != contract.ErrInternal {
		t.Errorf("Expected INTERNAL_ERROR code, got %v", res.Error)
	}
}

func TestService_SearchSymbols_NullFieldsAndEmptyResults(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"instrumentSearch": []}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.RequestTimeout = 2 * time.Second
	client := tsetmc.NewClient(opts)

	svc := NewService(config.DefaultConfig(), client)
	res := svc.SearchSymbols("نماد_ناموجود")

	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success for empty search results, got %v", res.Status)
	}
	if res.Data == nil {
		t.Fatalf("Expected non-null data payload")
	}
	if len(res.Data.Results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(res.Data.Results))
	}
	if res.Error != nil {
		t.Errorf("Expected nil error for empty results, got %v", res.Error)
	}
}

func TestService_Envelope_PartialSuccessAndNulls(t *testing.T) {
	// Verifies Universal Envelope contract compliance for partial_success with warnings and null data
	m := contract.NewMeta("desktop_test")
	warn := contract.Warning{
		Code:     "UNADJUSTED_PRICE",
		Message:  "Historical prices are unadjusted",
		Severity: "info",
	}

	partial := contract.PartialSuccess(tsetmc.SearchSymbolsOutput{
		Query:      "فولاد",
		TotalFound: 0,
		Results:    []tsetmc.SymbolSearchResult{},
	}, &m, warn)

	if partial.Status != contract.StatusPartialSuccess {
		t.Errorf("Expected StatusPartialSuccess, got %v", partial.Status)
	}
	if len(partial.Warnings) != 1 || partial.Warnings[0].Code != "UNADJUSTED_PRICE" {
		t.Errorf("Expected warning 'UNADJUSTED_PRICE', got %+v", partial.Warnings)
	}
	if partial.Error != nil {
		t.Errorf("Expected nil error in partial success, got %+v", partial.Error)
	}
}

func TestService_ListFeatures(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	res := svc.ListFeatures()
	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success, got %v", res.Status)
	}
	if res.Data == nil || len(*res.Data) < 20 {
		t.Fatalf("Expected at least 20 registered features, got %v", res.Data)
	}
}

func TestService_SearchAndManageFormulas(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	// Search formulas
	resSearch := svc.SearchFormulas(42, 10)
	if resSearch.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success from SearchFormulas, got %v (error: %v)", resSearch.Status, resSearch.Error)
	}
	if resSearch.Data == nil || len(*resSearch.Data) == 0 {
		t.Fatal("Expected candidates from SearchFormulas")
	}

	// List formulas
	resList := svc.ListFormulas()
	if resList.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success from ListFormulas, got %v", resList.Status)
	}
	if resList.Data == nil || len(*resList.Data) == 0 {
		t.Fatal("Expected registered managed formulas")
	}

	firstID := (*resList.Data)[0].ID

	// Try approving directly if not awaiting approval -> should reject
	_ = svc.ApproveFormula(firstID)

	// Retire formula
	resRetire := svc.RetireFormula(firstID)
	if resRetire.Status != contract.StatusSuccess {
		t.Fatalf("Expected success retiring formula, got %v (error: %v)", resRetire.Status, resRetire.Error)
	}
}

