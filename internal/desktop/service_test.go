package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"mcp-market/internal/analysis/backtest"
	"mcp-market/internal/analysis/formulalab/llm"
	"mcp-market/internal/analysis/golden"
	"mcp-market/internal/analysis/ideaminer"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/analysis/research"
	"mcp-market/internal/analysis/screener"
	"mcp-market/internal/config"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/codal"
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

func TestService_GetSymbolDetails(t *testing.T) {
	// 1. Validation test on empty symbol
	svcNil := NewService(config.DefaultConfig(), nil)
	resEmpty := svcNil.GetSymbolDetails("   ")
	if resEmpty.Status != contract.StatusError || resEmpty.Error.Code != contract.ErrInvalidArgument {
		t.Errorf("Expected INVALID_ARGUMENT on empty symbol, got %v", resEmpty.Error)
	}

	// 2. Nil client test
	resNilClient := svcNil.GetSymbolDetails("فولاد")
	if resNilClient.Status != contract.StatusError || resNilClient.Error.Code != contract.ErrInternal {
		t.Errorf("Expected INTERNAL error on nil client, got %v", resNilClient.Error)
	}

	// 3. Mock TSETMC server test
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/Instrument/GetInstrumentSearch/فولاد":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"instrumentSearch":[{"insCode":"46348559193224090","lVal18AFC":"فولاد","lVal30":"فولاد مبارکه اصفهان"}]}`))
		case r.URL.Path == "/api/Instrument/GetInstrumentInfo/46348559193224090":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"instrumentInfo":{"insCode":"46348559193224090","lVal18AFC":"فولاد","lVal30":"فولاد مبارکه اصفهان","zTitad":1000000000,"baseVol":1000}}`))
		case r.URL.Path == "/api/ClosingPrice/GetClosingPriceInfo/46348559193224090":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"closingPriceInfo":{"pClosing":5180,"pDrCotVal":5200,"priceYesterday":5090,"qTotTran5J":45000000,"qTotCap":234000000000,"instrumentState":{"cEtavalTitle":"مجاز"}}}`))
		case r.URL.Path == "/api/BestLimits/46348559193224090":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"bestLimits":[{"number":1,"qTitMeDem":50000,"pMeDem":5190,"zOrdMeDem":15,"qTitMeOf":30000,"pMeOf":5200,"zOrdMeOf":8}]}`))
		case r.URL.Path == "/api/ClientType/GetClientType/46348559193224090/1/0":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"clientType":{"buy_I_Volume":25000000,"buy_CountI":1200,"sell_I_Volume":20000000,"sell_CountI":1500}}`))
		case r.URL.Path == "/api/ClosingPrice/GetClosingPriceDailyList/46348559193224090/30":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"closingPriceDailyList":[{"dEven":20261011,"pClosing":5180,"pDrCotVal":5200,"priceYesterday":5090,"priceFirst":5150,"priceMin":5100,"priceMax":5250}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	defer server.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = server.URL
	opts.RequestTimeout = 2 * time.Second
	client := tsetmc.NewClient(opts)

	svc := NewService(config.DefaultConfig(), client)
	res := svc.GetSymbolDetails("فولاد")

	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success, got %v (error: %v)", res.Status, res.Error)
	}
	if res.Data == nil {
		t.Fatal("Expected non-nil SymbolDetailsData")
	}
	if res.Data.Symbol != "فولاد" {
		t.Errorf("Expected symbol 'فولاد', got %q", res.Data.Symbol)
	}
	if res.Data.InsCode != "46348559193224090" {
		t.Errorf("Expected ins_code '46348559193224090', got %q", res.Data.InsCode)
	}
	if res.Data.Price == nil || res.Data.Price.ClosingPrice != 5180 {
		t.Errorf("Expected closing price 5180, got %v", res.Data.Price)
	}
	if res.Data.OrderBook == nil || len(res.Data.OrderBook.Bids) == 0 {
		t.Errorf("Expected order book bids, got %v", res.Data.OrderBook)
	}
	if res.Data.ClientType == nil {
		t.Errorf("Expected client type data")
	}
	if len(res.Data.History) == 0 {
		t.Errorf("Expected daily history records")
	}

	// Verify UNADJUSTED_PRICE warning is present
	foundWarning := false
	for _, w := range res.Warnings {
		if w.Code == "UNADJUSTED_PRICE" {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Errorf("Expected UNADJUSTED_PRICE warning in response")
	}
}

func TestService_GetTechnicalAnalysis(t *testing.T) {
	// 1. Validation test on empty symbol
	svcNil := NewService(config.DefaultConfig(), nil)
	resEmpty := svcNil.GetTechnicalAnalysis("   ", nil)
	if resEmpty.Status != contract.StatusError || resEmpty.Error.Code != contract.ErrInvalidArgument {
		t.Errorf("Expected INVALID_ARGUMENT on empty symbol, got %v", resEmpty.Error)
	}

	// 2. Nil client test
	resNilClient := svcNil.GetTechnicalAnalysis("فولاد", nil)
	if resNilClient.Status != contract.StatusError || resNilClient.Error.Code != contract.ErrInternal {
		t.Errorf("Expected INTERNAL error on nil client, got %v", resNilClient.Error)
	}

	// 3. Mock TSETMC server test with candle history
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/Instrument/GetInstrumentSearch/فولاد":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"instrumentSearch":[{"insCode":"46348559193224090","lVal18AFC":"فولاد","lVal30":"فولاد مبارکه اصفهان"}]}`))
		case r.URL.Path == "/api/ClosingPrice/GetClosingPriceDailyList/46348559193224090/100":
			w.WriteHeader(http.StatusOK)
			// Generate 40 daily records
			var items []string
			for i := 40; i >= 1; i-- {
				items = append(items, fmt.Sprintf(
					`{"dEven":202610%02d,"pClosing":%d,"pDrCotVal":%d,"priceYesterday":%d,"priceFirst":%d,"priceMin":%d,"priceMax":%d,"qTotTran5J":1000000,"qTotCap":5000000000}`,
					i, 5000+i*10, 5005+i*10, 4995+i*10, 4998+i*10, 4990+i*10, 5020+i*10,
				))
			}
			_, _ = w.Write([]byte(fmt.Sprintf(`{"closingPriceDailyList":[%s]}`, strings.Join(items, ","))))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	defer server.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = server.URL
	opts.RequestTimeout = 2 * time.Second
	client := tsetmc.NewClient(opts)

	svc := NewService(config.DefaultConfig(), client)
	res := svc.GetTechnicalAnalysis("فولاد", nil)

	if res.Status != contract.StatusSuccess {
		t.Fatalf("Expected status success, got %v (error: %v)", res.Status, res.Error)
	}
	if res.Data == nil {
		t.Fatal("Expected non-nil AnalysisResult")
	}
	if res.Data.Symbol != "فولاد" {
		t.Errorf("Expected symbol 'فولاد', got %q", res.Data.Symbol)
	}
	if res.Data.CandleCount != 40 {
		t.Errorf("Expected 40 candles, got %d", res.Data.CandleCount)
	}
	if res.Data.Latest.RSI == nil {
		t.Errorf("Expected RSI value after 40 candles")
	}
	if res.Data.Latest.MACD == nil || res.Data.Latest.MACD.MACD == nil {
		t.Errorf("Expected MACD value after 40 candles")
	}
	if res.Data.Latest.BollingerBands == nil || res.Data.Latest.BollingerBands.Middle == nil {
		t.Errorf("Expected Bollinger Bands after 40 candles")
	}
	if len(res.Data.RecentSeries) == 0 {
		t.Errorf("Expected RecentSeries bars")
	}

	// Verify UNADJUSTED_PRICE warning
	foundWarning := false
	for _, w := range res.Warnings {
		if w.Code == "UNADJUSTED_PRICE" {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Errorf("Expected UNADJUSTED_PRICE warning")
	}
}

func TestService_CodalIPC(t *testing.T) {
	// 1. Validation tests
	svcNil := NewService(config.DefaultConfig(), nil)
	svcNil.SetCodalClient(nil)

	resEmptySym := svcNil.GetCodalCompanyReports("   ", 1)
	if resEmptySym.Status != contract.StatusError || resEmptySym.Error.Code != contract.ErrInvalidArgument {
		t.Errorf("Expected INVALID_ARGUMENT on empty symbol, got %v", resEmptySym.Error)
	}

	resZeroTracing := svcNil.GetCodalAnnouncement(0)
	if resZeroTracing.Status != contract.StatusError || resZeroTracing.Error.Code != contract.ErrInvalidArgument {
		t.Errorf("Expected INVALID_ARGUMENT on zero tracing_no, got %v", resZeroTracing.Error)
	}

	// 2. Mock Codal server tests
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.URL.Path == "/api/search/v2/q" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(codal.SampleCodalSearchJSON))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	codalCli := codal.NewClient(codal.ClientOptions{
		BaseURL:    server.URL,
		WebBaseURL: "https://codal.ir",
		HTTPClient: server.Client(),
	})

	svc := NewService(config.DefaultConfig(), nil)
	svc.SetCodalClient(codalCli)

	// Test SearchCodal
	resSearch := svc.SearchCodal(codal.SearchDisclosuresParams{
		Symbol: "فولاد",
		Page:   1,
	})
	if resSearch.Status != contract.StatusSuccess {
		t.Fatalf("SearchCodal failed: %v", resSearch.Error)
	}
	if resSearch.Data == nil || resSearch.Data.TotalResults != 2 {
		t.Fatalf("Expected 2 disclosures, got %v", resSearch.Data)
	}

	// Test GetCodalAnnouncement
	resAnn := svc.GetCodalAnnouncement(1605314)
	if resAnn.Status != contract.StatusSuccess {
		t.Fatalf("GetCodalAnnouncement failed: %v", resAnn.Error)
	}
	if resAnn.Data == nil || resAnn.Data.TracingNo != 1605314 {
		t.Errorf("Expected announcement tracing_no 1605314, got %v", resAnn.Data)
	}
	if len(resAnn.Data.AvailableAttachments) == 0 {
		t.Errorf("Expected available attachments (PDF/Excel)")
	}

	// Test GetCodalCompanyReports
	resRep := svc.GetCodalCompanyReports("فولاد", 1)
	if resRep.Status != contract.StatusSuccess {
		t.Fatalf("GetCodalCompanyReports failed: %v", resRep.Error)
	}
	if resRep.Data == nil || len(resRep.Data.Disclosures) != 2 {
		t.Errorf("Expected 2 company reports, got %v", resRep.Data)
	}
}

