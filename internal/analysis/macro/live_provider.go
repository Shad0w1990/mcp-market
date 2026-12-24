package macro

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LiveEndpoints configures primary and reserve (fallback) public endpoints for macro data.
type LiveEndpoints struct {
	TGJUURLs            []string
	TablooLatestURL     string
	TablooHistoryBase   string
	PriceToDayBaseURL   string
	OpenERAPIURL        string
	YahooChartURLs      []string
	StooqQuoteURL       string
	StooqHistoryURL     string
	GoldAPIURL          string
	GoldPriceOrgURL     string
	WorldBankCPIURL     string
	IMFCPIURL           string
}

// DefaultLiveEndpoints returns vetted public endpoints ordered by priority with reserves.
func DefaultLiveEndpoints() LiveEndpoints {
	return LiveEndpoints{
		TGJUURLs: []string{
			"https://call1.tgju.org/ajax.json",
			"https://call2.tgju.org/ajax.json",
			"https://call.tgju.org/ajax.json",
		},
		TablooLatestURL:   "https://raw.githubusercontent.com/hidevs/tabloo/main/data/latest.json",
		TablooHistoryBase: "https://raw.githubusercontent.com/hidevs/tabloo/main/data/history",
		PriceToDayBaseURL: "https://api.priceto.day/v1/latest/irr",
		OpenERAPIURL:      "https://open.er-api.com/v6/latest/USD",
		YahooChartURLs: []string{
			"https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=1d&range=1mo",
			"https://query2.finance.yahoo.com/v8/finance/chart/%s?interval=1d&range=1mo",
		},
		StooqQuoteURL:   "https://stooq.com/q/l/?s=%s&f=sd2t2ohlcv&h&e=csv",
		StooqHistoryURL: "https://stooq.com/q/d/l/?s=%s&i=d",
		GoldAPIURL:      "https://api.gold-api.com/price/XAU",
		GoldPriceOrgURL: "https://data-asg.goldprice.org/dbXRates/USD",
		WorldBankCPIURL: "https://api.worldbank.org/v2/country/IRN/indicator/FP.CPI.TOTL.ZG?format=json&per_page=10",
		IMFCPIURL:       "https://www.imf.org/external/datamapper/api/v1/PCPIPCH/IRN",
	}
}

var canonicalIndicatorOrder = []string{
	"USD_FREE",
	"USD_NIMA",
	"BRENT_OIL",
	"GOLD_OUNCE",
	"COIN_EMAMI",
	"COPPER_LME",
	"UREA_GLOBAL",
	"INTERBANK_RATE",
	"INFLATION_CPI",
}

// LiveProvider fetches real-time and historical macro indicators using primary + reserve APIs,
// falling back gracefully to an offline baseline per indicator when all live endpoints fail.
type LiveProvider struct {
	endpoints  LiveEndpoints
	httpClient *http.Client
	baseline   *MemoryProvider
	cacheTTL   time.Duration

	mu           sync.RWMutex
	cachedSnap   *MacroSnapshot
	cachedHist   map[string][]MacroSeriesPoint
	cachedAt     time.Time
	liveIDs      map[string]bool
	activeSource []string
}

// NewLiveProvider creates a live macro provider with primary and reserve endpoints.
func NewLiveProvider(httpClient *http.Client, endpoints *LiveEndpoints) *LiveProvider {
	ep := DefaultLiveEndpoints()
	if endpoints != nil {
		ep = *endpoints
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 8 * time.Second}
	}
	return &LiveProvider{
		endpoints:  ep,
		httpClient: httpClient,
		baseline:   NewMemoryProvider(),
		cacheTTL:   5 * time.Minute,
		cachedHist: make(map[string][]MacroSeriesPoint),
		liveIDs:    make(map[string]bool),
	}
}

// SnapshotStatus summarizes how many indicators came from live APIs vs offline baseline.
type SnapshotStatus struct {
	LiveCount     int
	FallbackIDs   []string
	ActiveSources []string
}

// LastSnapshotStatus returns live/fallback breakdown from the most recent snapshot fetch.
func (p *LiveProvider) LastSnapshotStatus() SnapshotStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var fallback []string
	liveCount := 0
	for _, id := range canonicalIndicatorOrder {
		if p.liveIDs[id] {
			liveCount++
		} else {
			fallback = append(fallback, id)
		}
	}
	sources := append([]string(nil), p.activeSource...)
	return SnapshotStatus{
		LiveCount:     liveCount,
		FallbackIDs:   fallback,
		ActiveSources: sources,
	}
}

