package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
)

type fakeMacroProvider struct {
	snap *macro.MacroSnapshot
	hist map[string]*macro.MacroSeries
}

func (f *fakeMacroProvider) GetSnapshot(_ context.Context) (*macro.MacroSnapshot, error) {
	return f.snap, nil
}

func (f *fakeMacroProvider) GetHistory(_ context.Context, id string, _ int) (*macro.MacroSeries, error) {
	if s, ok := f.hist[id]; ok {
		return s, nil
	}
	return &macro.MacroSeries{IndicatorID: id, IsSynthetic: true, Source: "offline_baseline"}, nil
}

func TestNewTools_ContractAndLogic(t *testing.T) {
	// Mock TSETMC endpoints for index history, market watch, client type all, and symbol history.
	mux := http.NewServeMux()
	mux.HandleFunc("/api/Index/GetIndexB2History/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"indexB2":[
			{"insCode":"32097828799138957","dEven":20261101,"xNivInuClMresIbs":2100000,"xNivInuPbMresIbs":2090000,"xNivInuPhMresIbs":2110000},
			{"insCode":"32097828799138957","dEven":20261102,"xNivInuClMresIbs":2150000,"xNivInuPbMresIbs":2100000,"xNivInuPhMresIbs":2160000},
			{"insCode":"32097828799138957","dEven":20261103,"xNivInuClMresIbs":2140000,"xNivInuPbMresIbs":2130000,"xNivInuPhMresIbs":2155000}
		]}`))
	})
	mux.HandleFunc("/tsev2/data/MarketWatchPlus.aspx", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r) // force JSON fallback cleanly in test
	})
	mux.HandleFunc("/api/StaticData/GetStaticData", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"staticData":[{"id":1,"code":27,"type":"IndustrialGroup","name":"فلزات اساسی"},{"id":2,"code":23,"type":"IndustrialGroup","name":"فرآورده های نفتی"}]}`))
	})
	mux.HandleFunc("/api/ClosingPrice/GetMarketWatch", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"marketwatch":[
			{"insCode":"111","lva":"فولاد","lvc":"فولاد مبارکه","pcl":3300,"pdv":3290,"py":3250,"qtj":10000000,"qtc":33000000000,"ztt":1200,"pe":6.5,"eps":500,"flow":1,"cGrValCot":"N1","pMax":3347,"pMin":3153,"ztd":1000000000,"csv":"27"},
			{"insCode":"222","lva":"شپنا","lvc":"پالایش نفت اصفهان","pcl":4500,"pdv":4490,"py":4400,"qtj":9000000,"qtc":40500000000,"ztt":1100,"pe":8.2,"eps":550,"flow":1,"cGrValCot":"N1","pMax":4532,"pMin":4268,"ztd":1000000000,"csv":"23"}
		]}`))
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeAll/1/0", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"clientTypeAllDto":[
			{"insCode":"111","buy_I_Volume":6000000,"sell_I_Volume":4000000,"buy_N_Volume":4000000,"sell_N_Volume":6000000,"buy_CountI":200,"sell_CountI":400,"buy_CountN":5,"sell_CountN":5},
			{"insCode":"222","buy_I_Volume":3000000,"sell_I_Volume":5000000,"buy_N_Volume":6000000,"sell_N_Volume":4000000,"buy_CountI":300,"sell_CountI":200,"buy_CountN":5,"sell_CountN":5}
		]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := tsetmc.DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.OldBaseURL = srv.URL
	opts.RequestTimeout = 2 * time.Second
	opts.RateLimitRPS = 100
	opts.Burst = 20
	client := tsetmc.NewClient(opts)

	mp := &fakeMacroProvider{
		snap: &macro.MacroSnapshot{
			AsOf: time.Now().UTC(),
			Indicators: []macro.MacroIndicator{
				{ID: "USD_FREE", Name: "دلار آزاد", Unit: "ریال", Value: 650000, ChangePct: 1.0, IsAvailable: true, IsStale: false, Source: "tgju"},
				{ID: "USD_NIMA", Name: "دلار نیما", Unit: "ریال", Value: 500000, ChangePct: 0.2, IsAvailable: true, IsStale: false, Source: "tgju"},
				{ID: "INTERBANK_RATE", Name: "بین‌بانکی", Unit: "%", Value: 23.85, IsAvailable: true, IsStale: true, Source: "baseline"},
			},
		},
		hist: map[string]*macro.MacroSeries{
			"USD_FREE": {
				IndicatorID: "USD_FREE",
				IsSynthetic: false,
				Points: []macro.MacroSeriesPoint{
					{Date: "2026-11-01", Value: 640000},
					{Date: "2026-11-02", Value: 645000},
					{Date: "2026-11-03", Value: 650000},
				},
			},
		},
	}

	ctx := context.Background()

	// 1. get_index_history
	res, err := IndexHistoryHandler(client, mp)(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"index": "overall", "limit": 10}},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_index_history failed: err=%v res=%+v", err, res)
	}
	var idxEnv contract.Response[indexHistoryResponse]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &idxEnv); err != nil {
		t.Fatalf("index unmarshal: %v", err)
	}
	if idxEnv.Data == nil || idxEnv.Data.ATH == nil || !idxEnv.Data.ATH.NearATHAlert {
		t.Fatalf("expected NearATHAlert=true, got %+v", idxEnv.Data)
	}
	if idxEnv.Data.ATH.USDAdjustedStatus != "computed" {
		t.Errorf("expected USDAdjustedStatus=computed, got %s", idxEnv.Data.ATH.USDAdjustedStatus)
	}

	// 2. get_macro_snapshot
	res, err = MacroSnapshotHandler(mp)(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"history_indicator": "INTERBANK_RATE"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_macro_snapshot failed: err=%v res=%+v", err, res)
	}
	var macEnv contract.Response[macroSnapshotResponse]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &macEnv); err != nil {
		t.Fatalf("macro unmarshal: %v", err)
	}
	if macEnv.Data.LiveCount != 2 || len(macEnv.Data.StaleIDs) != 1 || macEnv.Data.StaleIDs[0] != "INTERBANK_RATE" {
		t.Errorf("unexpected live/stale breakdown: %+v", macEnv.Data)
	}
	if macEnv.Data.FreeToNimaSpreadPct == nil || *macEnv.Data.FreeToNimaSpreadPct != 30.0 {
		t.Errorf("expected FreeToNimaSpreadPct=30.0, got %v", macEnv.Data.FreeToNimaSpreadPct)
	}
	if macEnv.Data.History == nil || !macEnv.Data.History.IsSynthetic {
		t.Errorf("expected synthetic flag on baseline history")
	}

	// 3. get_asset_macro_sensitivity
	res, err = AssetMacroSensitivityHandler(client, mp)(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"symbol_or_inscode": "overall"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_asset_macro_sensitivity failed: err=%v res=%+v", err, res)
	}

	// 4. assess_systemic_risk
	res, err = AssessSystemicRiskHandler(client, mp)(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"lookback_days": 7}},
	})
	if err != nil || res.IsError {
		t.Fatalf("assess_systemic_risk failed: err=%v res=%+v", err, res)
	}
	var srEnv contract.Response[events.SystemicRiskReport]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &srEnv); err != nil {
		t.Fatalf("systemic risk unmarshal: %v", err)
	}
	if len(srEnv.Data.Axes) < 6 {
		t.Errorf("expected >=6 systemic axes, got %d", len(srEnv.Data.Axes))
	}

	// 5. screen_stocks (skip history calls for deterministic test)
	res, err = ScreenStocksHandler(client, mp)(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"preset_id":             "builtin_multifactor_descriptive",
			"top_n":                 5,
			"min_trade_value":       0,
			"enrich_limit":          0,
			"include_systemic_risk": true,
		}},
	})
	if err != nil || res.IsError {
		t.Fatalf("screen_stocks failed: err=%v res=%+v", err, res)
	}
	var scEnv contract.Response[screenStocksResponse]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &scEnv); err != nil {
		t.Fatalf("screener unmarshal: %v", err)
	}
	if scEnv.Data.Screening == nil || scEnv.Data.Screening.PassedCount != 2 {
		t.Errorf("expected 2 screened stocks, got %+v", scEnv.Data.Screening)
	}
	if scEnv.Data.SystemicRisk == nil {
		t.Errorf("expected systemic_risk preflight attached")
	}
}
