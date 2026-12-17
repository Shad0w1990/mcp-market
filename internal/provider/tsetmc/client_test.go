package tsetmc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// setupMockTSETMCServer creates an httptest server returning recorded fixtures.
func setupMockTSETMCServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/Index/GetIndexB1LastAll/SelectedIndexes/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureMarketOverviewJSON))
	})

	mux.HandleFunc("/api/Instrument/GetInstrumentSearch/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureInstrumentSearchJSON))
	})

	mux.HandleFunc("/api/Instrument/GetInstrumentInfo/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureInstrumentInfoJSON))
	})

	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceInfo/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureClosingPriceInfoJSON))
	})

	mux.HandleFunc("/api/BestLimits/35700344742885862", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureBestLimitsJSON))
	})

	mux.HandleFunc("/api/ClientType/GetClientType/35700344742885862/1/0", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureClientTypeJSON))
	})

	mux.HandleFunc("/api/ClosingPrice/GetClosingPriceDailyList/35700344742885862/30", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(FixtureDailyHistoryJSON))
	})

	return httptest.NewServer(mux)
}

func TestTSETMC_SearchSymbols_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.SearchSymbols(context.Background(), "فولاد")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.TotalFound != 2 {
		t.Errorf("expected 2 results, got %d", res.TotalFound)
	}
	if res.Results[0].Symbol != "کگل" {
		t.Errorf("expected normalized symbol 'کگل', got '%s'", res.Results[0].Symbol)
	}
	if res.Meta.IsCached {
		t.Errorf("expected fresh data on first fetch")
	}

	// Test cache hit
	cachedRes, err := client.SearchSymbols(context.Background(), "فولاد")
	if err != nil {
		t.Fatalf("unexpected error on cached call: %v", err)
	}
	if !cachedRes.Meta.IsCached {
		t.Errorf("expected cached data on second fetch")
	}
}

func TestTSETMC_GetMarketOverview_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetMarketOverview(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.OverallIndex == nil || *res.OverallIndex != 2165219.0 {
		t.Errorf("expected overall index 2165219.0, got %v", res.OverallIndex)
	}
	if len(res.Indices) != 3 {
		t.Errorf("expected 3 indices, got %d", len(res.Indices))
	}
}

func TestTSETMC_GetSymbolInfo_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetSymbolInfo(context.Background(), "35700344742885862")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Identity.Symbol != "کگل" {
		t.Errorf("expected symbol 'کگل', got '%s'", res.Identity.Symbol)
	}
	if res.MarketParameters.BaseVolume != 1 {
		t.Errorf("expected base volume 1, got %d", res.MarketParameters.BaseVolume)
	}
	if res.MarketParameters.PermittedMinPrice == nil || *res.MarketParameters.PermittedMinPrice != 3240.0 {
		t.Errorf("expected permitted min 3240, got %v", res.MarketParameters.PermittedMinPrice)
	}
	if res.MarketParameters.PermittedMaxPrice == nil || *res.MarketParameters.PermittedMaxPrice != 3420.0 {
		t.Errorf("expected permitted max 3420, got %v", res.MarketParameters.PermittedMaxPrice)
	}
}

func TestTSETMC_GetSymbolPrice_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetSymbolPrice(context.Background(), "35700344742885862")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.ClosingPrice != 3300.0 {
		t.Errorf("expected closing price 3300, got %v", res.ClosingPrice)
	}
	if res.LastTradePrice != 3240.0 {
		t.Errorf("expected last trade price 3240, got %v", res.LastTradePrice)
	}
	if res.SymbolState != "مجاز" {
		t.Errorf("expected state 'مجاز', got '%s'", res.SymbolState)
	}
}

func TestTSETMC_GetSymbolOrderBook_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetSymbolOrderBook(context.Background(), "35700344742885862")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res.Bids) != 2 {
		t.Fatalf("expected 2 bid levels in fixture, got %d", len(res.Bids))
	}
	if res.Bids[0].Price != 3240.0 {
		t.Errorf("expected bid level 1 price 3240, got %v", res.Bids[0].Price)
	}
	if res.Asks[0].Price != 3280.0 {
		t.Errorf("expected ask level 1 price 3280, got %v", res.Asks[0].Price)
	}
}

func TestTSETMC_GetSymbolClientType_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetSymbolClientType(context.Background(), "35700344742885862")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Individual.BuyVolume != 587935669.0 {
		t.Errorf("expected individual buy volume 587935669, got %v", res.Individual.BuyVolume)
	}
	if res.Individual.SellVolume != 767266590.0 {
		t.Errorf("expected individual sell volume 767266590, got %v", res.Individual.SellVolume)
	}
	if res.BuyerPowerRatio == nil {
		t.Fatalf("expected buyer power ratio to be calculated")
	}
}