// GetSnapshot returns the current macro snapshot, fetching from primary and reserve APIs if cache expired.
func (p *LiveProvider) GetSnapshot(ctx context.Context) (*MacroSnapshot, error) {
	p.mu.RLock()
	if p.cachedSnap != nil && time.Since(p.cachedAt) < p.cacheTTL {
		snap := cloneSnapshot(p.cachedSnap)
		p.mu.RUnlock()
		return snap, nil
	}
	p.mu.RUnlock()

	baseSnap, err := p.baseline.GetSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[string]MacroIndicator, len(baseSnap.Indicators))
	for _, ind := range baseSnap.Indicators {
		ind.IsStale = true
		ind.Source = ind.Source + " (پشتیبان آفلاین)"
		byID[ind.ID] = ind
	}

	liveIDs := make(map[string]bool)
	histories := make(map[string][]MacroSeriesPoint)
	sourceSet := make(map[string]bool)

	var (
		tgjuItems    map[string]tgjuItem
		tablooItems  map[string]tablooItem
		pricetoUSD   *pricetoLatest
		pricetoCoin  *pricetoLatest
		openERIRR    float64
		yahooResults = make(map[string]*seriesUpdate)
		stooqResults = make(map[string]*seriesUpdate)
		goldSpot     *spotUpdate
		cpiUpdate    *seriesUpdate
		mu           sync.Mutex
		wg           sync.WaitGroup
	)

	// 1. Iranian FX / Gold / Coin (Primary: TGJU mirrors, Reserve 1: Tabloo, Reserve 2: PriceToDay, Reserve 3: OpenER)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if items, src := p.fetchTGJU(ctx); len(items) > 0 {
			mu.Lock()
			tgjuItems = items
			sourceSet[src] = true
			mu.Unlock()
			return
		}
		if items, err := p.fetchTablooLatest(ctx); err == nil && len(items) > 0 {
			mu.Lock()
			tablooItems = items
			sourceSet["tabloo"] = true
			mu.Unlock()
			return
		}
		if usd, err := p.fetchPriceToDay(ctx, "usd"); err == nil && usd.Price > 0 {
			mu.Lock()
			pricetoUSD = usd
			sourceSet["priceto.day"] = true
			mu.Unlock()
		}
		if coin, err := p.fetchPriceToDay(ctx, "coin-emami"); err == nil && coin.Price > 0 {
			mu.Lock()
			pricetoCoin = coin
			sourceSet["priceto.day"] = true
			mu.Unlock()
		}
	}()

	// Official/ER fallback for USD_NIMA when TGJU lacks NIMA/SANA
	wg.Add(1)
	go func() {
		defer wg.Done()
		if irr, err := p.fetchOpenERIRR(ctx); err == nil && irr > 0 {
			mu.Lock()
			openERIRR = irr
			mu.Unlock()
		}
	}()

	// 2. Global Commodities: Brent Oil (BZ=F), Gold Ounce (GC=F), Copper (HG=F)
	commoditySpecs := []struct {
		id         string
		yahooSym   string
		stooqSym   string
		multiplier float64
	}{
		{id: "BRENT_OIL", yahooSym: "BZ=F", stooqSym: "cb.f", multiplier: 1.0},
		{id: "GOLD_OUNCE", yahooSym: "GC=F", stooqSym: "xauusd", multiplier: 1.0},
		{id: "COPPER_LME", yahooSym: "HG=F", stooqSym: "hg.f", multiplier: 2204.62262}, // USD/lb -> USD/metric ton
	}

	for _, spec := range commoditySpecs {
		spec := spec
		wg.Add(1)
		go func() {
			defer wg.Done()
			if upd, err := p.fetchYahooChart(ctx, spec.yahooSym, spec.multiplier); err == nil && upd != nil {
				mu.Lock()
				yahooResults[spec.id] = upd
				sourceSet["yahoo_finance"] = true
				mu.Unlock()
				return
			}
			if upd, err := p.fetchStooq(ctx, spec.stooqSym, spec.multiplier); err == nil && upd != nil {
				mu.Lock()
				stooqResults[spec.id] = upd
				sourceSet["stooq"] = true
				mu.Unlock()
				return
			}
			if spec.id == "GOLD_OUNCE" {
				if g, err := p.fetchGoldFallback(ctx); err == nil && g != nil {
					mu.Lock()
					goldSpot = g
					sourceSet[g.sourceKey] = true
					mu.Unlock()
				}
			}
		}()
	}

	// 3. Iran CPI Inflation (Primary: World Bank, Reserve: IMF DataMapper)
	wg.Add(1)
	go func() {
		defer wg.Done()
		if upd, err := p.fetchWorldBankCPI(ctx); err == nil && upd != nil {
			mu.Lock()
			cpiUpdate = upd
			sourceSet["worldbank"] = true
			mu.Unlock()
			return
		}
		if upd, err := p.fetchIMFCPI(ctx); err == nil && upd != nil {
			mu.Lock()
			cpiUpdate = upd
			sourceSet["imf"] = true
			mu.Unlock()
		}
	}()

	wg.Wait()

	// Apply Iranian FX/Coin updates (TGJU -> Tabloo -> PriceToDay -> OpenER)
	if len(tgjuItems) > 0 {
		if applyTGJUItem(byID, "USD_FREE", tgjuItems, []string{"price_dollar_rl"}, 1.0, "TGJU (call.tgju.org)") {
			liveIDs["USD_FREE"] = true
		}
		if applyTGJUItem(byID, "USD_NIMA", tgjuItems, []string{"nima_buy_usd", "sana_buy_usd", "sana_sell_usd"}, 1.0, "TGJU / سنا-نیما") {
			liveIDs["USD_NIMA"] = true
		}
		if applyTGJUItem(byID, "COIN_EMAMI", tgjuItems, []string{"sekeb"}, 1.0, "TGJU (سکه امامی)") {
			liveIDs["COIN_EMAMI"] = true
		}
	}
	if !liveIDs["USD_FREE"] && len(tablooItems) > 0 {
		if applyTablooItem(byID, "USD_FREE", tablooItems, []string{"USD_IRR_FREE", "USD_FREE", "USD"}, "Tabloo (TGJU Mirror)") {
			liveIDs["USD_FREE"] = true
		}
	}
	if !liveIDs["COIN_EMAMI"] && len(tablooItems) > 0 {
		if applyTablooItem(byID, "COIN_EMAMI", tablooItems, []string{"COIN_EMAMI_IRR", "COIN_EMAMI", "SEKE_EMAMI"}, "Tabloo (TGJU Mirror)") {
			liveIDs["COIN_EMAMI"] = true
		}
	}
	if !liveIDs["USD_FREE"] && pricetoUSD != nil && pricetoUSD.Price > 0 {
		applySimpleSpot(byID, "USD_FREE", pricetoUSD.Price, pricetoUSD.Time, "PriceToDay API")
		liveIDs["USD_FREE"] = true
	}
	if !liveIDs["COIN_EMAMI"] && pricetoCoin != nil && pricetoCoin.Price > 0 {
		applySimpleSpot(byID, "COIN_EMAMI", pricetoCoin.Price, pricetoCoin.Time, "PriceToDay API")
		liveIDs["COIN_EMAMI"] = true
	}
	if !liveIDs["USD_NIMA"] && openERIRR > 0 {
		applySimpleSpot(byID, "USD_NIMA", openERIRR, time.Now().UTC(), "Open ER-API (Official IRR Peg)")
		liveIDs["USD_NIMA"] = true
		sourceSet["open_er_api"] = true
	}

	// Apply Global Commodities (Yahoo -> Stooq -> GoldAPI/GoldPriceOrg -> TGJU reserve)
	for _, spec := range commoditySpecs {
		id := spec.id
		if upd, ok := yahooResults[id]; ok {
			applySeriesUpdate(byID, histories, id, upd)
			liveIDs[id] = true
			continue
		}
		if upd, ok := stooqResults[id]; ok {
			applySeriesUpdate(byID, histories, id, upd)
			liveIDs[id] = true
			continue
		}
		if id == "GOLD_OUNCE" && goldSpot != nil {
			applySimpleSpot(byID, id, goldSpot.value, goldSpot.ts, goldSpot.sourceLabel)
			liveIDs[id] = true
			continue
		}
		if len(tgjuItems) > 0 {
			switch id {
			case "GOLD_OUNCE":
				if applyTGJUItem(byID, id, tgjuItems, []string{"ons"}, 1.0, "TGJU Reserve (ons)") {
					liveIDs[id] = true
				}
			case "BRENT_OIL":
				if applyTGJUItem(byID, id, tgjuItems, []string{"oil_brent", "oil"}, 1.0, "TGJU Reserve (oil_brent)") {
					liveIDs[id] = true
				}
			case "COPPER_LME":
				if applyTGJUItem(byID, id, tgjuItems, []string{"copper"}, 1.0, "TGJU Reserve (copper)") {
					liveIDs[id] = true
				}
			}
		}
	}

	// Apply Inflation CPI
	if cpiUpdate != nil {
		applySeriesUpdate(byID, histories, "INFLATION_CPI", cpiUpdate)
		liveIDs["INFLATION_CPI"] = true
	}

	// Apply user-verified local manual overrides only when live data is absent.
	if ovStore, ovErr := SharedOverrideStore(); ovErr == nil {
		for id, ov := range ovStore.Snapshot() {
			if liveIDs[id] {
				continue
			}
			ind, exists := byID[id]
			if !exists {
				continue
			}
			ind.Value = math.Round(ov.Value*100) / 100
			if ov.PreviousValue > 0 {
				ind.PreviousValue = math.Round(ov.PreviousValue*100) / 100
				ind.ChangePct = math.Round(((ind.Value-ind.PreviousValue)/ind.PreviousValue)*10000) / 100
			} else {
				ind.ChangePct = 0
			}
			if ov.Unit != "" {
				ind.Unit = ov.Unit
			}
			ind.PublishedAt = ov.PublishedAt
			ind.TradingSessionEffective = CalculateTradingSessionEffective(ov.PublishedAt, 12, 30)
			src := ov.SourceName
			if src == "" {
				src = ov.SourceURL
			}
			ind.Source = src + " (ثبت دستی)"
			ind.IsAvailable = true
			ind.IsStale = false
			ind.IsManual = true
			if ov.Note != "" {
				ind.Notes = ov.Note
			}
			byID[id] = ind
			sourceSet["manual_override"] = true
		}
	}

	ordered := make([]MacroIndicator, 0, len(canonicalIndicatorOrder))
	keys := make([]string, 0, len(canonicalIndicatorOrder))
	for _, id := range canonicalIndicatorOrder {
		if ind, ok := byID[id]; ok {
			ordered = append(ordered, ind)
			if ind.FeatureCandidateKey != "" {
				keys = append(keys, ind.FeatureCandidateKey)
			}
		}
	}

	sources := make([]string, 0, len(sourceSet))
	for s := range sourceSet {
		sources = append(sources, s)
	}
	sort.Strings(sources)

	snap := &MacroSnapshot{
		AsOf:                 time.Now(),
		Indicators:           ordered,
		CandidateFeatureKeys: keys,
		StatutoryDisclaimer:  StatutoryMacroDisclaimer,
	}

	p.mu.Lock()
	p.cachedSnap = cloneSnapshot(snap)
	p.cachedHist = histories
	p.cachedAt = time.Now()
	p.liveIDs = liveIDs
	p.activeSource = sources
	p.mu.Unlock()

	return snap, nil
}

