package tsetmc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"mcp-market/internal/cache"
	"mcp-market/internal/normalizer"
	"mcp-market/internal/ratelimit"
)

var (
	ErrSymbolNotFound   = errors.New("symbol or instrument code not found")
	ErrInvalidParameter = errors.New("invalid parameter supplied")
	ErrUpstreamFailure  = errors.New("tsetmc upstream service error or bad gateway")
)

// ClientOptions configures the TSETMC HTTP client.
type ClientOptions struct {
	BaseURL        string
	UserAgent      string
	RequestTimeout time.Duration
	RateLimitRPS   float64
	Burst          int
	MaxConcurrent  int

	// Cache TTLs
	SearchTTL     time.Duration
	OverviewTTL   time.Duration
	InfoTTL       time.Duration
	PriceTTL      time.Duration
	OrderBookTTL  time.Duration
	ClientTypeTTL time.Duration
	HistoryTTL    time.Duration
}

// DefaultClientOptions returns robust defaults for TSETMC interaction.
func DefaultClientOptions() ClientOptions {
	return ClientOptions{
		BaseURL:        "https://cdn.tsetmc.com",
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		RequestTimeout: 12 * time.Second,
		RateLimitRPS:   2.5,
		Burst:          4,
		MaxConcurrent:  4,

		SearchTTL:     10 * time.Minute,
		OverviewTTL:   30 * time.Second,
		InfoTTL:       1 * time.Hour,
		PriceTTL:      15 * time.Second,
		OrderBookTTL:  10 * time.Second,
		ClientTypeTTL: 30 * time.Second,
		HistoryTTL:    5 * time.Minute,
	}
}

// Client interacts with TSETMC REST API with connection pooling, rate limiting, and caching.
type Client struct {
	opts       ClientOptions
	httpClient *http.Client
	limiter    *ratelimit.Limiter

	// Typed Caches
	searchCache     *cache.Cache[SearchSymbolsOutput]
	overviewCache   *cache.Cache[MarketOverviewOutput]
	infoCache       *cache.Cache[SymbolInfoOutput]
	priceCache      *cache.Cache[SymbolPriceOutput]
	orderBookCache  *cache.Cache[OrderBookOutput]
	clientTypeCache *cache.Cache[ClientTypeOutput]
	historyCache    *cache.Cache[SymbolHistoryOutput]
	insCodeMap      *cache.Cache[string] // Symbol -> InsCode
}

// NewClient creates a new TSETMC API Client.
func NewClient(opts ClientOptions) *Client {
	if opts.BaseURL == "" {
		opts.BaseURL = "https://cdn.tsetmc.com"
	}
	if opts.UserAgent == "" {
		opts.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	}
	if opts.RequestTimeout <= 0 {
		opts.RequestTimeout = 12 * time.Second
	}

	transport := &http.Transport{
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		DisableKeepAlives:   false,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   opts.RequestTimeout,
	}

	limiter := ratelimit.NewLimiter(opts.RateLimitRPS, opts.Burst, opts.MaxConcurrent)

	return &Client{
		opts:            opts,
		httpClient:      httpClient,
		limiter:         limiter,
		searchCache:     cache.New[SearchSymbolsOutput](),
		overviewCache:   cache.New[MarketOverviewOutput](),
		infoCache:       cache.New[SymbolInfoOutput](),
		priceCache:      cache.New[SymbolPriceOutput](),
		orderBookCache:  cache.New[OrderBookOutput](),
		clientTypeCache: cache.New[ClientTypeOutput](),
		historyCache:    cache.New[SymbolHistoryOutput](),
		insCodeMap:      cache.New[string](),
	}
}

// doRequest performs a rate-limited HTTP GET request with retries on transient errors.
func (c *Client) doRequest(ctx context.Context, endpoint string) ([]byte, error) {
	reqURL := fmt.Sprintf("%s%s", c.opts.BaseURL, endpoint)

	var lastErr error
	maxRetries := 2

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt*300) * time.Millisecond):
			}
		}

		release, err := c.limiter.Acquire(ctx)
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			release()
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("User-Agent", c.opts.UserAgent)
		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("Accept-Language", "fa-IR,fa;q=0.9,en;q=0.8")

		resp, err := c.httpClient.Do(req)
		release()

		if err != nil {
			lastErr = err
			continue
		}

		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusOK {
			return body, nil
		}

		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrSymbolNotFound
		}

		if resp.StatusCode == http.StatusBadGateway || resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout {
			lastErr = fmt.Errorf("%w: HTTP %d", ErrUpstreamFailure, resp.StatusCode)
			continue
		}

		return nil, fmt.Errorf("tsetmc request failed with HTTP %d: %s", resp.StatusCode, string(body))
	}

	return nil, lastErr
}