func TestTSETMC_GetSymbolHistory_Offline(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	res, err := client.GetSymbolHistory(context.Background(), "35700344742885862", 30)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.ReturnedRecords != 2 {
		t.Errorf("expected 2 records, got %d", res.ReturnedRecords)
	}
	if res.Records[0].DateGregorian != "2026-10-11" {
		t.Errorf("expected date 2026-10-11, got '%s'", res.Records[0].DateGregorian)
	}
}

func TestTSETMC_ErrorHandling_NotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	client := NewClient(opts)

	_, err := client.GetSymbolInfo(context.Background(), "99999999999999999")
	if err == nil {
		t.Fatalf("expected error on 404, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' error, got %v", err)
	}
}

// TestTSETMC_LiveOptional tests actual endpoints against cdn.tsetmc.com if TSETMC_LIVE_TEST=1.
func TestTSETMC_LiveOptional(t *testing.T) {
	if os.Getenv("TSETMC_LIVE_TEST") != "1" {
		t.Skip("Skipping live TSETMC test (set TSETMC_LIVE_TEST=1 to run)")
	}

	client := NewClient(DefaultClientOptions())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	overview, err := client.GetMarketOverview(ctx, 1)
	if err != nil {
		t.Fatalf("live market overview failed: %v", err)
	}
	t.Logf("Live Market: %s, Overall Index: %v, Indices Count: %d", overview.MarketName, overview.OverallIndex, len(overview.Indices))
}

func TestTSETMC_MarketWatchPlusAndClientTypeAll_Offline(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/StaticData/GetStaticData", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"staticData":[{"id":1,"code":1,"type":"IndustrialGroup","name":"زراعت و خدمات وابسته   "},{"id":27,"code":27,"type":"IndustrialGroup","name":"فلزات اساسي   "}]}`))
	})
	mux.HandleFunc("/tsev2/data/MarketWatchPlus.aspx", func(w http.ResponseWriter, r *http.Request) {
		// Unsorted orderbook levels (level 2 before level 1) to verify level sorting
		payload := "123@456@" +
			"46348559193224090,IRO1FOLD0001,فولاد,فولاد مباركه اصفهان,123000,5820,5960,5990,24944,1844796617,11004209622220,5810,5990,5820,693,1,62456,1,27,5990.00,5650.00,1935000000000,300,,,N1;" +
			"11111111111111111,IRO3ZERA0001,زراعت1,كشاورزي نمونه,123000,1000,1020,1030,500,1000000,1020000000,990,1040,1000,100,1,100,2,01,1050.00,950.00,50000000,303,,,Z1@" +
			"46348559193224090,2,2,13,5980,6040,1251027,75000;" +
			"46348559193224090,1,1,7,5990,6000,185358,10000@999"
		_, _ = w.Write([]byte(payload))
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeAll", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"clientTypeAllDto":[{"insCode":"46348559193224090","buy_I_Volume":1365955654,"buy_N_Volume":478840963,"buy_CountI":5382,"buy_CountN":45,"sell_I_Volume":1194853033,"sell_N_Volume":649943584,"sell_CountI":4465,"sell_CountN":57}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.OldBaseURL = srv.URL
	client := NewClient(opts)

	mw, err := client.GetMarketWatch(context.Background())
	if err != nil {
		t.Fatalf("GetMarketWatch failed: %v", err)
	}
	if len(mw.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(mw.Items))
	}
	foolad := mw.Items[0]
	if foolad.SectorName != "فلزات اساسی" {
		t.Errorf("expected normalized sector 'فلزات اساسی', got %q", foolad.SectorName)
	}
	if len(foolad.Bids) != 2 || foolad.Bids[0].Level != 1 || foolad.Bids[0].Price != 5990 {
		t.Errorf("expected sorted bids with level 1 first, got %+v", foolad.Bids)
	}
	if foolad.PE <= 8.0 || foolad.PE >= 9.0 {
		t.Errorf("expected PE ~8.64, got %.2f", foolad.PE)
	}
	if mw.Items[1].SectorName != "زراعت و خدمات وابسته" {
		t.Errorf("expected padded sector '01' to resolve, got %q", mw.Items[1].SectorName)
	}

	ctMap, err := client.GetClientTypeAll(context.Background())
	if err != nil {
		t.Fatalf("GetClientTypeAll failed: %v", err)
	}
	if ctMap["46348559193224090"].BuyCountI != 5382 {
		t.Errorf("expected BuyCountI 5382, got %d", ctMap["46348559193224090"].BuyCountI)
	}
}