func TestService_ScreenerIPC(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "desktop_screener_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	pStore, err := screener.NewPresetStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init PresetStore: %v", err)
	}

	svc := NewService(config.DefaultConfig(), nil)
	svc.SetPresetStore(pStore)

	// 1. GetScreenerPresets
	resPresets := svc.GetScreenerPresets()
	if resPresets.Status != contract.StatusSuccess {
		t.Fatalf("GetScreenerPresets failed: %v", resPresets.Error)
	}
	if resPresets.Data == nil || len(*resPresets.Data) < 4 {
		t.Errorf("Expected at least 4 built-in presets, got %v", resPresets.Data)
	}

	// 2. SaveScreenerPreset
	customPreset := screener.Preset{
		Name:        "پریست آزمایشی",
		Description: "توضیحات تست",
		Config: screener.ScreenerConfig{
			Name: "فیلتر P/E",
			Filters: []screener.FilterCriterion{
				{Field: "pe_ratio", Operator: screener.OpLT, Value: 10.0},
			},
		},
	}
	resSave := svc.SaveScreenerPreset(customPreset)
	if resSave.Status != contract.StatusSuccess {
		t.Fatalf("SaveScreenerPreset failed: %v", resSave.Error)
	}
	if resSave.Data.ID == "" {
		t.Errorf("Expected generated ID for saved preset")
	}

	// 3. RunScreener (using default market universe)
	req := screener.ScreenRequest{
		Config: screener.ScreenerConfig{
			Name:             "فیلتر P/E و قدرت خریدار",
			ExcludeSuspended: true,
			Filters: []screener.FilterCriterion{
				{Field: "pe_ratio", Operator: screener.OpGT, Value: 0.0},
				{Field: "buyer_power_ratio", Operator: screener.OpGTE, Value: 1.2},
			},
			Ranking: []screener.RankingFactor{
				{Field: "buyer_power_ratio", Weight: 2.0, HigherIsBetter: true},
				{Field: "pe_ratio", Weight: 1.0, HigherIsBetter: false},
			},
		},
	}

	resScreen := svc.RunScreener(req)
	if resScreen.Status != contract.StatusSuccess {
		t.Fatalf("RunScreener failed: %v", resScreen.Error)
	}
	if resScreen.Data.PassedCount == 0 {
		t.Errorf("Expected at least 1 passed symbol, got 0")
	}
	if len(resScreen.Data.Results) == 0 {
		t.Errorf("Expected ranked results")
	}
	top := resScreen.Data.Results[0]
	if top.Rank != 1 || top.CompositeScore <= 0 {
		t.Errorf("Invalid top ranked symbol: %+v", top)
	}

	// 4. DeleteScreenerPreset
	resDelete := svc.DeleteScreenerPreset(resSave.Data.ID)
	if resDelete.Status != contract.StatusSuccess {
		t.Fatalf("DeleteScreenerPreset failed: %v", resDelete.Error)
	}
}