// isNumericCode checks if input is a numeric instrument code (12+ digits).
func isNumericCode(s string) bool {
	if len(s) < 10 {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// ResolveInsCode resolves a Persian symbol or ISIN to an InsCode.
// If input is already numeric, it returns it directly.
func (c *Client) ResolveInsCode(ctx context.Context, symbolOrInsCode string) (string, error) {
	trimmed := strings.TrimSpace(symbolOrInsCode)
	if trimmed == "" {
		return "", ErrInvalidParameter
	}

	if isNumericCode(trimmed) {
		return trimmed, nil
	}

	normalized := normalizer.NormalizePersian(trimmed)

	// Check cache
	if insCode, _, found := c.insCodeMap.Get(normalized); found {
		return insCode, nil
	}

	// Search for symbol
	searchRes, err := c.SearchSymbols(ctx, normalized)
	if err != nil {
		return "", err
	}
	if len(searchRes.Results) == 0 {
		return "", fmt.Errorf("%w for query '%s'", ErrSymbolNotFound, symbolOrInsCode)
	}

	// Match exact symbol or company name
	for _, item := range searchRes.Results {
		if normalizer.NormalizePersian(item.Symbol) == normalized {
			c.insCodeMap.Set(normalized, item.InsCode, 24*time.Hour)
			return item.InsCode, nil
		}
	}

	// If no exact symbol match, pick first result
	firstInsCode := searchRes.Results[0].InsCode
	c.insCodeMap.Set(normalized, firstInsCode, 24*time.Hour)
	return firstInsCode, nil
}

// SearchSymbols searches instruments by name or keyword.
func (c *Client) SearchSymbols(ctx context.Context, query string) (*SearchSymbolsOutput, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil, ErrInvalidParameter
	}

	cacheKey := normalizer.NormalizePersian(trimmed)
	if cached, age, found := c.searchCache.Get(cacheKey); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	// TSETMC search endpoint
	endpoint := fmt.Sprintf("/api/Instrument/GetInstrumentSearch/%s", url.PathEscape(cacheKey))
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		// If normalized Persian search returned error or empty, try Arabic variant (e.g. كگل)
		arabicVariant := normalizer.ToArabicVariant(cacheKey)
		if arabicVariant != cacheKey {
			endpoint = fmt.Sprintf("/api/Instrument/GetInstrumentSearch/%s", url.PathEscape(arabicVariant))
			body, err = c.doRequest(ctx, endpoint)
		}
		if err != nil {
			return nil, err
		}
	}

	var raw RawInstrumentSearchResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse search JSON: %w", err)
	}

	results := make([]SymbolSearchResult, 0, len(raw.InstrumentSearch))
	for _, item := range raw.InstrumentSearch {
		res := SymbolSearchResult{
			InsCode:        item.InsCode,
			Symbol:         normalizer.NormalizePersian(item.LVal18AFC),
			SymbolOriginal: strings.TrimSpace(item.LVal18AFC),
			CompanyName:    normalizer.NormalizePersian(item.LVal30),
			MarketFlow:     normalizer.NormalizePersian(item.FlowTitle),
			MarketBoard:    normalizer.NormalizePersian(item.CgrValCotTitle),
			ISIN:           item.CIsin,
			IsActive:       true,
		}
		results = append(results, res)

		// Cache individual symbol mappings
		if res.Symbol != "" && res.InsCode != "" {
			c.insCodeMap.Set(res.Symbol, res.InsCode, 24*time.Hour)
		}
	}

	out := SearchSymbolsOutput{
		Query:      trimmed,
		TotalFound: len(results),
		Results:    results,
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/Instrument/GetInstrumentSearch",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	c.searchCache.Set(cacheKey, out, c.opts.SearchTTL)
	return &out, nil
}

