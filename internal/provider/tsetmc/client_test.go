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