func TestService_LMStudioIPC(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "desktop_llm_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store, err := llm.NewSettingsStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init SettingsStore: %v", err)
	}

	// 1. Mock LM Studio HTTP Server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data": [{"id": "qwen3.8-9b-distill"}, {"id": "deepseek-r1-distill"}]}`))
			return
		}
		if r.URL.Path == "/v1/chat/completions" {
			_, _ = w.Write([]byte(`{
				"choices": [
					{
						"message": {
							"content": "نماد فولاد را بخرید چون تارگت قیمتی ۶۰۰۰ دارد.",
							"reasoning_content": "تحلیل درون‌مدلی عمیق"
						}
					}
				]
			}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer mockServer.Close()

	// Update base URL to mock server
	cfg := store.Get()
	cfg.BaseURL = mockServer.URL + "/v1"
	_, _ = store.Save(cfg)

	svc := NewService(config.DefaultConfig(), nil)
	svc.SetLMStudioSettingsStore(store)

	client := llm.NewClient(llm.Config{
		BaseURL: cfg.BaseURL,
		Model:   cfg.ChatModel,
		Timeout: 5 * time.Second,
	}, mockServer.Client())
	svc.SetLMStudioAssistant(llm.NewAssistant(client, nil))

	// 2. GetLMStudioConfig
	resCfg := svc.GetLMStudioConfig()
	if resCfg.Status != contract.StatusSuccess {
		t.Fatalf("GetLMStudioConfig failed: %v", resCfg.Error)
	}
	if resCfg.Data.ChatModel == "" || resCfg.Data.ResearchModel == "" {
		t.Errorf("Expected chat and research models, got %+v", resCfg.Data)
	}

	// 3. CheckLMStudioHealth
	resHealth := svc.CheckLMStudioHealth()
	if resHealth.Status != contract.StatusSuccess {
		t.Fatalf("CheckLMStudioHealth failed: %v", resHealth.Error)
	}
	if !resHealth.Data.Reachable {
		t.Errorf("Expected reachable=true for mock server")
	}
	if len(resHealth.Data.LoadedModels) != 2 {
		t.Errorf("Expected 2 loaded models, got %v", resHealth.Data.LoadedModels)
	}

	// 4. AskLMStudio
	resAsk := svc.AskLMStudio(llm.AskRequest{
		Prompt:   "تحلیل نماد فولاد",
		UseModel: "chat",
	})
	if resAsk.Status != contract.StatusSuccess {
		t.Fatalf("AskLMStudio failed: %v", resAsk.Error)
	}
	if strings.Contains(resAsk.Data.Content, "بخرید") {
		t.Errorf("expected 'بخرید' to be redacted from content")
	}
	if strings.Contains(resAsk.Data.Content, "تارگت قیمتی") {
		t.Errorf("expected 'تارگت قیمتی' to be redacted from content")
	}
	if resAsk.Data.ReasoningContent != "تحلیل درون‌مدلی عمیق" {
		t.Errorf("expected reasoning content, got %q", resAsk.Data.ReasoningContent)
	}
	if len(resAsk.Warnings) == 0 {
		t.Errorf("expected statutory warning for sanitized advisory")
	}
}

func TestService_BacktestIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	// 1. GetBacktestStrategies
	resStrats := svc.GetBacktestStrategies()
	if resStrats.Status != contract.StatusSuccess {
		t.Fatalf("GetBacktestStrategies failed: %v", resStrats.Error)
	}
	if resStrats.Data == nil || len(*resStrats.Data) < 3 {
		t.Errorf("Expected at least 3 strategies, got %+v", resStrats.Data)
	}

	// 2. RunBacktest (sample fallback universe)
	req := backtest.BacktestRequest{
		StrategyID:        "sma_crossover",
		InitialCapital:    500_000_000,
		MaxPositions:      3,
		AllocationPct:     0.33,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          backtest.DefaultFeeModel(),
		Parameters: map[string]float64{
			"fast_period": 5,
			"slow_period": 15,
		},
	}

	resRun := svc.RunBacktest(req)
	if resRun.Status != contract.StatusSuccess {
		t.Fatalf("RunBacktest failed: %v", resRun.Error)
	}
	if resRun.Data.StrategyID != "sma_crossover" {
		t.Errorf("expected strategy sma_crossover, got %s", resRun.Data.StrategyID)
	}
	if len(resRun.Data.EquityCurve) == 0 {
		t.Errorf("expected non-empty equity curve")
	}
	if resRun.Data.StatutoryDisclaimer == "" {
		t.Errorf("expected non-empty statutory disclaimer")
	}

	// Check SAMPLE_DATA_USED warning since client is nil
	hasSampleWarning := false
	for _, w := range resRun.Warnings {
		if w.Code == "SAMPLE_DATA_USED" {
			hasSampleWarning = true
			break
		}
	}
	if !hasSampleWarning {
		t.Errorf("expected SAMPLE_DATA_USED warning on fallback")
	}
}

func TestService_PredictThenVerifyIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	req := VerifyRequest{
		FormulaID: "test_formula",
		Horizons:  []int{1, 3, 5},
		Mode:      "REPLAY",
		Seed:      42,
	}

	res := svc.RunPredictThenVerify(req)
	if res.Status != contract.StatusSuccess {
		t.Fatalf("RunPredictThenVerify failed: %v", res.Error)
	}

	if res.Data.SnapshotHash == "" {
		t.Errorf("expected non-empty snapshot hash")
	}
	if len(res.Data.Horizons) == 0 {
		t.Errorf("expected verified horizons, got 0")
	}
	if res.Data.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer in response")
	}
}

func TestService_ResearchLabIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	req := WalkForwardRequest{
		Hypothesis: research.ResearchHypothesis{
			ID:               "hyp-test-1",
			Title:            "تست روند میانگین متحرک و حجم مشکوک",
			Rationale:        "ورود پول هوشمند همراه با شکست میانگین‌های متحرک منجر به تداوم روند می‌شود",
			TargetSector:     "فلزات اساسی",
			FormulaASTJSON:   `{"type":"call","name":"cross_over","args":[{"type":"var","name":"close"},{"type":"var","name":"sma"}]}`,
			RequiredFeatures: []string{"close", "volume"},
			ProposedBy:       "HUMAN",
			CreatedAt:        time.Now(),
		},
		StrategyID: "sma_crossover",
		Config: research.WalkForwardConfig{
			TrainWindowDays: 60,
			TestWindowDays:  20,
			StepDays:        20,
			InitialCapital:  1_000_000_000,
			FeeModel:        backtest.DefaultFeeModel(),
		},
		Symbols: []string{"فولاد", "فملی"},
	}

	// 1. RunWalkForwardAnalysis
	res := svc.RunWalkForwardAnalysis(req)
	if res.Status != contract.StatusSuccess {
		t.Fatalf("RunWalkForwardAnalysis failed: %v", res.Error)
	}

	if len(res.Data.Result.Windows) == 0 {
		t.Errorf("Expected at least 1 Walk-Forward window, got 0")
	}
	if len(res.Data.Baselines) == 0 {
		t.Errorf("Expected baseline comparisons, got 0")
	}
	if res.Data.Result.StatutoryDisclaimer == "" {
		t.Errorf("Expected statutory disclaimer")
	}

	if !res.Data.IsSimulated || res.Data.DataSource != "synthetic_random_walk" {
		t.Errorf("Expected simulated random walk flags, got is_simulated=%v data_source=%s", res.Data.IsSimulated, res.Data.DataSource)
	}
	if !hasWarningCode(res.Warnings, "SYNTHETIC_DEMO_DATA") {
		t.Errorf("Expected SYNTHETIC_DEMO_DATA warning in RunWalkForwardAnalysis")
	}

	// 2. ApproveResearchHypothesis
	resApprove := svc.ApproveResearchHypothesis("hyp-test-1")
	if resApprove.Status != contract.StatusSuccess {
		t.Fatalf("ApproveResearchHypothesis failed: %v", resApprove.Error)
	}
	if resApprove.Data == nil || !strings.Contains(*resApprove.Data, "hyp-test-1") {
		t.Errorf("Expected approval message to contain hypothesis ID, got: %v", resApprove.Data)
	}

	// 3. Approve empty ID should fail
	resEmpty := svc.ApproveResearchHypothesis("")
	if resEmpty.Status == contract.StatusSuccess {
		t.Errorf("Expected empty hypothesis approval to fail")
	}
}

func TestService_MacroIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	// 1. GetMacroSnapshot
	resSnap := svc.GetMacroSnapshot()
	if resSnap.Status != contract.StatusSuccess {
		t.Fatalf("GetMacroSnapshot failed: %v", resSnap.Error)
	}
	if len(resSnap.Data.Indicators) == 0 {
		t.Errorf("expected macro indicators, got 0")
	}
	if len(resSnap.Data.CandidateFeatureKeys) == 0 {
		t.Errorf("expected candidate feature keys, got 0")
	}
	if resSnap.Data.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer in snapshot")
	}

	// 2. GetMacroHistory success
	resHist := svc.GetMacroHistory("USD_FREE", 15)
	if resHist.Status != contract.StatusSuccess {
		t.Fatalf("GetMacroHistory failed: %v", resHist.Error)
	}
	if resHist.Data.IndicatorID != "USD_FREE" {
		t.Errorf("expected USD_FREE, got %s", resHist.Data.IndicatorID)
	}
	if len(resHist.Data.Points) != 15 {
		t.Errorf("expected 15 points, got %d", len(resHist.Data.Points))
	}

	// 3. GetMacroHistory validation
	resEmpty := svc.GetMacroHistory("", 10)
	if resEmpty.Status == contract.StatusSuccess {
		t.Errorf("expected empty indicator ID to fail")
	}

	resNotFound := svc.GetMacroHistory("NON_EXISTING", 10)
	if resNotFound.Status == contract.StatusSuccess {
		t.Errorf("expected non-existing indicator ID to fail")
	}
}

func TestService_IdeaMinerIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	// 1. GetIdeaSources
	resSources := svc.GetIdeaSources()
	if resSources.Status != contract.StatusSuccess {
		t.Fatalf("GetIdeaSources failed: %v", resSources.Error)
	}
	if resSources.Data == nil || len(*resSources.Data) == 0 {
		t.Errorf("expected at least 1 idea source")
	}

	// 2. MineIdeas with anti-injection shield
	resMine := svc.MineIdeas(ideaminer.MineIdeasRequest{
		SourceIDs: []string{"donya_bourse", "bourse_press"},
		MaxItems:  5,
	})
	if resMine.Status != contract.StatusSuccess {
		t.Fatalf("MineIdeas failed: %v", resMine.Error)
	}
	if len(resMine.Data.Ideas) == 0 {
		t.Errorf("expected mined ideas, got 0")
	}
	if resMine.Data.ProcessedArticles == 0 {
		t.Errorf("expected processed articles > 0")
	}
	// At least 1 malicious article was included and neutralized
	if resMine.Data.NeutralizedAttacks == 0 {
		t.Errorf("expected at least 1 neutralized injection attack")
	}
	if resMine.Data.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer in idea miner response")
	}

	// 3. EvaluatePersianEmbeddings
	resEmbed := svc.EvaluatePersianEmbeddings()
	if resEmbed.Status != contract.StatusSuccess {
		t.Fatalf("EvaluatePersianEmbeddings failed: %v", resEmbed.Error)
	}
	if !resEmbed.Data.IsQualified {
		t.Errorf("expected Persian embeddings to be qualified")
	}
	if resEmbed.Data.CosinePrecision < 0.80 {
		t.Errorf("expected cosine precision >= 0.80, got %f", resEmbed.Data.CosinePrecision)
	}
}

func TestService_EventStudyIPC(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	// 1. GetEventStudyReport
	resReport := svc.GetEventStudyReport()
	if resReport.Status != contract.StatusSuccess {
		t.Fatalf("GetEventStudyReport failed: %v", resReport.Error)
	}
	if len(resReport.Data.Studies) == 0 {
		t.Errorf("expected studies in report, got 0")
	}
	if len(resReport.Data.ActiveRiskFlags) == 0 {
		t.Errorf("expected active risk flags, got 0")
	}
	if resReport.Data.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer in event study report")
	}

	// 2. GetRiskFlags
	resFlags := svc.GetRiskFlags()
	if resFlags.Status != contract.StatusSuccess {
		t.Fatalf("GetRiskFlags failed: %v", resFlags.Error)
	}
	if resFlags.Data == nil || len(*resFlags.Data) == 0 {
		t.Errorf("expected at least 1 risk flag")
	}
	for _, f := range *resFlags.Data {
		if !f.IsStressTestOnly {
			t.Errorf("flag %s must have IsStressTestOnly=true", f.ID)
		}
	}
}

func TestService_RunGoldenScreener(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	res := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if res.Status != contract.StatusSuccess {
		t.Fatalf("RunGoldenScreener failed: %v", res.Error)
	}

	data := res.Data
	if data == nil {
		t.Fatalf("expected non-nil GoldenScreenResult data")
	}

	if data.TotalUniverseCount < 15 {
		t.Errorf("expected at least 15 symbols in golden universe, got %d", data.TotalUniverseCount)
	}

	// Verify locked queue rejection (e.g. خودرو)
	if data.ExcludedLockedQueue < 1 {
		t.Errorf("expected at least 1 excluded locked queue, got %d", data.ExcludedLockedQueue)
	}

	// Verify market picks
	bourse := data.MarketCategories[golden.MarketBourse]
	if len(bourse.Top5) != 5 {
		t.Errorf("expected 5 Bourse picks, got %d", len(bourse.Top5))
	}
	for _, b := range bourse.Top5 {
		if b.Symbol == "خودرو" {
			t.Errorf("locked queue symbol 'خودرو' must NOT be in top 5!")
		}
	}

	farabourse := data.MarketCategories[golden.MarketFaraBourse]
	if len(farabourse.Top5) != 5 {
		t.Errorf("expected 5 FaraBourse picks, got %d", len(farabourse.Top5))
	}

	paye := data.MarketCategories[golden.MarketPaye]
	if len(paye.Top5) != 5 {
		t.Errorf("expected 5 Paye picks, got %d", len(paye.Top5))
	}

	// Verify Sector Categories (Top 5 per Industry)
	sectorsToCheck := []string{
		"فلزات اساسی",
		"محصولات شیمیایی",
		"بانک‌ها و موسسات اعتباری",
		"سرمایه‌گذاری‌ها",
		"فرآورده‌های نفتی",
	}

	for _, sec := range sectorsToCheck {
		picks, ok := data.SectorCategories[sec]
		if !ok {
			t.Fatalf("expected sector %q in SectorCategories", sec)
		}
		if len(picks.Top5) != 5 {
			t.Errorf("expected 5 picks for sector %q, got %d", sec, len(picks.Top5))
		}

		t.Logf("\n=== ۵ سهم برتر صنعت: %s (ارزیابی‌شده: %d، واجد شرایط: %d) ===", sec, picks.TotalEvaluated, picks.EligibleCount)
		for _, s := range picks.Top5 {
			t.Logf("  [%d] %-6s (امتیاز: %.3f | P/E: %.1f | سرانه خرید: %.2f | آخرین قیمت: %.0f ریال | شانس معامله: %.0f%%)",
				s.Rank, s.Symbol, s.CompositeScore, s.Factors.FundamentalScore*10, s.Factors.SmartMoneyScore*2.0, s.LastPrice, s.ExecutionProb*100)
		}
	}

	// Verify locked queues in industries are excluded
	metals := data.SectorCategories["فلزات اساسی"]
	for _, m := range metals.Top5 {
		if m.Symbol == "فخوز" {
			t.Errorf("locked queue symbol 'فخوز' must NOT be in فلزات اساسی Top 5!")
		}
	}

	chems := data.SectorCategories["محصولات شیمیایی"]
	for _, c := range chems.Top5 {
		if c.Symbol == "شگویا" {
			t.Errorf("locked queue symbol 'شگویا' must NOT be in محصولات شیمیایی Top 5!")
		}
	}

	// Verify Final Golden 5
	if len(data.FinalGolden5) != 5 {
		t.Fatalf("expected exactly 5 final golden picks, got %d", len(data.FinalGolden5))
	}

	t.Logf("\n=== 🌟 ۵ سهم طلایی نهایی کل بازار (Final Golden 5) ===")
	for _, pick := range data.FinalGolden5 {
		if pick.BuyabilityStatus != golden.StatusBuyableReady {
			t.Errorf("final pick %s must have StatusBuyableReady, got %s", pick.Symbol, pick.BuyabilityStatus)
		}
		if pick.CompositeScore <= 0 {
			t.Errorf("final pick %s must have positive composite score", pick.Symbol)
		}
		t.Logf("  [رتبه %d] %-6s (%s | %s) | امتیاز کل: %.3f | قابلیت خرید: %s | ارزش: %.0f ریال",
			pick.Rank, pick.Symbol, pick.CompanyName, pick.Market, pick.CompositeScore, pick.BuyabilityStatus, pick.Value)
	}
}

func TestService_PrintTop10BuyableStocks(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	res := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if res.Status != contract.StatusSuccess {
		t.Fatalf("RunGoldenScreener failed: %v", res.Error)
	}

	// Gather all eligible candidates from all sectors, sorted by CompositeScore
	var allCandidates []golden.ScoredGoldenSymbol
	seen := map[string]bool{}

	for _, sec := range res.Data.SectorCategories {
		for _, s := range sec.Top5 {
			if !seen[s.Symbol] && s.BuyabilityStatus == golden.StatusBuyableReady {
				seen[s.Symbol] = true
				allCandidates = append(allCandidates, s)
			}
		}
	}

	// Sort descending by CompositeScore
	for i := 0; i < len(allCandidates); i++ {
		for j := i + 1; j < len(allCandidates); j++ {
			if allCandidates[j].CompositeScore > allCandidates[i].CompositeScore {
				allCandidates[i], allCandidates[j] = allCandidates[j], allCandidates[i]
			}
		}
	}

	limit := 10
	if len(allCandidates) < limit {
		limit = len(allCandidates)
	}

	t.Logf("\n=========================================================================================")
	t.Logf("🏆 ۱۰ سهم برتر بازار با بالاترین شانس معامله و امتیاز فرمول طلایی")
	t.Logf("=========================================================================================")
	for idx := 0; idx < limit; idx++ {
		s := allCandidates[idx]
		t.Logf("#%02d | نماد: %-6s | شرکت: %-22s | بازار: %-9s | صنعت: %-18s | قیمت: %6.0f ریال | امتیاز: %.3f | P/E: %4.1f | پیوتروسکی: %d/9 | حاشیه امنیت: %+5.1f%% | پیش‌بینی: %s (%.0f%%) | قدرت خریدار: %.2f",
			idx+1,
			s.Symbol,
			s.CompanyName,
			s.Market,
			s.SectorName,
			s.LastPrice,
			s.CompositeScore,
			s.Factors.FundamentalScore*10,
			s.PiotroskiScore,
			s.MarginOfSafety,
			s.Forecast.Forecast3D,
			s.Forecast.ConfidenceScore,
			s.Factors.SmartMoneyScore*2.0,
		)
	}
}

func TestService_RunGoldenBacktest(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	req := golden.DefaultGoldenBacktestRequest()
	req.LookbackDays = 5

	res := svc.RunGoldenBacktest(req)
	if res.Status != contract.StatusSuccess {
		t.Fatalf("RunGoldenBacktest failed: %v", res.Error)
	}

	summary := res.Data
	if summary == nil {
		t.Fatalf("expected non-nil GoldenBacktestSummary data")
	}

	if summary.LookbackSessions != 5 {
		t.Errorf("expected 5 sessions, got %d", summary.LookbackSessions)
	}
	if summary.FillableSuccessRate < 90.0 {
		t.Errorf("expected high fillable rate, got %.1f%%", summary.FillableSuccessRate)
	}
	if summary.LockedQueuesAvoided == 0 {
		t.Errorf("expected avoided locked queues")
	}

	if !summary.IsSimulated || summary.DataSource != "synthetic_deterministic_series" {
		t.Errorf("expected IsSimulated=true and synthetic_deterministic_series, got %v / %s", summary.IsSimulated, summary.DataSource)
	}
	if !hasWarningCode(res.Warnings, "SYNTHETIC_DEMO_DATA") {
		t.Errorf("expected SYNTHETIC_DEMO_DATA warning in RunGoldenBacktest")
	}

	t.Logf("\n=== 📈 سرویس دسکتاپ: نتیجه بک‌تست تاریخی ۵ روز گذشته ===")
	t.Logf("درصد شانس معامله سهم‌های طلایی: %.1f%%", summary.FillableSuccessRate)
	t.Logf("نرخ موفقیت ۳ روزه: %.1f%%", summary.WinRate3D)
	t.Logf("میانگین بازدهی ۳ روزه هر سهم: +%.2f%%", summary.AverageNetReturn3D)
	t.Logf("بازده تجمعی استراتژی: +%.2f%% (شاخص: %+.2f%% | آلفا: +%.2f%%)",
		summary.CumulativeReturnNet, summary.BenchmarkReturnNet, summary.AlphaVsBenchmark)
}

func TestService_MarketIntelAndTrendForecasting(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	// 1. Test Market Trend and Capital Flight
	trendRes := svc.GetMarketTrendAndCapitalFlight()
	if trendRes.Status != contract.StatusSuccess {
		t.Fatalf("GetMarketTrendAndCapitalFlight failed: %v", trendRes.Error)
	}
	trend := trendRes.Data
	if trend.TotalMarketTradeValue <= 0 {
		t.Errorf("expected positive total market trade value")
	}
	t.Logf("\n=== 🌍 رصد کلان بازار و فرار سرمایه به درآمد ثابت‌ها ===")
	t.Logf("وضعیت و رژیم روند بازار: %s", trend.Regime)
	t.Logf("شدت فرار سرمایه به درآمد ثابت‌ها: %s (نسبت: %.3f)", trend.CapitalFlightSeverity, trend.CapitalFlightRatio)
	t.Logf("خلاصه تحلیل روند کلان: %s", trend.AnalysisSummary)

	// 2. Test Stock Psychology Analysis
	psychRes := svc.AnalyzeStockPsychology("فولاد")
	if psychRes.Status != contract.StatusSuccess {
		t.Fatalf("AnalyzeStockPsychology failed: %v", psychRes.Error)
	}
	psych := psychRes.Data
	if psych.FearGreedIndex <= 0 {
		t.Errorf("expected positive fear & greed index")
	}
	t.Logf("\n=== 🧠 آنالیز روانشناسی سهم (فولاد) ===")
	t.Logf("شاخص ترس و طمع سهم (Fear & Greed): %.1f/100 (%s)", psych.FearGreedIndex, psych.Sentiment)
	t.Logf("اختلاف آخرین قیمت نسبت به پایانی: %+.2f%% (شتاب پایانی: %s)", psych.LastVsCloseSpreadPct, psych.LateSessionAggression)
	t.Logf("نمره تابلوی روانشناسی: %.2f", psych.PsychologyScore)

	// 3. Test Forward Trend Forecasting
	forecastRes := svc.ForecastSymbolTrend("فولاد")
	if forecastRes.Status != contract.StatusSuccess {
		t.Fatalf("ForecastSymbolTrend failed: %v", forecastRes.Error)
	}
	forecast := forecastRes.Data
	if forecast.ConfidenceScore <= 0 {
		t.Errorf("expected positive confidence score")
	}
	t.Logf("\n=== 🔮 پیش‌بینی دترمینستیک روند سهم (فولاد) ===")
	t.Logf("جهت انتظاری ۱ روزه (T+1): %s", forecast.Forecast1D)
	t.Logf("جهت انتظاری ۳ روزه (T+3): %s", forecast.Forecast3D)
	t.Logf("ضریب اطمینان پیش‌بینی: %.1f%%", forecast.ConfidenceScore)
	t.Logf("میانگین بازده انتظاری ۳ روزه: %+.2f%%", forecast.ExpectedReturnPct3D)
	t.Logf("کاتالیزورهای محرک: %v", forecast.CatalystDrivers)

	// 4. Test Dynamic On-Demand Formula Optimization
	optReq := golden.OptimizationRequest{
		LookbackWindows:   25,
		TargetObjective:   "max_sharpe",
		AutoApplyToEngine: true,
	}
	optRes := svc.RunGoldenOptimizationOnDemand(optReq)
	if optRes.Status != contract.StatusSuccess {
		t.Fatalf("RunGoldenOptimizationOnDemand failed: %v", optRes.Error)
	}
	opt := optRes.Data
	if opt.WindowsTested != 25 {
		t.Errorf("expected 25 windows tested, got %d", opt.WindowsTested)
	}
	t.Logf("\n=== ⚙️ بهینه‌سازی On-Demand فرمول‌ها ===")
	t.Logf("وین ریت مدل بهینه: %.1f%%", opt.OptimalMetrics.WinRate)
	t.Logf("نسبت شارپ: %.2f", opt.OptimalMetrics.SharpeRatio)
	t.Logf("اعمال بر موتور زنده: %v", opt.AppliedToEngine)
}

func TestService_GetSymbolFundamentals_Fix(t *testing.T) {
	svc := NewService(&config.Config{}, nil)

	// 1. Test "فولاد" (The exact symbol reported by user as "not found")
	res := svc.GetSymbolFundamentals("فولاد")
	if res.Status != contract.StatusSuccess {
		t.Fatalf("expected success for 'فولاد', got error: %v (code: %s)", res.Error.Message, res.Error.Code)
	}
	if res.Data.Report == nil {
		t.Fatalf("expected non-nil report for 'فولاد'")
	}
	if res.Data.Report.Metadata.Symbol != "فولاد" {
		t.Errorf("expected symbol 'فولاد', got: %s", res.Data.Report.Metadata.Symbol)
	}
	if res.Data.AssetBreakdown.TotalAssetsRials == nil || *res.Data.AssetBreakdown.TotalAssetsRials <= 0 {
		t.Errorf("expected positive total assets for 'فولاد'")
	}
	if res.Data.Ratios.CurrentRatio == nil || *res.Data.Ratios.CurrentRatio <= 0 {
		t.Errorf("expected valid current ratio for 'فولاد'")
	}
	if !res.Data.IsDemoFixture {
		t.Errorf("expected IsDemoFixture=true for seeded 'فولاد' fixture")
	}
	if !hasWarningCode(res.Warnings, "DEMO_FIXTURE_DATA") {
		t.Errorf("expected DEMO_FIXTURE_DATA warning for seeded 'فولاد' fixture")
	}
	t.Logf("✅ نماد 'فولاد': صورت‌های مالی با موفقیت واکشی شدند | جمع دارایی‌ها: %.0f ریال | نسبت جاری: %.2f | حاشیه ناخالص: %.1f%%",
		*res.Data.AssetBreakdown.TotalAssetsRials,
		*res.Data.Ratios.CurrentRatio,
		*res.Data.Ratios.GrossMargin,
	)

	// 2. Test with Persian/Arabic Yeh/Kaf and whitespace
	resNorm := svc.GetSymbolFundamentals("  فولاد  ")
	if resNorm.Status != contract.StatusSuccess {
		t.Fatalf("expected success with whitespace: %v", resNorm.Error.Message)
	}

	// 3. Ensure unseeded/unknown symbols do NOT return fabricated reports
	for _, sym := range []string{"فملی", "وبملت", "نماد_ناموجود"} {
		r := svc.GetSymbolFundamentals(sym)
		if r.Status != contract.StatusError || r.Error == nil || r.Error.Code != contract.ErrNotFound {
			t.Errorf("expected ErrNotFound for unseeded symbol %s (no fake data), got status=%s err=%+v", sym, r.Status, r.Error)
		}
	}
}

func hasWarningCode(warnings []contract.Warning, code string) bool {
	for _, w := range warnings {
		if w.Code == code {
			return true
		}
	}
	return false
}

func TestService_AllToolsComprehensiveAudit(t *testing.T) {
	svc := NewService(&config.Config{}, nil)

	// Tool 1: داشبورد و سلامت (GetHealth)
	health := svc.GetHealth()
	if health.Status != contract.StatusSuccess || health.Data.Status != "healthy" {
		t.Errorf("Tool 1 [GetHealth] failed: %+v", health)
	} else {
		t.Logf("Tool 1 [Health]: Status=%s, Alloc=%.1fMB, OfflineReady=%v", health.Data.Status, health.Data.MemoryAllocMB, health.Data.OfflineReady)
	}

	// Tool 2: دیده‌بان‌های بازار (Watchlists)
	wlResp := svc.GetWatchlists()
	if wlResp.Status != contract.StatusSuccess || wlResp.Data == nil {
		t.Errorf("Tool 2 [GetWatchlists] failed: %+v", wlResp)
	} else {
		t.Logf("Tool 2 [Watchlists]: %d watchlists loaded", len(*wlResp.Data))
	}

	// Tool 3: کتابخانه ویژگی‌ها (Feature Library - P5)
	featResp := svc.ListFeatures()
	if featResp.Status != contract.StatusSuccess || featResp.Data == nil || len(*featResp.Data) == 0 {
		t.Errorf("Tool 3 [ListFeatures] failed: %+v", featResp)
	} else {
		t.Logf("Tool 3 [Features]: %d features registered in registry", len(*featResp.Data))
	}

	// Tool 4: آزمایشگاه فرمول (Formula Lab - P4)
	formResp := svc.ListFormulas()
	if formResp.Status != contract.StatusSuccess || formResp.Data == nil {
		t.Errorf("Tool 4 [ListFormulas] failed: %+v", formResp)
	} else {
		t.Logf("Tool 4 [FormulaLab]: %d formulas managed", len(*formResp.Data))
	}

	// Tool 5: تحلیل بنیادی کدال (Codal Fundamentals - P6)
	fundResp := svc.GetSymbolFundamentals("فولاد")
	if fundResp.Status != contract.StatusSuccess {
		t.Errorf("Tool 5 [Codal Fundamentals] failed: %+v", fundResp)
	} else {
		t.Logf("Tool 5 [Fundamentals P6]: Symbol=%s, TracingNo=%d", fundResp.Data.Symbol, fundResp.Data.Report.Metadata.TracingNo)
	}

	// Tool 6: متغیرهای کلان بازار (Macro Provider)
	macroResp := svc.GetMacroSnapshot()
	if macroResp.Status != contract.StatusSuccess || macroResp.Data == nil {
		t.Errorf("Tool 6 [GetMacroSnapshot] failed: %+v", macroResp)
	} else {
		t.Logf("Tool 6 [Macro]: %d indicators monitored", len(macroResp.Data.Indicators))
	}

	// Tool 7: فیلتر و رتبه‌بندی سهام (Screener Presets)
	presetResp := svc.GetScreenerPresets()
	if presetResp.Status != contract.StatusSuccess || presetResp.Data == nil {
		t.Errorf("Tool 7 [GetScreenerPresets] failed: %+v", presetResp)
	} else {
		t.Logf("Tool 7 [Screener Presets]: %d presets loaded", len(*presetResp.Data))
	}

	// Tool 8: رویدادها و ریسک (Event Study & Risk Flags - P3)
	riskResp := svc.GetRiskFlags()
	if riskResp.Status != contract.StatusSuccess || riskResp.Data == nil {
		t.Errorf("Tool 8 [GetRiskFlags] failed: %+v", riskResp)
	} else {
		t.Logf("Tool 8 [RiskFlags]: %d risk flags found", len(*riskResp.Data))
	}

	// Tool 9: ایده‌کاوی هوشمند (Idea Miner)
	ideaSources := svc.GetIdeaSources()
	if ideaSources.Status != contract.StatusSuccess || ideaSources.Data == nil || len(*ideaSources.Data) == 0 {
		t.Errorf("Tool 9 [GetIdeaSources] failed: %+v", ideaSources)
	} else {
		t.Logf("Tool 9 [IdeaSources]: %d sources configured", len(*ideaSources.Data))
	}

	// Tool 10: بکتست و شبیه‌سازی (Backtest Strategies)
	stratResp := svc.GetBacktestStrategies()
	if stratResp.Status != contract.StatusSuccess || stratResp.Data == nil || len(*stratResp.Data) == 0 {
		t.Errorf("Tool 10 [GetBacktestStrategies] failed: %+v", stratResp)
	} else {
		t.Logf("Tool 10 [Backtest Strategies]: %d strategies available", len(*stratResp.Data))
	}

	// Tool 11: دستیار هوشمند محلی (LM Studio Health & Config)
	lmHealth := svc.CheckLMStudioHealth()
	if lmHealth.Status != contract.StatusSuccess || lmHealth.Data == nil {
		t.Errorf("Tool 11 [CheckLMStudioHealth] failed: %+v", lmHealth)
	} else {
		t.Logf("Tool 11 [LMStudio]: BaseURL=%s, Reachable=%v", lmHealth.Data.BaseURL, lmHealth.Data.Reachable)
	}

	// Tool 12: موتور گزینش طلایی سهام (Golden Screener)
	goldenResp := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if goldenResp.Status != contract.StatusSuccess || goldenResp.Data == nil || len(goldenResp.Data.FinalGolden5) == 0 {
		t.Errorf("Tool 12 [RunGoldenScreener] failed: %+v", goldenResp)
	} else {
		t.Logf("Tool 12 [GoldenScreener]: Top 1 = %s (Score: %.3f)", goldenResp.Data.FinalGolden5[0].Symbol, goldenResp.Data.FinalGolden5[0].CompositeScore)
	}

	// Tool 13: رصد کلان بازار و فرار سرمایه (Market Trend & Capital Flight)
	macroTrend := svc.GetMarketTrendAndCapitalFlight()
	if macroTrend.Status != contract.StatusSuccess {
		t.Errorf("Tool 13 [GetMarketTrendAndCapitalFlight] failed: %+v", macroTrend)
	} else {
		t.Logf("Tool 13 [Market Trend]: Regime=%s, CapitalFlight=%s", macroTrend.Data.Regime, macroTrend.Data.CapitalFlightSeverity)
	}

	// Tool 14: آنالیز روانشناسی سهم (Stock Psychology)
	psychResp := svc.AnalyzeStockPsychology("فولاد")
	if psychResp.Status != contract.StatusSuccess {
		t.Errorf("Tool 14 [AnalyzeStockPsychology] failed: %+v", psychResp)
	} else {
		t.Logf("Tool 14 [Stock Psychology]: FearGreed=%.1f/100, LateSession=%s", psychResp.Data.FearGreedIndex, psychResp.Data.LateSessionAggression)
	}

	// Tool 15: پیش‌بینی دترمینستیک روند (Deterministic Trend Forecasting)
	forecastResp := svc.ForecastSymbolTrend("فولاد")
	if forecastResp.Status != contract.StatusSuccess {
		t.Errorf("Tool 15 [ForecastSymbolTrend] failed: %+v", forecastResp)
	} else {
		t.Logf("Tool 15 [Trend Forecast]: Forecast3D=%s, Confidence=%.1f%%", forecastResp.Data.Forecast3D, forecastResp.Data.ConfidenceScore)
	}

	// Tool 16: بهینه‌سازی On-Demand فرمول‌ها (Dynamic Optimization)
	optReq := golden.OptimizationRequest{LookbackWindows: 10, TargetObjective: "max_sharpe"}
	optResp := svc.RunGoldenOptimizationOnDemand(optReq)
	if optResp.Status != contract.StatusSuccess {
		t.Errorf("Tool 16 [RunGoldenOptimizationOnDemand] failed: %+v", optResp)
	} else {
		t.Logf("Tool 16 [On-Demand Optimization]: WinRate=%.1f%%, Sharpe=%.2f", optResp.Data.OptimalMetrics.WinRate, optResp.Data.OptimalMetrics.SharpeRatio)
	}

	// Tool 17: شکارچی سهام پایان اصلاح نزولی (Bottom Reversal Hunter)
	reversalResp := svc.GetBottomReversalPicks()
	if reversalResp.Status != contract.StatusSuccess || reversalResp.Data == nil {
		t.Errorf("Tool 17 [GetBottomReversalPicks] failed: %+v", reversalResp)
	} else {
		t.Logf("Tool 17 [BottomReversal]: %d picks identified at correction bottom", len(*reversalResp.Data))
	}

	// Tool 18: تحلیل پرایس‌اکشن، هندسه کندل‌استیک و ساختار بازار (Price Action & SMC)
	paResp := svc.AnalyzePriceAction("فولاد")
	if paResp.Status != contract.StatusSuccess || paResp.Data == nil {
		t.Errorf("Tool 18 [AnalyzePriceAction] failed: %+v", paResp)
	} else {
		t.Logf("Tool 18 [Price Action]: Pattern=%s, Structure=%s, Score=%.2f, Signals=%v",
			paResp.Data.PrimaryPattern, paResp.Data.MarketStructure, paResp.Data.PriceActionScore, paResp.Data.PriceActionSignals)
	}
}

func TestService_GetBottomReversalPicks(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	res := svc.GetBottomReversalPicks()
	if res.Status != contract.StatusSuccess {
		t.Fatalf("GetBottomReversalPicks failed: %v", res.Error)
	}
	if res.Data == nil {
		t.Fatalf("expected non-nil data")
	}

	t.Logf("\n=== 🎯 سهام برگزیده در پایان اصلاح نزولی و آماده چرخش صعودی (سرویس دسکتاپ) ===")
	for idx, s := range *res.Data {
		t.Logf("  #%d نماد: %-6s | مرحله: %-18s | ضریب اطمینان: %5.1f%% | حاشیه امنیت: %+5.1f%% | سرانه خریدار: %.2f | آخرین قیمت: %.0f ریال | پرایس‌اکشن: %s (امتیاز: %.2f)",
			idx+1, s.Symbol, s.BottomReversal.ExhaustionStage, s.BottomReversal.ReversalConfidenceScore,
			s.MarginOfSafety, s.BottomReversal.BuyerPowerAtDip, s.LastPrice, s.PriceAction.PrimaryPattern, s.PriceAction.PriceActionScore)
	}
}

func TestService_AnalyzePriceAction(t *testing.T) {
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)

	// 1. Empty symbol validation
	resEmpty := svc.AnalyzePriceAction("")
	if resEmpty.Status != contract.StatusError || resEmpty.Error == nil || resEmpty.Error.Code != contract.ErrInvalidArgument {
		t.Fatalf("expected ErrInvalidArgument for empty symbol, got: %+v", resEmpty)
	}

	// 2. Not found symbol validation
	resNotFound := svc.AnalyzePriceAction("نماد_ناموجود")
	if resNotFound.Status != contract.StatusError || resNotFound.Error == nil || resNotFound.Error.Code != contract.ErrNotFound {
		t.Fatalf("expected ErrNotFound for missing symbol, got: %+v", resNotFound)
	}

	// 3. Valid symbol execution
	resValid := svc.AnalyzePriceAction("فولاد")
	if resValid.Status != contract.StatusSuccess || resValid.Data == nil {
		t.Fatalf("expected success for 'فولاد', got: %+v", resValid)
	}

	t.Logf("\n=== 🕯️ خروجی تحلیل پرایس‌اکشن نماد فولاد (Desktop IPC) ===")
	t.Logf("نماد: %s", resValid.Data.Symbol)
	t.Logf("الگوی اولیه کندل: %s", resValid.Data.PrimaryPattern)
	t.Logf("ساختار بازار (SMC): %s", resValid.Data.MarketStructure)
	t.Logf("امتیاز پرایس‌اکشن: %.2f / 1.00", resValid.Data.PriceActionScore)
	t.Logf("نسبت طول بدنه به کل کندل: %.1f%%", resValid.Data.BodyRatioPct)
	t.Logf("نسبت سایه پایینی (تقاضای کف): %.1f%%", resValid.Data.LowerWickRatioPct)
	t.Logf("نسبت سایه بالایی (عرضه سقف): %.1f%%", resValid.Data.UpperWickRatioPct)
	t.Logf("ریجکت صعودی از کف: %v", resValid.Data.IsBullishRejection)
	t.Logf("جذب حجم (Stopping Volume): %v", resValid.Data.IsStoppingVolume)
	t.Logf("سیگنال‌ها: %v", resValid.Data.PriceActionSignals)
}

func TestService_RunGoldenScreener_CustomConfig(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	// Run with default config
	resDefault := svc.RunGoldenScreener(golden.GoldenConfig{})
	if resDefault.Status != contract.StatusSuccess || resDefault.Data == nil {
		t.Fatalf("expected success with default config, got: %+v", resDefault)
	}

	// Run with impossible threshold (min_buyer_power_ratio: 99.0)
	customCfg := golden.DefaultGoldenConfig()
	customCfg.MinBuyerPowerRatio = 99.0
	resCustom := svc.RunGoldenScreener(customCfg)
	if resCustom.Status != contract.StatusSuccess || resCustom.Data == nil {
		t.Fatalf("expected success with custom config, got: %+v", resCustom)
	}

	// Under MinBuyerPowerRatio = 99.0, no symbol should pass the threshold into FinalGolden5
	if len(resCustom.Data.FinalGolden5) > 0 {
		t.Errorf("expected 0 picks with min_buyer_power_ratio=99.0, got %d", len(resCustom.Data.FinalGolden5))
	}
}

func TestService_SaveLMStudioConfig_Safety(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	cfg := llm.LMStudioSettings{
		BaseURL:        "http://localhost:1234/v1",
		ChatModel:      "test-model",
		TimeoutSeconds: 10,
		Temperature:    0.7,
	}

	res := svc.SaveLMStudioConfig(cfg)
	if res.Status != contract.StatusSuccess || res.Data == nil {
		t.Fatalf("expected success saving LM Studio config, got: %+v", res)
	}

	if res.Data.ChatModel != "test-model" {
		t.Errorf("expected model 'test-model', got %q", res.Data.ChatModel)
	}
}

func TestService_RunPredictThenVerify_Execution(t *testing.T) {
	svc := NewService(config.DefaultConfig(), nil)

	res := svc.RunPredictThenVerify(VerifyRequest{
		FormulaID: "",
		Horizons:  []int{1, 3},
		Seed:      42,
	})

	if res.Status != contract.StatusSuccess || res.Data == nil {
		t.Fatalf("expected success for RunPredictThenVerify, got: %+v", res)
	}
}

func TestService_RunGoldenScreener_LiveMock(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/StaticData/GetStaticData", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"staticData":[{"id":27,"code":27,"type":"IndustrialGroup","name":"فلزات اساسي"},{"id":44,"code":44,"type":"IndustrialGroup","name":"محصولات شيميايي"}]}`))
	})
	mux.HandleFunc("/tsev2/data/MarketWatchPlus.aspx", func(w http.ResponseWriter, r *http.Request) {
		// فولاد: liquid & buyable; فخوز: locked buy queue at ceiling with 0 ask; نوری: liquid chemical; کنورح: rights (must be filtered out)
		payload := "1@2@" +
			"46348559193224090,IRO1FOLD0001,فولاد,فولاد مبارکه اصفهان,123000,5820,5960,5970,15000,200000000,1190000000000,5800,5980,5820,693,1,100,1,27,5990.00,5650.00,1935000000000,300,,,N1;" +
			"46182938475619283,IRO1FKHZ0001,فخوز,فولاد خوزستان,123000,3800,3800,3800,200,2500000,95000000000,3800,3800,3620,400,20000000,100,1,27,3800.00,3440.00,1000000000,300,,,N1;" +
			"59182746281928471,IRO1NURI0001,نوری,پتروشیمی نوری,123000,51800,52500,52700,8000,15000000,790000000000,51500,52900,51500,6500,1,100,1,44,53040.00,49960.00,9000000000,300,,,N2;" +
			"22222222222222222,IRO3KHDZ0002,خدیزل2,بهمن دیزل,123000,2200,2250,2260,50,100000000,225000000000,2200,2260,2200,400,1,100,2,34,2300.00,2100.00,1000000000,303,,,K2;" +
			"99999999999999999,IRO1KNOR0002,کنورح,ح. توسعه معدنی صبانور,123000,1000,1000,1000,100,30000000,30000000000,1000,1000,980,,1,100,1,13,1050.00,950.00,100000000,400,,,N2@" +
			"46348559193224090,1,3,10,5960,5980,5000000,4000000;" +
			"46182938475619283,1,0,500,3800,0,65000000,0;" +
			"59182746281928471,1,4,8,52600,52800,1200000,900000@9"
		_, _ = w.Write([]byte(payload))
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeAll", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"clientTypeAllDto":[{"insCode":"46348559193224090","buy_I_Volume":140000000,"buy_N_Volume":60000000,"buy_CountI":2000,"buy_CountN":20,"sell_I_Volume":100000000,"sell_N_Volume":100000000,"sell_CountI":2500,"sell_CountN":30},{"insCode":"59182746281928471","buy_I_Volume":10000000,"buy_N_Volume":5000000,"buy_CountI":800,"buy_CountN":10,"sell_I_Volume":8000000,"sell_N_Volume":7000000,"sell_CountI":950,"sell_CountN":12}]}`))
	})
	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceDailyList/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var items []string
		baseDate := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
		price := 5000
		for i := 0; i < 40; i++ {
			if i >= 35 {
				price += 35
			} else if i%2 == 0 {
				price += 20
			} else {
				price -= 18
			}
			d := baseDate.AddDate(0, 0, i).Format("20060102")
			items = append(items, fmt.Sprintf(
				`{"dEven":%s,"pClosing":%d,"pDrCotVal":%d,"priceYesterday":%d,"priceFirst":%d,"priceMin":%d,"priceMax":%d,"qTotTran5J":100000000,"qTotCap":500000000000}`,
				d, price, price+10, price-10, price-5, price-20, price+20,
			))
		}
		_, _ = w.Write([]byte(fmt.Sprintf(`{"closingPriceDaily":[%s]}`, strings.Join(items, ","))))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.OldBaseURL = srv.URL
	opts.RateLimitRPS = 100
	client := tsetmc.NewClient(opts)

	svc := NewService(config.DefaultConfig(), client)
	res := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if res.Status != contract.StatusSuccess || res.Data == nil {
		t.Fatalf("RunGoldenScreener live mock failed: %+v", res)
	}
	if res.Data.TotalUniverseCount != 3 {
		t.Errorf("expected 3 equities (rights filtered out), got %d", res.Data.TotalUniverseCount)
	}
	if res.Data.ExcludedLockedQueue != 1 {
		t.Errorf("expected 1 excluded locked queue (فخوز), got %d", res.Data.ExcludedLockedQueue)
	}
	metals, ok := res.Data.SectorCategories["فلزات اساسی"]
	if !ok || len(metals.Top5) != 1 || metals.Top5[0].Symbol != "فولاد" {
		t.Fatalf("expected فولاد in فلزات اساسی, got %+v", res.Data.SectorCategories["فلزات اساسی"])
	}
	if metals.Top5[0].Factors.TechnicalScore <= 0.2 {
		t.Errorf("expected enriched technical score > 0.2 from candle history, got %.2f", metals.Top5[0].Factors.TechnicalScore)
	}

	// Second call must hit 3-minute live cache
	res2 := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if res2.Meta == nil || !res2.Meta.IsCached {
		t.Errorf("expected cached response on second call, got meta=%+v", res2.Meta)
	}
	svc.ClearCache()
}