// GetMarketOverview returns index and macro turnover metrics.
func (c *Client) GetMarketOverview(ctx context.Context, marketId int) (*MarketOverviewOutput, error) {
	if marketId != 1 && marketId != 2 {
		marketId = 1 // default Bourse
	}

	cacheKey := fmt.Sprintf("overview_%d", marketId)
	if cached, age, found := c.overviewCache.Get(cacheKey); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/Index/GetIndexB1LastAll/SelectedIndexes/%d", marketId)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawIndexB1Response
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse index overview JSON: %w", err)
	}

	marketName := "بورس تهران (Tehran Stock Exchange)"
	if marketId == 2 {
		marketName = "فرابورس ایران (FaraBourse)"
	}

	indices := make([]IndexItem, 0, len(raw.IndexB1))
	var overallIndex, overallChange, overallPct, equalWeighted, equalWeightedChange *float64
	var latestTime string

	for _, item := range raw.IndexB1 {
		normName := normalizer.NormalizePersian(item.LVal30)
		timeStr := fmt.Sprintf("%02d:%02d:%02d", item.HEven/10000, (item.HEven%10000)/100, item.HEven%100)
		if latestTime == "" {
			latestTime = timeStr
		}

		timeCopy := timeStr
		idx := IndexItem{
			InsCode:       item.InsCode,
			Name:          normName,
			Value:         item.XDrNivJIdx0,
			Change:        item.IndexChange,
			ChangePercent: item.XVarIdxJRfV,
			AsOf:          &timeCopy,
		}
		indices = append(indices, idx)

		// Identify key indices
		if strings.Contains(normName, "شاخص کل") && !strings.Contains(normName, "هم وزن") {
			if overallIndex == nil {
				v := item.XDrNivJIdx0
				ch := item.IndexChange
				pct := item.XVarIdxJRfV
				overallIndex = &v
				overallChange = &ch
				overallPct = &pct
			}
		}
		if strings.Contains(normName, "هم وزن") {
			if equalWeighted == nil {
				v := item.XDrNivJIdx0
				ch := item.IndexChange
				equalWeighted = &v
				equalWeightedChange = &ch
			}
		}
	}

	out := MarketOverviewOutput{
		MarketID:                  marketId,
		MarketName:                marketName,
		SessionState:              nil,
		OverallIndex:              overallIndex,
		OverallIndexChange:        overallChange,
		OverallIndexChangePercent: overallPct,
		EqualWeightedIndex:        equalWeighted,
		EqualWeightedIndexChange:  equalWeightedChange,
		Indices:                   indices,
		CoverageDescription:       "Primary benchmark broad-market index series",
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/Index/GetIndexB1LastAll/SelectedIndexes",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			MarketTime:  &latestTime,
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "POINTS",
			VolumeUnit:  "NONE",
			ValueUnit:   "NONE",
		},
	}

	c.overviewCache.Set(cacheKey, out, c.opts.OverviewTTL)
	return &out, nil
}