// GetHistory returns real historical series when available (Yahoo, Tabloo, WorldBank, IMF),
// or falls back to baseline history if live history is unavailable.
func (p *LiveProvider) GetHistory(ctx context.Context, indicatorID string, limit int) (*MacroSeries, error) {
	if _, err := p.GetSnapshot(ctx); err != nil {
		return nil, err
	}

	p.mu.RLock()
	pts, hasLive := p.cachedHist[indicatorID]
	var matchedInd *MacroIndicator
	if p.cachedSnap != nil {
		for i := range p.cachedSnap.Indicators {
			if p.cachedSnap.Indicators[i].ID == indicatorID {
				cp := p.cachedSnap.Indicators[i]
				matchedInd = &cp
				break
			}
		}
	}
	p.mu.RUnlock()

	if matchedInd == nil {
		return nil, fmt.Errorf("شاخص کلان با شناسه %s یافت نشد", indicatorID)
	}

	// Lazy-fetch Tabloo or Stooq history for FX/Coin if not yet in cache
	if !hasLive && (indicatorID == "USD_FREE" || indicatorID == "COIN_EMAMI") {
		sym := "USD_IRR_FREE"
		if indicatorID == "COIN_EMAMI" {
			sym = "COIN_EMAMI_IRR"
		}
		if fetched, err := p.fetchTablooHistory(ctx, sym); err == nil && len(fetched) > 0 {
			pts = fetched
			hasLive = true
			p.mu.Lock()
			p.cachedHist[indicatorID] = pts
			p.mu.Unlock()
		}
	}

	if hasLive && len(pts) > 0 {
		out := append([]MacroSeriesPoint(nil), pts...)
		if limit > 0 && len(out) > limit {
			out = out[len(out)-limit:]
		}
		return &MacroSeries{
			IndicatorID: matchedInd.ID,
			Name:        matchedInd.Name,
			Unit:        matchedInd.Unit,
			Source:      matchedInd.Source,
			IsSynthetic: false,
			Points:      out,
		}, nil
	}

	return p.baseline.GetHistory(ctx, indicatorID, limit)
}