func TestService_LiveGoldenScanOptional(t *testing.T) {
	if os.Getenv("TSETMC_LIVE_TEST") != "1" {
		t.Skip("Skipping live Golden Screener scan (set TSETMC_LIVE_TEST=1 to run)")
	}

	cfg := config.LoadConfig()
	opts := tsetmc.DefaultClientOptions()
	opts.RateLimitRPS = 4.0
	opts.Burst = 10
	opts.MaxConcurrent = 6
	client := tsetmc.NewClient(opts)

	svc := NewService(cfg, client)
	res := svc.RunGoldenScreener(golden.DefaultGoldenConfig())
	if res.Status != contract.StatusSuccess || res.Data == nil {
		t.Fatalf("live RunGoldenScreener failed: %+v", res.Error)
	}

	uni := svc.GetGoldenUniverse()
	byIns := make(map[string]golden.GoldenSymbolInput, len(uni))
	for _, u := range uni {
		byIns[u.InsCode] = u
	}

	type livePickDetail struct {
		Rank            int      `json:"rank"`
		Symbol          string   `json:"symbol"`
		CompanyName     string   `json:"company_name"`
		Market          string   `json:"market"`
		SectorName      string   `json:"sector_name"`
		LastPrice       float64  `json:"last_price"`
		PriceChangePct  float64  `json:"price_change_pct"`
		ValueBillionIRR float64  `json:"value_billion_irr"`
		BuyerPowerRatio float64  `json:"buyer_power_ratio"`
		IndividualNetB  float64  `json:"individual_net_billion_irr"`
		PERatio         float64  `json:"pe_ratio"`
		EPS             float64  `json:"eps"`
		RSI14           float64  `json:"rsi_14"`
		MACDHist        float64  `json:"macd_hist"`
		VolumeRatio     float64  `json:"volume_ratio"`
		CompositeScore  float64  `json:"composite_score"`
		Forecast3D      string   `json:"forecast_3d"`
		MarginOfSafety  float64  `json:"margin_of_safety"`
		WhySelected     []string `json:"why_selected"`
		RiskNotes       []string `json:"risk_notes,omitempty"`
	}
	toDetail := func(s golden.ScoredGoldenSymbol) livePickDetail {
		raw := byIns[s.InsCode]
		return livePickDetail{
			Rank:            s.Rank,
			Symbol:          s.Symbol,
			CompanyName:     s.CompanyName,
			Market:          string(s.Market),
			SectorName:      s.SectorName,
			LastPrice:       s.LastPrice,
			PriceChangePct:  s.PriceChangePct,
			ValueBillionIRR: s.Value / 1e9,
			BuyerPowerRatio: s.BuyerPowerRatio,
			IndividualNetB:  (float64(raw.IndividualNetVol) * raw.LastPrice) / 1e9,
			PERatio:         raw.PERatio,
			EPS:             raw.EPS,
			RSI14:           raw.RSI14,
			MACDHist:        raw.MACDHist,
			VolumeRatio:     raw.VolumeRatio,
			CompositeScore:  s.CompositeScore,
			Forecast3D:      string(s.Forecast.Forecast3D),
			MarginOfSafety:  s.MarginOfSafety,
			WhySelected:     s.WhySelected,
			RiskNotes:       s.RiskNotes,
		}
	}

	type sectorSummary struct {
		Sector         string           `json:"sector"`
		TotalEvaluated int              `json:"total_evaluated"`
		EligibleCount  int              `json:"eligible_count"`
		Top3           []livePickDetail `json:"top_3"`
	}

	sectors := make([]sectorSummary, 0, len(res.Data.SectorCategories))
	for sec, grp := range res.Data.SectorCategories {
		if len(grp.Top5) == 0 {
			continue
		}
		limit := 3
		if len(grp.Top5) < limit {
			limit = len(grp.Top5)
		}
		top3 := make([]livePickDetail, 0, limit)
		for i := 0; i < limit; i++ {
			top3 = append(top3, toDetail(grp.Top5[i]))
		}
		sectors = append(sectors, sectorSummary{
			Sector:         sec,
			TotalEvaluated: grp.TotalEvaluated,
			EligibleCount:  grp.EligibleCount,
			Top3:           top3,
		})
	}
	sort.Slice(sectors, func(i, j int) bool {
		if sectors[i].EligibleCount != sectors[j].EligibleCount {
			return sectors[i].EligibleCount > sectors[j].EligibleCount
		}
		return sectors[i].TotalEvaluated > sectors[j].TotalEvaluated
	})

	final5 := make([]livePickDetail, 0, len(res.Data.FinalGolden5))
	for _, p := range res.Data.FinalGolden5 {
		final5 = append(final5, toDetail(p))
	}
	reversals := make([]livePickDetail, 0, len(res.Data.BottomReversalPicks))
	for _, p := range res.Data.BottomReversalPicks {
		reversals = append(reversals, toDetail(p))
	}

	report := map[string]any{
		"evaluated_at":          res.Data.EvaluatedAt,
		"total_universe_count":  res.Data.TotalUniverseCount,
		"excluded_suspended":    res.Data.ExcludedSuspended,
		"excluded_locked_queue": res.Data.ExcludedLockedQueue,
		"excluded_low_liq":      res.Data.ExcludedLowLiquidity,
		"excluded_inst_dump":    res.Data.ExcludedInstitutionalDump,
		"market_trend":          res.Data.MarketTrend,
		"final_golden_5":        final5,
		"bottom_reversal_picks": reversals,
		"sectors":               sectors,
	}

	if outPath := os.Getenv("GOLDEN_LIVE_REPORT_PATH"); outPath != "" {
		b, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			t.Fatalf("marshal report: %v", err)
		}
		if err := os.WriteFile(outPath, b, 0644); err != nil {
			t.Fatalf("write report: %v", err)
		}
		t.Logf("Wrote live Golden report to %s (sectors=%d, universe=%d)", outPath, len(sectors), res.Data.TotalUniverseCount)
	}
}