func TestTSETMC_MarketWatchFallbackToJSON_Offline(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/StaticData/GetStaticData", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"staticData":[{"id":44,"code":44,"type":"IndustrialGroup","name":"محصولات شيميايي"}]}`))
	})
	mux.HandleFunc("/tsev2/data/MarketWatchPlus.aspx", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusBadGateway)
	})
	mux.HandleFunc("/api/ClosingPrice/GetMarketWatch", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"marketwatch":[{"insCode":"59182746281928471","insID":"IRO1NURI0001","lva":"نوري","lvc":"پتروشيمي نوري","eps":4623,"pe":"11.4","pmd":52600,"pmo":52800,"qtj":76051580,"pdv":52700,"ztt":5000,"qtc":4011820832750,"bv":1,"pmn":51000,"pmx":53000,"py":51500,"pf":51800,"pcl":52500,"yVal":300,"flow":1,"cGrValCot":"N2","csv":"44 ","pMax":53040,"pMin":49960,"ztd":9000000000,"hEven":123001,"blDs":[]}]}`))
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeAll", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	})
	mux.HandleFunc("/tsev2/data/ClientTypeAll.aspx", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`59182746281928471,1000,10,50000000,1000000,1200,5,30000000,21000000`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.OldBaseURL = srv.URL
	opts.RateLimitRPS = 100
	client := NewClient(opts)

	mw, err := client.GetMarketWatch(context.Background())
	if err != nil {
		t.Fatalf("expected fallback GetMarketWatch to succeed: %v", err)
	}
	if len(mw.Items) != 1 || mw.Items[0].Symbol != "نوری" || mw.Items[0].SectorName != "محصولات شیمیایی" {
		t.Fatalf("unexpected fallback item: %+v", mw.Items)
	}

	ctMap, err := client.GetClientTypeAll(context.Background())
	if err != nil {
		t.Fatalf("expected fallback ClientTypeAll to succeed: %v", err)
	}
	if ctMap["59182746281928471"].BuyIVolume != 50000000 {
		t.Errorf("expected BuyIVolume 50000000, got %d", ctMap["59182746281928471"].BuyIVolume)
	}
}

func TestTSETMC_PurgeExpired(t *testing.T) {
	srv := setupMockTSETMCServer()
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.SearchTTL = 10 * time.Millisecond
	opts.RateLimitRPS = 100
	client := NewClient(opts)

	if _, err := client.SearchSymbols(context.Background(), "فولاد"); err != nil {
		t.Fatalf("SearchSymbols failed: %v", err)
	}

	time.Sleep(20 * time.Millisecond)
	if purged := client.PurgeExpired(); purged < 1 {
		t.Fatalf("expected at least 1 purged entry, got %d", purged)
	}
}

func TestGetClientTypeHistory_PrimaryAndReserve(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ClientType/GetClientTypeHistory/111", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"clientType":[{"recDate":20261215,"buy_I_Volume":400000,"buy_N_Volume":100000,"buy_I_Count":200,"buy_N_Count":5,"sell_I_Volume":300000,"sell_N_Volume":200000,"sell_I_Count":150,"sell_N_Count":10}]}`))
	})
	mux.HandleFunc("/api/ClientType/GetClientTypeHistory/222", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "cdn down", http.StatusBadGateway)
	})
	mux.HandleFunc("/tsev2/data/clienttype.aspx", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("i") == "222" {
			_, _ = w.Write([]byte("20261214,310,6,210,8,550000,150000,450000,250000"))
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opts := DefaultClientOptions()
	opts.BaseURL = srv.URL
	opts.OldBaseURL = srv.URL
	opts.RateLimitRPS = 100
	cli := NewClient(opts)

	primary, err := cli.GetClientTypeHistory(context.Background(), "111")
	if err != nil {
		t.Fatalf("primary GetClientTypeHistory failed: %v", err)
	}
	if primary["2026-12-15"].BuyIVolume != 400000 || primary["2026-12-15"].BuyCountI != 200 {
		t.Errorf("unexpected primary row: %+v", primary["2026-12-15"])
	}

	reserve, err := cli.GetClientTypeHistory(context.Background(), "222")
	if err != nil {
		t.Fatalf("reserve GetClientTypeHistory failed: %v", err)
	}
	if reserve["2026-12-14"].BuyIVolume != 550000 || reserve["2026-12-14"].SellNVolume != 250000 {
		t.Errorf("unexpected reserve row: %+v", reserve["2026-12-14"])
	}
}