// --- Internal source fetchers & parsers ---

type tgjuItem struct {
	P    string `json:"p"`
	D    string `json:"d"`
	DP   string `json:"dp"`
	DT   string `json:"dt"`
	Time string `json:"time"`
}

func (p *LiveProvider) fetchTGJU(ctx context.Context) (map[string]tgjuItem, string) {
	for i, u := range p.endpoints.TGJUURLs {
		if strings.TrimSpace(u) == "" {
			continue
		}
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		body, err := p.getJSONBytes(reqCtx, u)
		cancel()
		if err != nil {
			continue
		}
		var payload struct {
			Current map[string]tgjuItem `json:"current"`
		}
		if err := json.Unmarshal(body, &payload); err == nil && len(payload.Current) > 0 {
			if i == 0 {
				return payload.Current, "tgju_primary"
			}
			return payload.Current, fmt.Sprintf("tgju_reserve_%d", i)
		}
	}
	return nil, ""
}

type tablooItem struct {
	Symbol    string  `json:"symbol"`
	Currency  string  `json:"currency"`
	Price     float64 `json:"price"`
	ChangePct float64 `json:"change_pct"`
	Timestamp string  `json:"timestamp"`
}

func (p *LiveProvider) fetchTablooLatest(ctx context.Context) (map[string]tablooItem, error) {
	if strings.TrimSpace(p.endpoints.TablooLatestURL) == "" {
		return nil, fmt.Errorf("tabloo URL empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, p.endpoints.TablooLatestURL)
	if err != nil {
		return nil, err
	}
	out := make(map[string]tablooItem)
	var arr []tablooItem
	if err := json.Unmarshal(body, &arr); err == nil && len(arr) > 0 {
		for _, item := range arr {
			if item.Symbol != "" {
				out[item.Symbol] = item
			}
		}
		return out, nil
	}
	var objMap map[string]tablooItem
	if err := json.Unmarshal(body, &objMap); err == nil && len(objMap) > 0 {
		return objMap, nil
	}
	var wrapped struct {
		Data []tablooItem `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && len(wrapped.Data) > 0 {
		for _, item := range wrapped.Data {
			if item.Symbol != "" {
				out[item.Symbol] = item
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("unrecognized tabloo payload")
}

func (p *LiveProvider) fetchTablooHistory(ctx context.Context, symbol string) ([]MacroSeriesPoint, error) {
	base := strings.TrimRight(p.endpoints.TablooHistoryBase, "/")
	if base == "" {
		return nil, fmt.Errorf("tabloo history base empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, fmt.Sprintf("%s/%s.json", base, symbol))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Date      string  `json:"date"`
		Timestamp string  `json:"timestamp"`
		Close     float64 `json:"close"`
		Price     float64 `json:"price"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, err
	}
	var pts []MacroSeriesPoint
	var prev float64
	for _, r := range rows {
		val := r.Close
		if val <= 0 {
			val = r.Price
		}
		if val <= 0 {
			continue
		}
		dt := r.Date
		if dt == "" && len(r.Timestamp) >= 10 {
			dt = r.Timestamp[:10]
		}
		chg := 0.0
		if prev > 0 {
			chg = math.Round(((val-prev)/prev)*10000) / 100
		}
		pts = append(pts, MacroSeriesPoint{Date: dt, Value: val, ChangePct: chg})
		prev = val
	}
	return pts, nil
}

type pricetoLatest struct {
	Success bool      `json:"success"`
	Price   float64   `json:"price"`
	High    float64   `json:"high"`
	Low     float64   `json:"low"`
	Time    time.Time `json:"time"`
}

func (p *LiveProvider) fetchPriceToDay(ctx context.Context, slug string) (*pricetoLatest, error) {
	base := strings.TrimRight(p.endpoints.PriceToDayBaseURL, "/")
	if base == "" {
		return nil, fmt.Errorf("priceto.day URL empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, fmt.Sprintf("%s/%s", base, slug))
	if err != nil {
		return nil, err
	}
	var res pricetoLatest
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if !res.Success || res.Price <= 0 {
		return nil, fmt.Errorf("priceto.day returned empty price")
	}
	return &res, nil
}

func (p *LiveProvider) fetchOpenERIRR(ctx context.Context) (float64, error) {
	if strings.TrimSpace(p.endpoints.OpenERAPIURL) == "" {
		return 0, fmt.Errorf("open.er-api URL empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, p.endpoints.OpenERAPIURL)
	if err != nil {
		return 0, err
	}
	var payload struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, err
	}
	irr := payload.Rates["IRR"]
	if irr <= 0 {
		return 0, fmt.Errorf("IRR rate unavailable")
	}
	return irr, nil
}

type seriesUpdate struct {
	value       float64
	prevValue   float64
	changePct   float64
	publishedAt time.Time
	sourceLabel string
	points      []MacroSeriesPoint
}

type spotUpdate struct {
	value       float64
	ts          time.Time
	sourceKey   string
	sourceLabel string
}

func (p *LiveProvider) fetchYahooChart(ctx context.Context, symbol string, multiplier float64) (*seriesUpdate, error) {
	for i, tmpl := range p.endpoints.YahooChartURLs {
		if strings.TrimSpace(tmpl) == "" {
			continue
		}
		u := tmpl
		if strings.Contains(tmpl, "%s") {
			u = fmt.Sprintf(tmpl, symbol)
		}
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		body, err := p.getJSONBytes(reqCtx, u)
		cancel()
		if err != nil {
			continue
		}
		var payload struct {
			Chart struct {
				Result []struct {
					Meta struct {
						RegularMarketPrice float64 `json:"regularMarketPrice"`
						ChartPreviousClose float64 `json:"chartPreviousClose"`
						PreviousClose      float64 `json:"previousClose"`
						RegularMarketTime  int64   `json:"regularMarketTime"`
					} `json:"meta"`
					Timestamp  []int64 `json:"timestamp"`
					Indicators struct {
						Quote []struct {
							Close []*float64 `json:"close"`
						} `json:"quote"`
					} `json:"indicators"`
				} `json:"result"`
			} `json:"chart"`
		}
		if err := json.Unmarshal(body, &payload); err != nil || len(payload.Chart.Result) == 0 {
			continue
		}
		r := payload.Chart.Result[0]
		var pts []MacroSeriesPoint
		if len(r.Indicators.Quote) > 0 {
			closes := r.Indicators.Quote[0].Close
			var prevClose float64
			for idx, ts := range r.Timestamp {
				if idx >= len(closes) || closes[idx] == nil || *closes[idx] <= 0 {
					continue
				}
				val := math.Round((*closes[idx]*multiplier)*100) / 100
				chg := 0.0
				if prevClose > 0 {
					chg = math.Round(((val-prevClose)/prevClose)*10000) / 100
				}
				pts = append(pts, MacroSeriesPoint{
					Date:      time.Unix(ts, 0).UTC().Format("2006-01-02"),
					Value:     val,
					ChangePct: chg,
				})
				prevClose = val
			}
		}

		cur := r.Meta.RegularMarketPrice * multiplier
		if cur <= 0 && len(pts) > 0 {
			cur = pts[len(pts)-1].Value
		}
		if cur <= 0 {
			continue
		}
		prev := r.Meta.PreviousClose * multiplier
		if prev <= 0 {
			prev = r.Meta.ChartPreviousClose * multiplier
		}
		if prev <= 0 && len(pts) >= 2 {
			prev = pts[len(pts)-2].Value
		}
		chgPct := 0.0
		if prev > 0 {
			chgPct = math.Round(((cur-prev)/prev)*10000) / 100
		}
		pub := time.Now().UTC()
		if r.Meta.RegularMarketTime > 0 {
			pub = time.Unix(r.Meta.RegularMarketTime, 0).UTC()
		}
		src := fmt.Sprintf("Yahoo Finance (%s)", symbol)
		if i > 0 {
			src = fmt.Sprintf("Yahoo Finance Mirror %d (%s)", i, symbol)
		}
		return &seriesUpdate{
			value:       math.Round(cur*100) / 100,
			prevValue:   math.Round(prev*100) / 100,
			changePct:   chgPct,
			publishedAt: pub,
			sourceLabel: src,
			points:      pts,
		}, nil
	}
	return nil, fmt.Errorf("yahoo chart failed for %s", symbol)
}

func (p *LiveProvider) fetchStooq(ctx context.Context, symbol string, multiplier float64) (*seriesUpdate, error) {
	if strings.TrimSpace(p.endpoints.StooqQuoteURL) == "" {
		return nil, fmt.Errorf("stooq URL empty")
	}
	u := p.endpoints.StooqQuoteURL
	if strings.Contains(u, "%s") {
		u = fmt.Sprintf(u, symbol)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	body, err := p.getJSONBytes(reqCtx, u)
	cancel()
	if err != nil {
		return nil, err
	}
	recs, err := csv.NewReader(strings.NewReader(string(body))).ReadAll()
	if err != nil || len(recs) < 2 || len(recs[1]) < 7 {
		return nil, fmt.Errorf("invalid stooq csv")
	}
	closeVal, err := strconv.ParseFloat(strings.TrimSpace(recs[1][6]), 64)
	if err != nil || closeVal <= 0 {
		return nil, fmt.Errorf("stooq close unavailable")
	}
	openVal, _ := strconv.ParseFloat(strings.TrimSpace(recs[1][3]), 64)
	val := math.Round(closeVal*multiplier*100) / 100
	prev := math.Round(openVal*multiplier*100) / 100
	chgPct := 0.0
	if prev > 0 {
		chgPct = math.Round(((val-prev)/prev)*10000) / 100
	}
	return &seriesUpdate{
		value:       val,
		prevValue:   prev,
		changePct:   chgPct,
		publishedAt: time.Now().UTC(),
		sourceLabel: fmt.Sprintf("Stooq Reserve (%s)", symbol),
	}, nil
}

func (p *LiveProvider) fetchGoldFallback(ctx context.Context) (*spotUpdate, error) {
	if strings.TrimSpace(p.endpoints.GoldAPIURL) != "" {
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		body, err := p.getJSONBytes(reqCtx, p.endpoints.GoldAPIURL)
		cancel()
		if err == nil {
			var res struct {
				Price float64 `json:"price"`
			}
			if json.Unmarshal(body, &res) == nil && res.Price > 0 {
				return &spotUpdate{
					value:       math.Round(res.Price*100) / 100,
					ts:          time.Now().UTC(),
					sourceKey:   "gold_api",
					sourceLabel: "Gold-API Reserve (XAU)",
				}, nil
			}
		}
	}
	if strings.TrimSpace(p.endpoints.GoldPriceOrgURL) != "" {
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		body, err := p.getJSONBytes(reqCtx, p.endpoints.GoldPriceOrgURL)
		cancel()
		if err == nil {
			var res struct {
				Items []struct {
					XAUPrice float64 `json:"xauPrice"`
				} `json:"items"`
			}
			if json.Unmarshal(body, &res) == nil && len(res.Items) > 0 && res.Items[0].XAUPrice > 0 {
				return &spotUpdate{
					value:       math.Round(res.Items[0].XAUPrice*100) / 100,
					ts:          time.Now().UTC(),
					sourceKey:   "goldprice_org",
					sourceLabel: "GoldPrice.org Reserve (XAU)",
				}, nil
			}
		}
	}
	return nil, fmt.Errorf("gold reserves failed")
}

func (p *LiveProvider) fetchWorldBankCPI(ctx context.Context) (*seriesUpdate, error) {
	if strings.TrimSpace(p.endpoints.WorldBankCPIURL) == "" {
		return nil, fmt.Errorf("worldbank URL empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, p.endpoints.WorldBankCPIURL)
	if err != nil {
		return nil, err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil || len(raw) < 2 {
		return nil, fmt.Errorf("invalid worldbank envelope")
	}
	var rows []struct {
		Date  string   `json:"date"`
		Value *float64 `json:"value"`
	}
	if err := json.Unmarshal(raw[1], &rows); err != nil {
		return nil, err
	}
	type obs struct {
		year string
		val  float64
	}
	var valid []obs
	for _, r := range rows {
		if r.Value != nil {
			valid = append(valid, obs{year: r.Date, val: math.Round(*r.Value*100) / 100})
		}
	}
	if len(valid) == 0 {
		return nil, fmt.Errorf("worldbank CPI empty")
	}
	sort.Slice(valid, func(i, j int) bool { return valid[i].year < valid[j].year })
	var pts []MacroSeriesPoint
	var prev float64
	for _, v := range valid {
		chg := 0.0
		if prev > 0 {
			chg = math.Round(((v.val-prev)/prev)*10000) / 100
		}
		pts = append(pts, MacroSeriesPoint{Date: v.year, Value: v.val, ChangePct: chg})
		prev = v.val
	}
	latest := valid[len(valid)-1]
	prevVal := latest.val
	if len(valid) >= 2 {
		prevVal = valid[len(valid)-2].val
	}
	chgPct := 0.0
	if prevVal > 0 {
		chgPct = math.Round(((latest.val-prevVal)/prevVal)*10000) / 100
	}
	return &seriesUpdate{
		value:       latest.val,
		prevValue:   prevVal,
		changePct:   chgPct,
		publishedAt: time.Now().UTC(),
		sourceLabel: fmt.Sprintf("World Bank API (%s)", latest.year),
		points:      pts,
	}, nil
}

func (p *LiveProvider) fetchIMFCPI(ctx context.Context) (*seriesUpdate, error) {
	if strings.TrimSpace(p.endpoints.IMFCPIURL) == "" {
		return nil, fmt.Errorf("imf URL empty")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	body, err := p.getJSONBytes(reqCtx, p.endpoints.IMFCPIURL)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Values struct {
			PCPIPCH map[string]map[string]float64 `json:"PCPIPCH"`
		} `json:"values"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	irn := payload.Values.PCPIPCH["IRN"]
	if len(irn) == 0 {
		return nil, fmt.Errorf("IMF IRN CPI empty")
	}
	years := make([]string, 0, len(irn))
	curYear := time.Now().Year()
	for yr := range irn {
		if yNum, err := strconv.Atoi(yr); err == nil && yNum <= curYear {
			years = append(years, yr)
		}
	}
	if len(years) == 0 {
		return nil, fmt.Errorf("IMF historical years empty")
	}
	sort.Strings(years)
	var pts []MacroSeriesPoint
	var prev float64
	for _, yr := range years {
		val := math.Round(irn[yr]*100) / 100
		chg := 0.0
		if prev > 0 {
			chg = math.Round(((val-prev)/prev)*10000) / 100
		}
		pts = append(pts, MacroSeriesPoint{Date: yr, Value: val, ChangePct: chg})
		prev = val
	}
	latestYr := years[len(years)-1]
	latestVal := pts[len(pts)-1].Value
	prevVal := latestVal
	if len(pts) >= 2 {
		prevVal = pts[len(pts)-2].Value
	}
	return &seriesUpdate{
		value:       latestVal,
		prevValue:   prevVal,
		changePct:   pts[len(pts)-1].ChangePct,
		publishedAt: time.Now().UTC(),
		sourceLabel: fmt.Sprintf("IMF DataMapper Reserve (%s)", latestYr),
		points:      pts,
	}, nil
}

func (p *LiveProvider) getJSONBytes(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) IranMarketMCP/1.0")
	req.Header.Set("Accept", "application/json, text/csv, */*")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func parseFormattedNumber(s string) (float64, bool) {
	clean := strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if clean == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func applyTGJUItem(byID map[string]MacroIndicator, id string, items map[string]tgjuItem, keys []string, scale float64, source string) bool {
	for _, k := range keys {
		item, ok := items[k]
		if !ok {
			continue
		}
		val, okVal := parseFormattedNumber(item.P)
		if !okVal || val <= 0 {
			continue
		}
		if id == "COPPER_LME" && val < 100 {
			// If TGJU reports copper in USD/lb, convert to USD/metric ton
			val *= 2204.62262
		}
		val = math.Round(val*scale*100) / 100
		diff, _ := parseFormattedNumber(item.D)
		diff *= scale
		prev := val - diff
		if prev <= 0 {
			prev = val
		}
		chgPct, okChg := parseFormattedNumber(item.DP)
		if !okChg && prev > 0 {
			chgPct = math.Round(((val-prev)/prev)*10000) / 100
		}
		ind := byID[id]
		ind.Value = val
		ind.PreviousValue = math.Round(prev*100) / 100
		ind.ChangePct = math.Round(chgPct*100) / 100
		ind.PublishedAt = time.Now()
		ind.TradingSessionEffective = CalculateTradingSessionEffective(ind.PublishedAt, 12, 30)
		ind.Source = source
		ind.IsAvailable = true
		ind.IsStale = false
		byID[id] = ind
		return true
	}
	return false
}

func applyTablooItem(byID map[string]MacroIndicator, id string, items map[string]tablooItem, keys []string, source string) bool {
	for _, k := range keys {
		item, ok := items[k]
		if !ok || item.Price <= 0 {
			continue
		}
		val := item.Price
		if strings.EqualFold(item.Currency, "IRT") {
			val *= 10
		}
		pub := time.Now()
		if ts, err := time.Parse(time.RFC3339, item.Timestamp); err == nil {
			pub = ts
		}
		ind := byID[id]
		ind.Value = val
		ind.ChangePct = math.Round(item.ChangePct*100) / 100
		if item.ChangePct != 0 {
			ind.PreviousValue = math.Round((val/(1.0+item.ChangePct/100.0))*100) / 100
		} else {
			ind.PreviousValue = val
		}
		ind.PublishedAt = pub
		ind.TradingSessionEffective = CalculateTradingSessionEffective(pub, 12, 30)
		ind.Source = source
		ind.IsAvailable = true
		ind.IsStale = false
		byID[id] = ind
		return true
	}
	return false
}

func applySimpleSpot(byID map[string]MacroIndicator, id string, val float64, pub time.Time, source string) {
	if pub.IsZero() {
		pub = time.Now()
	}
	ind := byID[id]
	ind.PreviousValue = ind.Value
	ind.Value = math.Round(val*100) / 100
	ind.ChangePct = 0
	ind.PublishedAt = pub
	ind.TradingSessionEffective = CalculateTradingSessionEffective(pub, 12, 30)
	ind.Source = source
	ind.IsAvailable = true
	ind.IsStale = false
	byID[id] = ind
}

func applySeriesUpdate(byID map[string]MacroIndicator, histories map[string][]MacroSeriesPoint, id string, upd *seriesUpdate) {
	ind := byID[id]
	ind.Value = upd.value
	if upd.prevValue > 0 {
		ind.PreviousValue = upd.prevValue
	}
	ind.ChangePct = upd.changePct
	ind.PublishedAt = upd.publishedAt
	ind.TradingSessionEffective = CalculateTradingSessionEffective(upd.publishedAt, 12, 30)
	ind.Source = upd.sourceLabel
	ind.IsAvailable = true
	ind.IsStale = false
	byID[id] = ind
	if len(upd.points) > 0 {
		histories[id] = upd.points
	}
}

func cloneSnapshot(s *MacroSnapshot) *MacroSnapshot {
	if s == nil {
		return nil
	}
	inds := make([]MacroIndicator, len(s.Indicators))
	copy(inds, s.Indicators)
	keys := make([]string, len(s.CandidateFeatureKeys))
	copy(keys, s.CandidateFeatureKeys)
	return &MacroSnapshot{
		AsOf:                 s.AsOf,
		Indicators:           inds,
		CandidateFeatureKeys: keys,
		StatutoryDisclaimer:  s.StatutoryDisclaimer,
	}
}