func TestService_ApproveResearchHypothesis_PersistsAcrossRestart(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg := config.DefaultConfig()
	svc1 := NewService(cfg, nil)

	res := svc1.ApproveResearchHypothesis("hyp-persist-42")
	if res.Status != contract.StatusSuccess {
		t.Fatalf("ApproveResearchHypothesis failed: %v", res.Error)
	}
	if !svc1.IsResearchHypothesisApproved("hyp-persist-42") {
		t.Fatalf("expected svc1 to mark hyp-persist-42 approved")
	}

	svc2 := NewService(cfg, nil)
	if !svc2.IsResearchHypothesisApproved("hyp-persist-42") {
		t.Fatalf("expected svc2 after restart to retain approval for hyp-persist-42")
	}
}

func TestService_LiveTSETMCAndCodalIntegration_OfflineMock(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	type symDef struct {
		insCode string
		symbol  string
		name    string
		sector  string
		csv     string
		flow    int
		yVal    int
		basePx  float64
	}
	defs := []symDef{
		{"10000000000000001", "فولاد", "فولاد مبارکه اصفهان", "فلزات اساسی", "27", 1, 300, 5000},
		{"10000000000000002", "فملی", "ملی صنایع مس ایران", "فلزات اساسی", "27", 1, 300, 7200},
		{"10000000000000003", "شپنا", "پالایش نفت اصفهان", "فراورده هاي نفتي", "23", 1, 300, 6100},
		{"10000000000000004", "وبملت", "بانک ملت", "بانک ها", "57", 1, 300, 2600},
		{"10000000000000005", "شستا", "سرمایه گذاری تامین اجتماعی", "سرمایه گذاري ها", "56", 1, 300, 1400},
		{"10000000000000006", "کمند", "صندوق سرمایه‌گذاری با درآمد ثابت کمند", "صندوق سرمایه گذاری", "68", 2, 305, 10200},
	}

	// Build 90 trading days of ascending dates so history, walk-forward, formulalab, golden, and events all align.
	baseDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	const totalDays = 90

	mux := http.NewServeMux()
	mux.HandleFunc("/api/StaticData/GetStaticData", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"staticData":[
			{"id":27,"code":27,"type":"IndustrialGroup","name":"فلزات اساسی"},
			{"id":23,"code":23,"type":"IndustrialGroup","name":"فراورده هاي نفتي"},
			{"id":57,"code":57,"type":"IndustrialGroup","name":"بانک ها"},
			{"id":56,"code":56,"type":"IndustrialGroup","name":"سرمایه گذاري ها"},
			{"id":68,"code":68,"type":"IndustrialGroup","name":"صندوق سرمایه گذاری"}
		]}`))
	})
	mux.HandleFunc("/tsev2/data/MarketWatchPlus.aspx", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "use json", http.StatusBadGateway)
	})
	mux.HandleFunc("/api/ClosingPrice/GetMarketWatch", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var items []map[string]any
		for _, d := range defs {
			items = append(items, map[string]any{
				"insCode": d.insCode, "insID": "IRO" + d.insCode, "lva": d.symbol, "lvc": d.name,
				"eps": d.basePx * 0.18, "pe": "5.5", "pmd": d.basePx, "pmo": d.basePx, "qtj": 50000000,
				"pdv": d.basePx, "ztt": 5000, "qtc": d.basePx * 50000000, "bv": 10000000,
				"pmn": d.basePx * 0.98, "pmx": d.basePx * 1.02, "py": d.basePx * 0.99,
				"pf": d.basePx, "pcl": d.basePx, "yVal": d.yVal, "flow": d.flow,
				"cGrValCot": "N1", "csv": d.csv, "pMax": d.basePx * 1.05, "pMin": d.basePx * 0.95,
				"ztd": 1000000000, "hEven": 123000,
				"blDs": []map[string]any{
					{"n": 1, "qmd": 1000000, "pmd": d.basePx * 0.999, "zmd": 10, "qmo": 900000, "pmo": d.basePx * 1.001, "zmo": 8},
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"marketwatch": items})
	})
	mux.HandleFunc("/tsev2/data/ClientTypeAll.aspx", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "use json", http.StatusBadGateway)
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeAll", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var items []map[string]any
		for _, d := range defs {
			buyI := int64(30000000)
			sellI := int64(20000000)
			if d.yVal == 305 {
				// Fixed-income ETF net outflow
				buyI = 5000000
				sellI = 15000000
			}
			items = append(items, map[string]any{
				"insCode":      d.insCode,
				"buy_I_Volume": buyI, "buy_CountI": 1000, "sell_I_Volume": sellI, "sell_CountI": 1200,
				"buy_N_Volume": 5000000, "buy_CountN": 10, "sell_N_Volume": 15000000, "sell_CountN": 12,
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"clientTypeAllDto": items})
	})
	mux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		parts := strings.Split(r.URL.Path, "/")
		q := parts[len(parts)-1]
		var out []map[string]any
		for _, d := range defs {
			if strings.Contains(d.symbol, q) || q == d.symbol {
				out = append(out, map[string]any{"insCode": d.insCode, "lVal18AFC": d.symbol, "lVal30": d.name, "cSecVal": d.csv})
			}
		}
		if len(out) == 0 {
			out = append(out, map[string]any{"insCode": defs[0].insCode, "lVal18AFC": defs[0].symbol, "lVal30": defs[0].name, "cSecVal": defs[0].csv})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"instrumentSearch": out})
	})
	mux.HandleFunc("/api/Instrument/GetInstrumentInfo/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		parts := strings.Split(r.URL.Path, "/")
		ins := parts[len(parts)-1]
		for _, d := range defs {
			if d.insCode == ins {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"instrumentInfo": map[string]any{
						"insCode": d.insCode, "lVal18AFC": d.symbol, "lVal30": d.name,
						"sector": map[string]any{"lSecVal": d.sector},
					},
				})
				return
			}
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceDailyList/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		parts := strings.Split(r.URL.Path, "/")
		ins := parts[len(parts)-2]
		var base float64 = 5000
		for _, d := range defs {
			if d.insCode == ins {
				base = d.basePx
				break
			}
		}
		var list []map[string]any
		// Descending by date, matching TSETMC response convention
		for i := totalDays - 1; i >= 0; i-- {
			dt := baseDate.AddDate(0, 0, i)
			dEven, _ := strconv.Atoi(dt.Format("20060102"))
			px := base * (1.0 + float64(i)*0.002 + 0.015*((float64(i%7)-3)/3.0))
			prev := px * 0.995
			list = append(list, map[string]any{
				"dEven": dEven, "pClosing": px, "pDrCotVal": px, "priceFirst": prev,
				"priceYesterday": prev, "priceMin": px * 0.985, "priceMax": px * 1.015,
				"qTotTran5J": 40000000, "qTotCap": px * 40000000, "zTotTran": 4000,
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"closingPriceDaily": list})
	})

	codalMux := http.NewServeMux()
	codalMux.HandleFunc("/api/search/v2/q", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 1403/10/22 = 2025-01-11, which falls cleanly inside the 90-day mock TSETMC history!
		_, _ = w.Write([]byte(`{"Page":1,"Total":1,"IsAttacker":false,"Letters":[{"Id":901,"Symbol":"فولاد","CompanyName":"فولاد مبارکه اصفهان","Title":"تصمیمات مجمع عمومی عادی سالیانه","LetterCode":"ن-۳۱","PublishDateTime":"1403/10/22 10:00:00","Url":"/Reports/Decision.aspx?LetterSerial=901","TracingNo":901001}]}`))
	})

	tsetmcSrv := httptest.NewServer(mux)
	defer tsetmcSrv.Close()
	codalSrv := httptest.NewServer(codalMux)
	defer codalSrv.Close()

	tOpts := tsetmc.DefaultClientOptions()
	tOpts.BaseURL = tsetmcSrv.URL
	tOpts.OldBaseURL = tsetmcSrv.URL
	tOpts.RateLimitRPS = 500
	tOpts.Burst = 500
	tOpts.MaxConcurrent = 20
	tClient := tsetmc.NewClient(tOpts)

	cfg := config.DefaultConfig()
	cfg.TSETMCBaseURL = tsetmcSrv.URL
	cfg.CodalBaseURL = codalSrv.URL
	cfg.CodalRateLimitRPS = 500

	svc := NewService(cfg, tClient)
	svc.SetCodalClient(codal.NewClient(codal.ClientOptions{
		BaseURL:      codalSrv.URL,
		HTTPClient:   codalSrv.Client(),
		RateLimitRPS: 500,
		Burst:        500,
	}))

	// 1. Live Fixed-Income ETF flow in MarketTrend
	trendRes := svc.GetMarketTrendAndCapitalFlight()
	if trendRes.Status != contract.StatusSuccess || trendRes.Data == nil {
		t.Fatalf("GetMarketTrendAndCapitalFlight failed: %+v", trendRes.Error)
	}
	if hasWarningCode(trendRes.Warnings, "ESTIMATED_FIXED_INCOME_FLOW") {
		t.Errorf("expected real fixed-income ETF flow without ESTIMATED_FIXED_INCOME_FLOW warning")
	}
	// Expected fixed-income flow: (5M - 15M) * 10200 = -102,000,000,000
	if trendRes.Data.FixedIncomeNetFlow >= 0 {
		t.Errorf("expected negative fixed-income net flow from ETF mock, got %v", trendRes.Data.FixedIncomeNetFlow)
	}

	// 2. Live Golden Backtest
	btRes := svc.RunGoldenBacktest(golden.DefaultGoldenBacktestRequest())
	if btRes.Status != contract.StatusSuccess || btRes.Data == nil {
		t.Fatalf("RunGoldenBacktest failed: %+v", btRes.Error)
	}
	if btRes.Data.IsSimulated || btRes.Data.DataSource != "tsetmc_daily_history" {
		t.Errorf("expected live golden backtest, got IsSimulated=%v DataSource=%s", btRes.Data.IsSimulated, btRes.Data.DataSource)
	}
	if hasWarningCode(btRes.Warnings, "SYNTHETIC_DEMO_DATA") {
		t.Errorf("did not expect SYNTHETIC_DEMO_DATA in live golden backtest")
	}

	// 3. Live Dynamic Golden Optimization
	optRes := svc.RunGoldenOptimizationOnDemand(golden.OptimizationRequest{LookbackWindows: 15, TargetObjective: "max_sharpe"})
	if optRes.Status != contract.StatusSuccess || optRes.Data == nil {
		t.Fatalf("RunGoldenOptimizationOnDemand failed: %+v", optRes.Error)
	}
	if optRes.Data.IsSimulated || optRes.Data.DataSource != "tsetmc_daily_history" {
		t.Errorf("expected live golden optimization, got IsSimulated=%v DataSource=%s", optRes.Data.IsSimulated, optRes.Data.DataSource)
	}

	// 4. Live Walk-Forward Analysis + real Baselines
	wfRes := svc.RunWalkForwardAnalysis(WalkForwardRequest{
		Hypothesis: research.ResearchHypothesis{ID: "live-hyp", Title: "Live SMA"},
		Config: research.WalkForwardConfig{
			TrainWindowDays: 40,
			TestWindowDays:  20,
			StepDays:        20,
			InitialCapital:  1_000_000_000,
			MaxPositions:    3,
			FeeModel:        backtest.DefaultFeeModel(),
		},
		StrategyID: "sma_crossover",
		Symbols:    []string{"فولاد", "فملی", "شپنا"},
	})
	if wfRes.Status != contract.StatusSuccess || wfRes.Data == nil {
		t.Fatalf("RunWalkForwardAnalysis failed: %+v", wfRes.Error)
	}
	if wfRes.Data.IsSimulated || wfRes.Data.DataSource != "tsetmc_daily_history" {
		t.Errorf("expected live walk-forward, got IsSimulated=%v DataSource=%s", wfRes.Data.IsSimulated, wfRes.Data.DataSource)
	}
	if hasWarningCode(wfRes.Warnings, "SYNTHETIC_DEMO_DATA") || hasWarningCode(wfRes.Warnings, "ESTIMATED_BASELINES") {
		t.Errorf("unexpected synthetic/estimated warnings in live walk-forward: %+v", wfRes.Warnings)
	}

	// 5. Live FormulaLab Search & Predict-then-Verify
	searchRes := svc.SearchFormulas(7, 5)
	if searchRes.Status != contract.StatusSuccess || len(*searchRes.Data) == 0 {
		t.Fatalf("SearchFormulas failed: %+v", searchRes.Error)
	}
	if hasWarningCode(searchRes.Warnings, "SYNTHETIC_DEMO_DATA") {
		t.Errorf("did not expect SYNTHETIC_DEMO_DATA in live SearchFormulas")
	}

	verifyRes := svc.RunPredictThenVerify(VerifyRequest{Mode: "REPLAY"})
	if verifyRes.Status != contract.StatusSuccess || verifyRes.Data == nil {
		t.Fatalf("RunPredictThenVerify failed: %+v", verifyRes.Error)
	}
	if hasWarningCode(verifyRes.Warnings, "SYNTHETIC_DEMO_DATA") {
		t.Errorf("did not expect SYNTHETIC_DEMO_DATA in live RunPredictThenVerify")
	}

	// 6. Live Codal + TSETMC Event Study
	evRes := svc.GetEventStudyReport()
	if evRes.Status != contract.StatusSuccess || evRes.Data == nil {
		t.Fatalf("GetEventStudyReport failed: %+v", evRes.Error)
	}
	if hasWarningCode(evRes.Warnings, "DEMO_STATIC_DATA") {
		t.Errorf("did not expect DEMO_STATIC_DATA when live Codal events loaded")
	}
}

func TestService_LiveIntegration_MacroAndIdeaMiner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tgju":
			_, _ = w.Write([]byte(`{"current":{"price_dollar_rl":{"p":"840,000","d":"4,000","dp":"0.48"},"sekeb":{"p":"730,000,000","d":"2,000,000","dp":"0.27"}}}`))
		case "/rss/main":
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><item><title>ورود پول حقیقی به سهام فولاد و مس</title><link>https://example.com/1</link><description>رشد تقاضا</description></item></channel></rss>`))
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow:\n"))
		case "/v1/embeddings":
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			type embItem struct {
				Index     int       `json:"index"`
				Embedding []float64 `json:"embedding"`
			}
			data := make([]embItem, len(req.Input))
			for i := range req.Input {
				if i < 6 {
					data[i] = embItem{Index: i, Embedding: []float64{1, 0}}
				} else if i%2 == 0 {
					data[i] = embItem{Index: i, Embedding: []float64{1, 0}}
				} else {
					data[i] = embItem{Index: i, Embedding: []float64{0, 1}}
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tsetmcCli := tsetmc.NewClient(tsetmc.ClientOptions{BaseURL: srv.URL, OldBaseURL: srv.URL})
	svc := NewService(config.DefaultConfig(), tsetmcCli)
	svc.SetMacroProvider(macro.NewLiveProvider(srv.Client(), &macro.LiveEndpoints{
		TGJUURLs: []string{srv.URL + "/tgju"},
	}))
	svc.SetIdeaCrawler(ideaminer.NewLiveCrawler(srv.Client(), []ideaminer.IdeaSource{
		{ID: "donya_bourse", Name: "اقتصاد آنلاین", URL: srv.URL + "/rss/main", IsActive: true, RobotsOK: true},
	}))
	llmStore, err := llm.NewSettingsStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewSettingsStore failed: %v", err)
	}
	if _, err := llmStore.Save(llm.LMStudioSettings{BaseURL: srv.URL + "/v1", TimeoutSeconds: 5}); err != nil {
		t.Fatalf("llmStore.Save failed: %v", err)
	}
	svc.SetLMStudioSettingsStore(llmStore)

	// 1. Live Macro should not emit DEMO_STATIC_DATA
	mRes := svc.GetMacroSnapshot()
	if mRes.Status != contract.StatusSuccess || mRes.Data == nil {
		t.Fatalf("GetMacroSnapshot failed: %+v", mRes.Error)
	}
	if hasWarningCode(mRes.Warnings, "DEMO_STATIC_DATA") {
		t.Errorf("did not expect DEMO_STATIC_DATA when live macro sources succeeded")
	}
	if !hasWarningCode(mRes.Warnings, "PARTIAL_LIVE_FALLBACK") {
		t.Errorf("expected PARTIAL_LIVE_FALLBACK for unconfigured indicators, got %+v", mRes.Warnings)
	}

	// 2. Live RSS IdeaMiner should not emit DEMO_STATIC_DATA
	iRes := svc.MineIdeas(ideaminer.MineIdeasRequest{SourceIDs: []string{"donya_bourse"}, MaxItems: 5})
	if iRes.Status != contract.StatusSuccess || iRes.Data == nil || len(iRes.Data.Ideas) != 1 {
		t.Fatalf("MineIdeas live failed: %+v", iRes)
	}
	if hasWarningCode(iRes.Warnings, "DEMO_STATIC_DATA") {
		t.Errorf("did not expect DEMO_STATIC_DATA when live RSS succeeded")
	}

	// 3. Live LM Studio embeddings evaluation
	eRes := svc.EvaluatePersianEmbeddings()
	if eRes.Status != contract.StatusSuccess || eRes.Data == nil || !eRes.Data.IsQualified {
		t.Fatalf("EvaluatePersianEmbeddings live failed: %+v", eRes)
	}
	if hasWarningCode(eRes.Warnings, "DEMO_STATIC_DATA") {
		t.Errorf("did not expect DEMO_STATIC_DATA when live embeddings succeeded")
	}
}