// GetSymbolInfo returns instrument profile, classification, and static trading parameters.
func (c *Client) GetSymbolInfo(ctx context.Context, symbolOrInsCode string) (*SymbolInfoOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if cached, age, found := c.infoCache.Get(insCode); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/Instrument/GetInstrumentInfo/%s", insCode)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawInstrumentInfoResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse instrument info JSON: %w", err)
	}

	info := raw.InstrumentInfo
	if info.InsCode == "" {
		return nil, ErrSymbolNotFound
	}

	var engName, isinCode, secCode, secName *string
	if info.LVal18 != "" {
		eng := strings.TrimSpace(info.LVal18)
		engName = &eng
	}
	if info.CIsin != "" {
		isin := strings.TrimSpace(info.CIsin)
		isinCode = &isin
	}
	if info.Sector != nil {
		if info.Sector.CSecVal != "" {
			c := strings.TrimSpace(info.Sector.CSecVal)
			secCode = &c
		}
		if info.Sector.LSecVal != "" {
			s := normalizer.NormalizePersian(info.Sector.LSecVal)
			secName = &s
		}
	}

	var totalShares *float64
	if info.ZTitad > 0 {
		totalShares = &info.ZTitad
	}

	var minPrice, maxPrice *float64
	if info.StaticThreshold != nil {
		if info.StaticThreshold.PsGelStaMin > 0 {
			minPrice = &info.StaticThreshold.PsGelStaMin
		}
		if info.StaticThreshold.PsGelStaMax > 0 {
			maxPrice = &info.StaticThreshold.PsGelStaMax
		}
	}

	var epsVal *float64
	var epsRaw *string
	var sectorPE, psr *float64
	if info.EPS != nil {
		if epsStr, ok := info.EPS.EstimatedEPS.(string); ok && epsStr != "" {
			cleaned := normalizer.CleanDigits(epsStr)
			epsRaw = &cleaned
			if v, ok := normalizer.ParseFloatSafe(cleaned); ok {
				epsVal = &v
			}
		}
		if info.EPS.SectorPE != nil && *info.EPS.SectorPE > 0 {
			sectorPE = info.EPS.SectorPE
		}
		if info.EPS.PSR != nil && *info.EPS.PSR > 0 {
			psr = info.EPS.PSR
		}
	}

	var minWeek, maxWeek, minYear, maxYear *float64
	if info.MinWeek > 0 {
		minWeek = &info.MinWeek
	}
	if info.MaxWeek > 0 {
		maxWeek = &info.MaxWeek
	}
	if info.MinYear > 0 {
		minYear = &info.MinYear
	}
	if info.MaxYear > 0 {
		maxYear = &info.MaxYear
	}

	out := SymbolInfoOutput{
		Identity: InstrumentIdentity{
			InsCode:     info.InsCode,
			Symbol:      normalizer.NormalizePersian(info.LVal18AFC),
			CompanyName: normalizer.NormalizePersian(info.LVal30),
			EnglishName: engName,
			ISIN:        isinCode,
			SectorCode:  secCode,
			SectorName:  secName,
			MarketFlow:  normalizer.NormalizePersian(info.FlowTitle),
			MarketBoard: normalizer.NormalizePersian(info.CgrValCotTitle),
		},
		MarketParameters: MarketParameters{
			BaseVolume:        info.BaseVol,
			TotalShares:       totalShares,
			PermittedMinPrice: minPrice,
			PermittedMaxPrice: maxPrice,
		},
		FundamentalIndicators: FundamentalIndicators{
			EPS:      epsVal,
			EPSRaw:   epsRaw,
			SectorPE: sectorPE,
			PSR:      psr,
		},
		PriceLimitsHistory: PriceLimitsHistory{
			WeekMinPrice: minWeek,
			WeekMaxPrice: maxWeek,
			YearMinPrice: minYear,
			YearMaxPrice: maxYear,
		},
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/Instrument/GetInstrumentInfo",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	c.infoCache.Set(insCode, out, c.opts.InfoTTL)
	return &out, nil
}

// GetSymbolPrice returns latest price, daily limits, volume, and trade state.
func (c *Client) GetSymbolPrice(ctx context.Context, symbolOrInsCode string) (*SymbolPriceOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if cached, age, found := c.priceCache.Get(insCode); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/ClosingPrice/GetClosingPriceInfo/%s", insCode)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawClosingPriceInfoResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse closing price JSON: %w", err)
	}

	cp := raw.ClosingPriceInfo
	stateTitle := "نامشخص"
	stateCode := ""
	if cp.InstrumentState != nil {
		if cp.InstrumentState.CEtavalTitle != "" {
			stateTitle = normalizer.NormalizePersian(cp.InstrumentState.CEtavalTitle)
		}
		stateCode = strings.TrimSpace(cp.InstrumentState.CEtaval)
	}

	var changePct float64
	if cp.PriceYesterday > 0 {
		changePct = ((cp.PDrCotVal - cp.PriceYesterday) / cp.PriceYesterday) * 100.0
	}

	var closingChangePct float64
	closingChange := cp.PClosing - cp.PriceYesterday
	if cp.PriceYesterday > 0 {
		closingChangePct = (closingChange / cp.PriceYesterday) * 100.0
	}

	var marketDateStr, marketTimeStr *string
	if cp.DEven > 0 {
		d := fmt.Sprintf("%04d-%02d-%02d", cp.DEven/10000, (cp.DEven%10000)/100, cp.DEven%100)
		marketDateStr = &d
	}
	if cp.HEven > 0 {
		t := fmt.Sprintf("%02d:%02d:%02d", cp.HEven/10000, (cp.HEven%10000)/100, cp.HEven%100)
		marketTimeStr = &t
	}

	var firstPrice, minDay, maxDay *float64
	if cp.PriceFirst > 0 {
		firstPrice = &cp.PriceFirst
	}
	if cp.PriceMin > 0 {
		minDay = &cp.PriceMin
	}
	if cp.PriceMax > 0 {
		maxDay = &cp.PriceMax
	}

	// Try resolving human-readable symbol
	symbolName := symbolOrInsCode
	if info, err := c.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.Symbol != "" {
		symbolName = info.Identity.Symbol
	}

	out := SymbolPriceOutput{
		InsCode:                   insCode,
		Symbol:                    symbolName,
		IsAdjusted:                false,
		ClosingPrice:              cp.PClosing,
		LastTradePrice:            cp.PDrCotVal,
		YesterdayPrice:            cp.PriceYesterday,
		FirstPrice:                firstPrice,
		PriceChange:               cp.PDrCotVal - cp.PriceYesterday,
		PriceChangePercent:        changePct,
		ClosingPriceChange:        closingChange,
		ClosingPriceChangePercent: closingChangePct,
		DayMinPrice:               minDay,
		DayMaxPrice:               maxDay,
		TradeVolume:               int64(cp.QTotTran5J),
		TradeValue:                cp.QTotCap,
		TradeCount:                int64(cp.ZTotTran),
		SymbolState:               stateTitle,
		SymbolStateCode:           stateCode,
		IsHalted:                  stateTitle != "مجاز",
		LastTradeTime:             marketTimeStr,
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceInfo",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			MarketDate:  marketDateStr,
			MarketTime:  marketTimeStr,
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	if stateTitle != "مجاز" {
		warn := fmt.Sprintf("وضعیت نماد در بازار '%s' است و ممکن است معاملات جاری متوقف باشد.", stateTitle)
		out.Meta.DataWarning = &warn
	}

	c.priceCache.Set(insCode, out, c.opts.PriceTTL)
	return &out, nil
}

