package macro

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMemoryProvider_GetSnapshot(t *testing.T) {
	p := NewMemoryProvider()
	ctx := context.Background()

	snapshot, err := p.GetSnapshot(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(snapshot.Indicators) < 8 {
		t.Errorf("expected at least 8 macro indicators, got %d", len(snapshot.Indicators))
	}

	if len(snapshot.CandidateFeatureKeys) < 8 {
		t.Errorf("expected candidate feature keys, got %d", len(snapshot.CandidateFeatureKeys))
	}

	if snapshot.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer to be non-empty")
	}

	foundUSD := false
	for _, ind := range snapshot.Indicators {
		if ind.ID == "USD_FREE" {
			foundUSD = true
			if ind.Value <= 0 {
				t.Errorf("expected USD_FREE value > 0, got %f", ind.Value)
			}
			if ind.Source == "" {
				t.Errorf("expected USD_FREE source to be documented")
			}
			if !ind.IsAvailable {
				t.Errorf("expected USD_FREE to be available")
			}
		}
	}
	if !foundUSD {
		t.Errorf("expected USD_FREE indicator in snapshot")
	}
}

func TestMemoryProvider_GetHistory(t *testing.T) {
	p := NewMemoryProvider()
	ctx := context.Background()

	// 1. Success case
	series, err := p.GetHistory(ctx, "BRENT_OIL", 10)
	if err != nil {
		t.Fatalf("GetHistory failed: %v", err)
	}
	if series.IndicatorID != "BRENT_OIL" {
		t.Errorf("expected BRENT_OIL, got %s", series.IndicatorID)
	}
	if len(series.Points) != 10 {
		t.Errorf("expected 10 points due to limit, got %d", len(series.Points))
	}

	// 2. Not found case
	_, errNotFound := p.GetHistory(ctx, "NON_EXISTENT", 10)
	if errNotFound == nil {
		t.Errorf("expected error for non-existent indicator")
	}
}

func TestCalculateTradingSessionEffective(t *testing.T) {
	tehranLoc := time.FixedZone("Asia/Tehran", 3*3600+1800)

	// Morning at 10:00 -> SAME_DAY
	morning := time.Date(2026, 10, 12, 10, 0, 0, 0, tehranLoc)
	if res := CalculateTradingSessionEffective(morning, 12, 30); res != "SAME_DAY" {
		t.Errorf("expected SAME_DAY for 10:00, got %s", res)
	}

	// Afternoon at 15:00 -> NEXT_TRADING_SESSION
	afternoon := time.Date(2026, 10, 12, 15, 0, 0, 0, tehranLoc)
	if res := CalculateTradingSessionEffective(afternoon, 12, 30); res != "NEXT_TRADING_SESSION" {
		t.Errorf("expected NEXT_TRADING_SESSION for 15:00, got %s", res)
	}
}

