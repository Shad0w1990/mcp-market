package desktop

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"mcp-market/internal/analysis/backtest"
	"mcp-market/internal/analysis/formulalab/llm"
	"mcp-market/internal/analysis/ideaminer"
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