// GetSymbolOrderBook returns the 5-level order book.
func (c *Client) GetSymbolOrderBook(ctx context.Context, symbolOrInsCode string) (*OrderBookOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if cached, age, found := c.orderBookCache.Get(insCode); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/BestLimits/%s", insCode)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawBestLimitsResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse best limits JSON: %w", err)
	}

	bids := make([]OrderBookLevel, 0, len(raw.BestLimits))
	asks := make([]OrderBookLevel, 0, len(raw.BestLimits))
	hasOrders := false

	for _, item := range raw.BestLimits {
		if item.PMeDem > 0 || item.QTitMeDem > 0 {
			hasOrders = true
			bids = append(bids, OrderBookLevel{
				Level:      item.Number,
				OrderCount: item.ZOrdMeDem,
				Volume:     item.QTitMeDem,
				Price:      item.PMeDem,
			})
		}
		if item.PMeOf > 0 || item.QTitMeOf > 0 {
			hasOrders = true
			asks = append(asks, OrderBookLevel{
				Level:      item.Number,
				OrderCount: item.ZOrdMeOf,
				Volume:     item.QTitMeOf,
				Price:      item.PMeOf,
			})
		}
	}

	symbolName := symbolOrInsCode
	if info, err := c.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.Symbol != "" {
		symbolName = info.Identity.Symbol
	}

	out := OrderBookOutput{
		InsCode:   insCode,
		Symbol:    symbolName,
		Depth:     len(raw.BestLimits),
		HasOrders: hasOrders,
		Bids:      bids,
		Asks:      asks,
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/BestLimits",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	c.orderBookCache.Set(insCode, out, c.opts.OrderBookTTL)
	return &out, nil
}