func TestLiveProvider_PrimaryAndHistory(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tgju":
			_, _ = w.Write([]byte(`{
				"current": {
					"price_dollar_rl": {"p": "825,000", "d": "5,000", "dp": "0.61"},
					"nima_buy_usd": {"p": "672,000", "d": "2,000", "dp": "0.30"},
					"sekeb": {"p": "715,000,000", "d": "3,000,000", "dp": "0.42"}
				}
			}`))
		case "/yahoo/BZ=F":
			_, _ = w.Write([]byte(`{
				"chart": {"result": [{
					"meta": {"regularMarketPrice": 74.50, "previousClose": 73.00, "regularMarketTime": 1760000000},
					"timestamp": [1759900000, 1760000000],
					"indicators": {"quote": [{"close": [73.00, 74.50]}]}
				}]}
			}`))
		case "/yahoo/GC=F":
			_, _ = w.Write([]byte(`{
				"chart": {"result": [{
					"meta": {"regularMarketPrice": 2720.40, "previousClose": 2700.00, "regularMarketTime": 1760000000},
					"timestamp": [1759900000, 1760000000],
					"indicators": {"quote": [{"close": [2700.00, 2720.40]}]}
				}]}
			}`))
		case "/yahoo/HG=F":
			// 4.50 USD/lb -> ~9920.80 USD/ton
			_, _ = w.Write([]byte(`{
				"chart": {"result": [{
					"meta": {"regularMarketPrice": 4.50, "previousClose": 4.40, "regularMarketTime": 1760000000},
					"timestamp": [1759900000, 1760000000],
					"indicators": {"quote": [{"close": [4.40, 4.50]}]}
				}]}
			}`))
		case "/wb":
			_, _ = w.Write([]byte(`[{"page":1},[{"date":"2024","value":35.8},{"date":"2023","value":40.7}]]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ep := LiveEndpoints{
		TGJUURLs:        []string{srv.URL + "/tgju"},
		YahooChartURLs:  []string{srv.URL + "/yahoo/%s"},
		WorldBankCPIURL: srv.URL + "/wb",
	}
	lp := NewLiveProvider(srv.Client(), &ep)

	snap, err := lp.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("GetSnapshot failed: %v", err)
	}
	byID := make(map[string]MacroIndicator)
	for _, ind := range snap.Indicators {
		byID[ind.ID] = ind
	}
	if byID["USD_FREE"].Value != 825000 || byID["USD_FREE"].IsStale {
		t.Errorf("expected live USD_FREE=825000, got %+v", byID["USD_FREE"])
	}
	if byID["USD_NIMA"].Value != 672000 {
		t.Errorf("expected live USD_NIMA=672000, got %+v", byID["USD_NIMA"])
	}
	if byID["COIN_EMAMI"].Value != 715000000 {
		t.Errorf("expected live COIN_EMAMI=715000000, got %+v", byID["COIN_EMAMI"])
	}
	if byID["BRENT_OIL"].Value != 74.50 || byID["GOLD_OUNCE"].Value != 2720.40 {
		t.Errorf("expected live Yahoo brent/gold, got brent=%+v gold=%+v", byID["BRENT_OIL"], byID["GOLD_OUNCE"])
	}
	if byID["COPPER_LME"].Value < 9900 || byID["COPPER_LME"].Value > 9950 {
		t.Errorf("expected converted copper USD/ton ~9920.80, got %f", byID["COPPER_LME"].Value)
	}
	if byID["INFLATION_CPI"].Value != 35.8 {
		t.Errorf("expected World Bank CPI 35.8, got %f", byID["INFLATION_CPI"].Value)
	}

	status := lp.LastSnapshotStatus()
	if status.LiveCount != 7 {
		t.Errorf("expected 7 live indicators, got %d (fallback=%v)", status.LiveCount, status.FallbackIDs)
	}

	hist, err := lp.GetHistory(context.Background(), "BRENT_OIL", 10)
	if err != nil || len(hist.Points) != 2 || hist.Points[1].Value != 74.50 {
		t.Errorf("expected live Brent history, got err=%v pts=%+v", err, hist)
	}
}

func TestLiveProvider_ReserveFailover(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tgju-fail" || strings.HasPrefix(r.URL.Path, "/yahoo-fail") || r.URL.Path == "/wb-fail":
			http.Error(w, "upstream down", http.StatusBadGateway)
		case r.URL.Path == "/tabloo/latest.json":
			_, _ = w.Write([]byte(`[
				{"symbol":"USD_IRR_FREE","currency":"IRT","price":83000,"change_pct":1.2,"timestamp":"2026-12-17T10:00:00Z"},
				{"symbol":"COIN_EMAMI_IRR","currency":"IRR","price":720000000,"change_pct":0.5,"timestamp":"2026-12-17T10:00:00Z"}
			]`))
		case r.URL.Path == "/opener":
			_, _ = w.Write([]byte(`{"result":"success","rates":{"IRR":420000}}`))
		case r.URL.Path == "/stooq/cb.f":
			_, _ = w.Write([]byte("Symbol,Date,Time,Open,High,Low,Close,Volume\ncb.f,2026-12-17,12:00:00,75.00,76.00,74.50,75.80,1000\n"))
		case r.URL.Path == "/stooq/xauusd":
			http.Error(w, "stooq gold down", http.StatusServiceUnavailable)
		case r.URL.Path == "/stooq/hg.f":
			_, _ = w.Write([]byte("Symbol,Date,Time,Open,High,Low,Close,Volume\nhg.f,2026-12-17,12:00:00,4.30,4.40,4.25,4.35,500\n"))
		case r.URL.Path == "/gold-api":
			_, _ = w.Write([]byte(`{"price":2688.50}`))
		case r.URL.Path == "/imf":
			_, _ = w.Write([]byte(`{"values":{"PCPIPCH":{"IRN":{"2024":34.2,"2025":31.5}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ep := LiveEndpoints{
		TGJUURLs:        []string{srv.URL + "/tgju-fail"},
		TablooLatestURL: srv.URL + "/tabloo/latest.json",
		OpenERAPIURL:    srv.URL + "/opener",
		YahooChartURLs:  []string{srv.URL + "/yahoo-fail/%s"},
		StooqQuoteURL:   srv.URL + "/stooq/%s",
		GoldAPIURL:      srv.URL + "/gold-api",
		WorldBankCPIURL: srv.URL + "/wb-fail",
		IMFCPIURL:       srv.URL + "/imf",
	}
	lp := NewLiveProvider(srv.Client(), &ep)

	snap, err := lp.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("GetSnapshot reserve failed: %v", err)
	}
	byID := make(map[string]MacroIndicator)
	for _, ind := range snap.Indicators {
		byID[ind.ID] = ind
	}
	// Tabloo IRT -> IRR (*10)
	if byID["USD_FREE"].Value != 830000 {
		t.Errorf("expected Tabloo reserve USD_FREE=830000 IRR, got %f", byID["USD_FREE"].Value)
	}
	if byID["USD_NIMA"].Value != 420000 {
		t.Errorf("expected OpenER reserve USD_NIMA=420000, got %f", byID["USD_NIMA"].Value)
	}
	if byID["BRENT_OIL"].Value != 75.80 {
		t.Errorf("expected Stooq reserve BRENT_OIL=75.80, got %f", byID["BRENT_OIL"].Value)
	}
	if byID["GOLD_OUNCE"].Value != 2688.50 {
		t.Errorf("expected Gold-API reserve GOLD_OUNCE=2688.50, got %f", byID["GOLD_OUNCE"].Value)
	}
	if byID["INFLATION_CPI"].Value != 31.5 {
		t.Errorf("expected IMF reserve CPI=31.5, got %f", byID["INFLATION_CPI"].Value)
	}
	if !byID["INTERBANK_RATE"].IsStale {
		t.Errorf("expected INTERBANK_RATE baseline fallback to be marked stale")
	}
}