// GetSymbolClientType returns individual and institutional money flow.
func (c *Client) GetSymbolClientType(ctx context.Context, symbolOrInsCode string) (*ClientTypeOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if cached, age, found := c.clientTypeCache.Get(insCode); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/ClientType/GetClientType/%s/1/0", insCode)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawClientTypeResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse client type JSON: %w", err)
	}

	ct := raw.ClientType
	netVolume := ct.BuyIVolume - ct.SellIVolume

	var perCapitaBuy, perCapitaSell, powerRatio *float64
	if ct.BuyCountI > 0 {
		b := ct.BuyIVolume / float64(ct.BuyCountI)
		perCapitaBuy = &b
	}
	if ct.SellCountI > 0 {
		s := ct.SellIVolume / float64(ct.SellCountI)
		perCapitaSell = &s
	}
	if perCapitaBuy != nil && perCapitaSell != nil && *perCapitaSell > 0 {
		r := *perCapitaBuy / *perCapitaSell
		powerRatio = &r
	}

	ownership := "balanced"
	if netVolume > 0 {
		ownership = "legal_to_real"
	} else if netVolume < 0 {
		ownership = "real_to_legal"
	}

	symbolName := symbolOrInsCode
	if info, err := c.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.Symbol != "" {
		symbolName = info.Identity.Symbol
	}

	out := ClientTypeOutput{
		InsCode: insCode,
		Symbol:  symbolName,
		Individual: ClientTypeBreakdown{
			BuyVolume:     int64(ct.BuyIVolume),
			BuyCount:      ct.BuyCountI,
			SellVolume:    int64(ct.SellIVolume),
			SellCount:     ct.SellCountI,
			NetVolume:     int64(netVolume),
			PerCapitaBuy:  perCapitaBuy,
			PerCapitaSell: perCapitaSell,
		},
		Institutional: ClientTypeBreakdown{
			BuyVolume:     int64(ct.BuyNVolume),
			BuyCount:      ct.BuyCountN,
			SellVolume:    int64(ct.SellNVolume),
			SellCount:     ct.SellCountN,
			NetVolume:     -int64(netVolume),
			PerCapitaBuy:  nil,
			PerCapitaSell: nil,
		},
		BuyerPowerRatio: powerRatio,
		OwnershipFlow:   &ownership,
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/ClientType/GetClientType",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	c.clientTypeCache.Set(insCode, out, c.opts.ClientTypeTTL)
	return &out, nil
}

// GetSymbolHistory returns daily historical closing prices.
func (c *Client) GetSymbolHistory(ctx context.Context, symbolOrInsCode string, limit int) (*SymbolHistoryOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 30
	}
	if limit > 300 {
		limit = 300
	}

	cacheKey := fmt.Sprintf("%s_%d", insCode, limit)
	if cached, age, found := c.historyCache.Get(cacheKey); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	endpoint := fmt.Sprintf("/api/ClosingPrice/GetClosingPriceDailyList/%s/%d", insCode, limit)
	body, err := c.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var raw RawDailyHistoryResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse daily history JSON: %w", err)
	}

	rawItems := raw.ClosingPriceDailyList
	if len(rawItems) == 0 && len(raw.ClosingPriceDaily) > 0 {
		rawItems = raw.ClosingPriceDaily
	}

	records := make([]HistoryDailyRecord, 0, len(rawItems))
	for _, item := range rawItems {
		gregDate := fmt.Sprintf("%04d-%02d-%02d", item.DEven/10000, (item.DEven%10000)/100, item.DEven%100)
		tGreg, _ := time.Parse("2006-01-02", gregDate)
		jy, jm, jd := normalizer.GregorianToJalali(tGreg)
		shamsiDate := fmt.Sprintf("%04d/%02d/%02d", jy, jm, jd)

		priceChange := item.PDrCotVal - item.PriceYesterday
		priceChangePct := 0.0
		if item.PriceYesterday > 0 {
			priceChangePct = (priceChange / item.PriceYesterday) * 100.0
		}

		records = append(records, HistoryDailyRecord{
			DateShamsi:         shamsiDate,
			DateGregorian:      gregDate,
			DateRaw:            item.DEven,
			ClosingPrice:       item.PClosing,
			LastTradePrice:     item.PDrCotVal,
			FirstPrice:         item.PriceFirst,
			YesterdayPrice:     item.PriceYesterday,
			MinPrice:           item.PriceMin,
			MaxPrice:           item.PriceMax,
			PriceChange:        priceChange,
			PriceChangePercent: priceChangePct,
			TradeVolume:        int64(item.QTotTran5J),
			TradeValue:         item.QTotCap,
			TradeCount:         int64(item.ZTotTran),
		})
	}

	symbolName := symbolOrInsCode
	if info, err := c.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.Symbol != "" {
		symbolName = info.Identity.Symbol
	}

	out := SymbolHistoryOutput{
		InsCode:         insCode,
		Symbol:          symbolName,
		RequestedLimit:  limit,
		ReturnedRecords: len(records),
		IsAdjusted:      false,
		SortOrder:       "descending_by_date",
		Records:         records,
		Meta: MetaInfo{
			Source:      "cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList",
			FetchedAt:   time.Now().UTC().Format(time.RFC3339),
			IsCached:    false,
			CacheAgeSec: 0,
			PriceUnit:   "IRR",
			VolumeUnit:  "SHARES",
			ValueUnit:   "IRR",
		},
	}

	c.historyCache.Set(cacheKey, out, c.opts.HistoryTTL)
	return &out, nil
}
