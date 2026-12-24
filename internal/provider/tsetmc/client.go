package tsetmc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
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
	OldBaseURL     string
	UserAgent      string
	RequestTimeout time.Duration
	RateLimitRPS   float64
	Burst          int
	MaxConcurrent  int

	// Cache TTLs
	SearchTTL      time.Duration
	OverviewTTL    time.Duration
	InfoTTL        time.Duration
	PriceTTL       time.Duration
	OrderBookTTL   time.Duration
	ClientTypeTTL  time.Duration
	HistoryTTL     time.Duration
	MarketWatchTTL time.Duration
	StaticDataTTL  time.Duration
}

// DefaultClientOptions returns robust defaults for TSETMC interaction.
func DefaultClientOptions() ClientOptions {
	return ClientOptions{
		BaseURL:        "https://cdn.tsetmc.com",
		OldBaseURL:     "https://old.tsetmc.com",
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		RequestTimeout: 12 * time.Second,
		RateLimitRPS:   4.5,
		Burst:          10,
		MaxConcurrent:  8,

		SearchTTL:      10 * time.Minute,
		OverviewTTL:    30 * time.Second,
		InfoTTL:        1 * time.Hour,
		PriceTTL:       15 * time.Second,
		OrderBookTTL:   10 * time.Second,
		ClientTypeTTL:  30 * time.Second,
		HistoryTTL:     5 * time.Minute,
		MarketWatchTTL: 30 * time.Second,
		StaticDataTTL:  24 * time.Hour,
	}
}

// Client interacts with TSETMC REST API with connection pooling, rate limiting, and caching.
type Client struct {
	opts       ClientOptions
	httpClient *http.Client
	limiter    *ratelimit.Limiter

	// Typed Caches
	searchCache         *cache.Cache[SearchSymbolsOutput]
	overviewCache       *cache.Cache[MarketOverviewOutput]
	infoCache           *cache.Cache[SymbolInfoOutput]
	priceCache          *cache.Cache[SymbolPriceOutput]
	orderBookCache      *cache.Cache[OrderBookOutput]
	clientTypeCache     *cache.Cache[ClientTypeOutput]
	historyCache        *cache.Cache[SymbolHistoryOutput]
	indexHistoryCache   *cache.Cache[IndexHistoryOutput]
	insCodeMap          *cache.Cache[string] // Symbol -> InsCode
	sectorMapCache      *cache.Cache[map[string]string]
	marketWatchCache    *cache.Cache[MarketWatchOutput]
	clientTypeAllCache  *cache.Cache[map[string]ClientTypeAllItem]
	clientTypeHistCache *cache.Cache[map[string]ClientTypeAllItem]
}

// NewClient creates a new TSETMC API Client.
func NewClient(opts ClientOptions) *Client {
	if opts.BaseURL == "" {
		opts.BaseURL = "https://cdn.tsetmc.com"
	}
	if opts.OldBaseURL == "" {
		opts.OldBaseURL = "https://old.tsetmc.com"
	}
	if opts.UserAgent == "" {
		opts.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	}
	if opts.RequestTimeout <= 0 {
		opts.RequestTimeout = 12 * time.Second
	}
	if opts.MarketWatchTTL <= 0 {
		opts.MarketWatchTTL = 30 * time.Second
	}
	if opts.StaticDataTTL <= 0 {
		opts.StaticDataTTL = 24 * time.Hour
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
		opts:                opts,
		httpClient:          httpClient,
		limiter:             limiter,
		searchCache:         cache.New[SearchSymbolsOutput](),
		overviewCache:       cache.New[MarketOverviewOutput](),
		infoCache:           cache.New[SymbolInfoOutput](),
		priceCache:          cache.New[SymbolPriceOutput](),
		orderBookCache:      cache.New[OrderBookOutput](),
		clientTypeCache:     cache.New[ClientTypeOutput](),
		historyCache:        cache.New[SymbolHistoryOutput](),
		indexHistoryCache:   cache.New[IndexHistoryOutput](),
		insCodeMap:          cache.New[string](),
		sectorMapCache:      cache.New[map[string]string](),
		marketWatchCache:    cache.New[MarketWatchOutput](),
		clientTypeAllCache:  cache.New[map[string]ClientTypeAllItem](),
		clientTypeHistCache: cache.New[map[string]ClientTypeAllItem](),
	}
}

// ClearCache flushes all cached responses across all typed caches.
func (c *Client) ClearCache() {
	if c == nil {
		return
	}
	if c.searchCache != nil {
		c.searchCache.Clear()
	}
	if c.overviewCache != nil {
		c.overviewCache.Clear()
	}
	if c.infoCache != nil {
		c.infoCache.Clear()
	}
	if c.priceCache != nil {
		c.priceCache.Clear()
	}
	if c.orderBookCache != nil {
		c.orderBookCache.Clear()
	}
	if c.clientTypeCache != nil {
		c.clientTypeCache.Clear()
	}
	if c.historyCache != nil {
		c.historyCache.Clear()
	}
	if c.indexHistoryCache != nil {
		c.indexHistoryCache.Clear()
	}
	if c.insCodeMap != nil {
		c.insCodeMap.Clear()
	}
	if c.sectorMapCache != nil {
		c.sectorMapCache.Clear()
	}
	if c.marketWatchCache != nil {
		c.marketWatchCache.Clear()
	}
	if c.clientTypeAllCache != nil {
		c.clientTypeAllCache.Clear()
	}
	if c.clientTypeHistCache != nil {
		c.clientTypeHistCache.Clear()
	}
}

// PurgeExpired removes expired entries across all typed caches and returns the total purged count.
func (c *Client) PurgeExpired() int {
	if c == nil {
		return 0
	}
	purged := 0
	if c.searchCache != nil {
		purged += c.searchCache.PurgeExpired()
	}
	if c.overviewCache != nil {
		purged += c.overviewCache.PurgeExpired()
	}
	if c.infoCache != nil {
		purged += c.infoCache.PurgeExpired()
	}
	if c.priceCache != nil {
		purged += c.priceCache.PurgeExpired()
	}
	if c.orderBookCache != nil {
		purged += c.orderBookCache.PurgeExpired()
	}
	if c.clientTypeCache != nil {
		purged += c.clientTypeCache.PurgeExpired()
	}
	if c.historyCache != nil {
		purged += c.historyCache.PurgeExpired()
	}
	if c.indexHistoryCache != nil {
		purged += c.indexHistoryCache.PurgeExpired()
	}
	if c.insCodeMap != nil {
		purged += c.insCodeMap.PurgeExpired()
	}
	if c.sectorMapCache != nil {
		purged += c.sectorMapCache.PurgeExpired()
	}
	if c.marketWatchCache != nil {
		purged += c.marketWatchCache.PurgeExpired()
	}
	if c.clientTypeAllCache != nil {
		purged += c.clientTypeAllCache.PurgeExpired()
	}
	if c.clientTypeHistCache != nil {
		purged += c.clientTypeHistCache.PurgeExpired()
	}
	return purged
}

// doRequest performs a rate-limited HTTP GET request against BaseURL with retries.
func (c *Client) doRequest(ctx context.Context, endpoint string) ([]byte, error) {
	return c.doURLRequest(ctx, fmt.Sprintf("%s%s", strings.TrimRight(c.opts.BaseURL, "/"), endpoint))
}

// doOldRequest performs a rate-limited HTTP GET request against OldBaseURL with retries.
func (c *Client) doOldRequest(ctx context.Context, endpoint string) ([]byte, error) {
	return c.doURLRequest(ctx, fmt.Sprintf("%s%s", strings.TrimRight(c.opts.OldBaseURL, "/"), endpoint))
}

// doURLRequest performs a rate-limited HTTP GET request to a full URL with retries on transient errors.
func (c *Client) doURLRequest(ctx context.Context, reqURL string) ([]byte, error) {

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
	var overallIndex, overallChange, overallPct, equalWeighted, equalWeightedChange, equalWeightedPct *float64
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
				pct := item.XVarIdxJRfV
				equalWeighted = &v
				equalWeightedChange = &ch
				equalWeightedPct = &pct
			}
		}
	}

	out := MarketOverviewOutput{
		MarketID:                        marketId,
		MarketName:                      marketName,
		SessionState:                    nil,
		OverallIndex:                    overallIndex,
		OverallIndexChange:              overallChange,
		OverallIndexChangePercent:       overallPct,
		EqualWeightedIndex:              equalWeighted,
		EqualWeightedIndexChange:        equalWeightedChange,
		EqualWeightedIndexChangePercent: equalWeightedPct,
		Indices:                         indices,
		CoverageDescription:             "Primary benchmark broad-market index series",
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

// GetIndexHistory returns daily historical bars for a TSETMC index sorted ascending by date.
// If limit is 0, all returned history is included (capped at 5000 bars).
func (c *Client) GetIndexHistory(ctx context.Context, insCode string, limit int) (*IndexHistoryOutput, error) {
	code := strings.TrimSpace(insCode)
	if code == "" {
		code = IndexInsCodeOverall
	}
	if limit < 0 {
		limit = 0
	}
	if limit > 5000 {
		limit = 5000
	}

	cacheKey := fmt.Sprintf("idx_%s", code)
	var full IndexHistoryOutput
	if cached, age, found := c.indexHistoryCache.Get(cacheKey); found {
		full = cached
		full.Meta.IsCached = true
		full.Meta.CacheAgeSec = age
	} else {
		endpoint := fmt.Sprintf("/api/Index/GetIndexB2History/%s", code)
		body, err := c.doRequest(ctx, endpoint)
		if err != nil {
			return nil, err
		}
		var raw RawIndexB2Response
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("failed to parse index history JSON: %w", err)
		}
		records := make([]IndexHistoryRecord, 0, len(raw.IndexB2))
		for _, item := range raw.IndexB2 {
			if item.DEven <= 0 || item.XNivInuClMresIb <= 0 {
				continue
			}
			gregDate := fmt.Sprintf("%04d-%02d-%02d", item.DEven/10000, (item.DEven%10000)/100, item.DEven%100)
			tGreg, err := time.Parse("2006-01-02", gregDate)
			if err != nil {
				continue
			}
			jy, jm, jd := normalizer.GregorianToJalali(tGreg)
			high := item.XNivInuPhMresIb
			if high <= 0 {
				high = item.XNivInuClMresIb
			}
			low := item.XNivInuPbMresIb
			if low <= 0 {
				low = item.XNivInuClMresIb
			}
			records = append(records, IndexHistoryRecord{
				DateShamsi:    fmt.Sprintf("%04d/%02d/%02d", jy, jm, jd),
				DateGregorian: gregDate,
				DateRaw:       item.DEven,
				Close:         item.XNivInuClMresIb,
				High:          high,
				Low:           low,
			})
		}
		sort.Slice(records, func(i, j int) bool {
			return records[i].DateRaw < records[j].DateRaw
		})
		full = IndexHistoryOutput{
			InsCode:         code,
			ReturnedRecords: len(records),
			SortOrder:       "ascending_by_date",
			Records:         records,
			Meta: MetaInfo{
				Source:     "cdn.tsetmc.com/api/Index/GetIndexB2History",
				FetchedAt:  time.Now().UTC().Format(time.RFC3339),
				PriceUnit:  "POINTS",
				VolumeUnit: "NONE",
				ValueUnit:  "NONE",
			},
		}
		c.indexHistoryCache.Set(cacheKey, full, c.opts.HistoryTTL)
	}

	recs := full.Records
	if limit > 0 && len(recs) > limit {
		recs = recs[len(recs)-limit:]
	} else {
		cp := make([]IndexHistoryRecord, len(recs))
		copy(cp, recs)
		recs = cp
	}
	if len(recs) > 0 {
		lastDate := recs[len(recs)-1].DateGregorian
		full.Meta.MarketDate = &lastDate
	}
	full.RequestedLimit = limit
	full.ReturnedRecords = len(recs)
	full.Records = recs
	return &full, nil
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
	return c.getSymbolHistoryInternal(ctx, symbolOrInsCode, "", limit)
}

// GetRawSymbolHistory returns daily historical closing prices without triggering an extra GetSymbolInfo call when knownSymbol is supplied.
func (c *Client) GetRawSymbolHistory(ctx context.Context, insCode, knownSymbol string, limit int) (*SymbolHistoryOutput, error) {
	return c.getSymbolHistoryInternal(ctx, insCode, knownSymbol, limit)
}

// maxDeepHistoryBars caps GetRawSymbolHistoryDeep. TSETMC serves the full daily
// series from one endpoint, so multi-year ML datasets need a far larger window
// than the 300-bar limit kept for interactive tool responses.
const maxDeepHistoryBars = 4000

// GetRawSymbolHistoryDeep fetches up to maxDeepHistoryBars daily bars for
// offline dataset building (ML feature export). Interactive tools must keep
// using GetRawSymbolHistory so response sizes stay bounded.
func (c *Client) GetRawSymbolHistoryDeep(ctx context.Context, insCode, knownSymbol string, limit int) (*SymbolHistoryOutput, error) {
	return c.getSymbolHistoryCapped(ctx, insCode, knownSymbol, limit, maxDeepHistoryBars)
}

func (c *Client) getSymbolHistoryInternal(ctx context.Context, symbolOrInsCode, knownSymbol string, limit int) (*SymbolHistoryOutput, error) {
	return c.getSymbolHistoryCapped(ctx, symbolOrInsCode, knownSymbol, limit, 300)
}

func (c *Client) getSymbolHistoryCapped(ctx context.Context, symbolOrInsCode, knownSymbol string, limit, maxLimit int) (*SymbolHistoryOutput, error) {
	insCode, err := c.ResolveInsCode(ctx, symbolOrInsCode)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 30
	}
	if limit > maxLimit {
		limit = maxLimit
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

	symbolName := strings.TrimSpace(knownSymbol)
	if symbolName == "" {
		symbolName = symbolOrInsCode
		if info, err := c.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.Symbol != "" {
			symbolName = info.Identity.Symbol
		}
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

// GetSectorMap fetches TSETMC StaticData and returns a normalized sectorCode -> Persian sector name map.
func (c *Client) GetSectorMap(ctx context.Context) (map[string]string, error) {
	if cached, _, found := c.sectorMapCache.Get("sectors"); found {
		return cached, nil
	}

	body, err := c.doRequest(ctx, "/api/StaticData/GetStaticData")
	if err != nil {
		return nil, err
	}

	var raw RawStaticDataResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse static data JSON: %w", err)
	}

	sectors := make(map[string]string, 96)
	for _, item := range raw.StaticData {
		if item.Type != "IndustrialGroup" {
			continue
		}
		name := normalizer.NormalizePersian(strings.TrimSpace(item.Name))
		if name == "" {
			continue
		}
		codeStr := strconv.Itoa(item.Code)
		sectors[codeStr] = name
		if item.Code > 0 && item.Code < 10 {
			sectors[fmt.Sprintf("%02d", item.Code)] = name
		}
	}

	c.sectorMapCache.Set("sectors", sectors, c.opts.StaticDataTTL)
	return sectors, nil
}

// GetMarketWatch fetches the full TSETMC market snapshot (MarketWatchPlus primary for full order book depth, GetMarketWatch JSON fallback).
func (c *Client) GetMarketWatch(ctx context.Context) (*MarketWatchOutput, error) {
	if cached, age, found := c.marketWatchCache.Get("all"); found {
		cached.Meta.IsCached = true
		cached.Meta.CacheAgeSec = age
		return &cached, nil
	}

	sectors, _ := c.GetSectorMap(ctx)

	var out *MarketWatchOutput
	if body, err := c.doOldRequest(ctx, "/tsev2/data/MarketWatchPlus.aspx"); err == nil && len(body) > 0 {
		if parsed, parseErr := parseMarketWatchPlusCSV(string(body), sectors); parseErr == nil && len(parsed.Items) > 0 {
			out = parsed
		}
	}

	if out == nil {
		body, err := c.doRequest(ctx, "/api/ClosingPrice/GetMarketWatch")
		if err != nil {
			return nil, err
		}
		var raw RawMarketWatchResponse
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("failed to parse market watch JSON: %w", err)
		}
		out = convertRawMarketWatch(raw.MarketWatch, sectors)
	}

	for _, item := range out.Items {
		if item.Symbol != "" && item.InsCode != "" {
			c.insCodeMap.Set(item.Symbol, item.InsCode, c.opts.SearchTTL)
		}
	}

	c.marketWatchCache.Set("all", *out, c.opts.MarketWatchTTL)
	return out, nil
}

// GetClientTypeAll fetches individual/institutional trading flow across all instruments.
func (c *Client) GetClientTypeAll(ctx context.Context) (map[string]ClientTypeAllItem, error) {
	if cached, _, found := c.clientTypeAllCache.Get("all"); found {
		return cached, nil
	}

	var result map[string]ClientTypeAllItem
	if body, err := c.doRequest(ctx, "/api/ClientType/GetClientTypeAll"); err == nil && len(body) > 0 {
		var raw RawClientTypeAllResponse
		if jsonErr := json.Unmarshal(body, &raw); jsonErr == nil && len(raw.ClientTypeAllDto) > 0 {
			result = make(map[string]ClientTypeAllItem, len(raw.ClientTypeAllDto))
			for _, item := range raw.ClientTypeAllDto {
				if item.InsCode == "" {
					continue
				}
				result[item.InsCode] = ClientTypeAllItem{
					InsCode:     item.InsCode,
					BuyCountI:   item.BuyCountI,
					BuyCountN:   item.BuyCountN,
					BuyIVolume:  int64(item.BuyIVolume),
					BuyNVolume:  int64(item.BuyNVolume),
					SellCountI:  item.SellCountI,
					SellCountN:  item.SellCountN,
					SellIVolume: int64(item.SellIVolume),
					SellNVolume: int64(item.SellNVolume),
				}
			}
		}
	}

	if len(result) == 0 {
		body, err := c.doOldRequest(ctx, "/tsev2/data/ClientTypeAll.aspx")
		if err != nil {
			return nil, err
		}
		result = parseClientTypeAllCSV(string(body))
	}

	if len(result) > 0 {
		c.clientTypeAllCache.Set("all", result, c.opts.MarketWatchTTL)
	}
	return result, nil
}

// GetClientTypeHistory fetches historical daily individual/institutional trading flow for an instrument,
// keyed by Gregorian date ("YYYY-MM-DD"). Uses cdn.tsetmc.com primary and old.tsetmc.com reserve.
func (c *Client) GetClientTypeHistory(ctx context.Context, insCode string) (map[string]ClientTypeAllItem, error) {
	insCode = strings.TrimSpace(insCode)
	if insCode == "" {
		return nil, fmt.Errorf("insCode is empty")
	}
	if cached, _, found := c.clientTypeHistCache.Get(insCode); found {
		return cached, nil
	}

	var result map[string]ClientTypeAllItem
	endpoint := fmt.Sprintf("/api/ClientType/GetClientTypeHistory/%s", insCode)
	if body, err := c.doRequest(ctx, endpoint); err == nil && len(body) > 0 {
		var raw RawClientTypeHistoryResponse
		if jsonErr := json.Unmarshal(body, &raw); jsonErr == nil && len(raw.ClientType) > 0 {
			result = make(map[string]ClientTypeAllItem, len(raw.ClientType))
			for _, item := range raw.ClientType {
				dNum := item.RecDate
				if dNum <= 0 {
					dNum = item.DEven
				}
				dateKey := formatYYYYMMDD(dNum)
				if dateKey == "" {
					continue
				}
				buyCI := item.BuyICount
				if buyCI == 0 {
					buyCI = item.BuyCountI
				}
				buyCN := item.BuyNCount
				if buyCN == 0 {
					buyCN = item.BuyCountN
				}
				sellCI := item.SellICount
				if sellCI == 0 {
					sellCI = item.SellCountI
				}
				sellCN := item.SellNCount
				if sellCN == 0 {
					sellCN = item.SellCountN
				}
				result[dateKey] = ClientTypeAllItem{
					InsCode:     insCode,
					BuyCountI:   buyCI,
					BuyCountN:   buyCN,
					BuyIVolume:  int64(item.BuyIVolume),
					BuyNVolume:  int64(item.BuyNVolume),
					SellCountI:  sellCI,
					SellCountN:  sellCN,
					SellIVolume: int64(item.SellIVolume),
					SellNVolume: int64(item.SellNVolume),
				}
			}
		}
	}

	if len(result) == 0 {
		body, err := c.doOldRequest(ctx, fmt.Sprintf("/tsev2/data/clienttype.aspx?i=%s", insCode))
		if err != nil {
			return nil, err
		}
		result = parseClientTypeHistoryCSV(insCode, string(body))
	}

	if len(result) > 0 {
		c.clientTypeHistCache.Set(insCode, result, c.opts.HistoryTTL)
	}
	return result, nil
}

func formatYYYYMMDD(d int) string {
	if d < 19000101 || d > 29991231 {
		return ""
	}
	y := d / 10000
	m := (d / 100) % 100
	day := d % 100
	return fmt.Sprintf("%04d-%02d-%02d", y, m, day)
}

func parseClientTypeHistoryCSV(insCode, payload string) map[string]ClientTypeAllItem {
	out := make(map[string]ClientTypeAllItem)
	for _, row := range strings.Split(payload, ";") {
		row = strings.TrimSpace(row)
		if row == "" {
			continue
		}
		cols := strings.Split(row, ",")
		if len(cols) < 9 {
			continue
		}
		dNum := int(parseIntCol(cols[0]))
		dateKey := formatYYYYMMDD(dNum)
		if dateKey == "" {
			continue
		}
		out[dateKey] = ClientTypeAllItem{
			InsCode:     insCode,
			BuyCountI:   parseIntCol(cols[1]),
			BuyCountN:   parseIntCol(cols[2]),
			SellCountI:  parseIntCol(cols[3]),
			SellCountN:  parseIntCol(cols[4]),
			BuyIVolume:  parseIntCol(cols[5]),
			BuyNVolume:  parseIntCol(cols[6]),
			SellIVolume: parseIntCol(cols[7]),
			SellNVolume: parseIntCol(cols[8]),
		}
	}
	return out
}

func parseMarketWatchPlusCSV(payload string, sectors map[string]string) (*MarketWatchOutput, error) {
	parts := strings.Split(payload, "@")
	if len(parts) < 4 {
		return nil, fmt.Errorf("unexpected MarketWatchPlus payload structure (%d sections)", len(parts))
	}

	// Parse order book levels from section 3: insCode,level,askCount,bidCount,bidPrice,askPrice,bidVol,askVol
	bidsByCode := make(map[string][]OrderBookLevel)
	asksByCode := make(map[string][]OrderBookLevel)
	for _, row := range strings.Split(parts[3], ";") {
		if row == "" {
			continue
		}
		cols := strings.Split(row, ",")
		if len(cols) < 8 {
			continue
		}
		insCode := strings.TrimSpace(cols[0])
		level := parseIntCol(cols[1])
		askCount := parseIntCol(cols[2])
		bidCount := parseIntCol(cols[3])
		bidPrice := parseFloatCol(cols[4])
		askPrice := parseFloatCol(cols[5])
		bidVol := parseIntCol(cols[6])
		askVol := parseIntCol(cols[7])

		if bidPrice > 0 || bidVol > 0 {
			bidsByCode[insCode] = append(bidsByCode[insCode], OrderBookLevel{
				Level:      int(level),
				OrderCount: bidCount,
				Volume:     bidVol,
				Price:      bidPrice,
			})
		}
		if askPrice > 0 || askVol > 0 {
			asksByCode[insCode] = append(asksByCode[insCode], OrderBookLevel{
				Level:      int(level),
				OrderCount: askCount,
				Volume:     askVol,
				Price:      askPrice,
			})
		}
	}

	rawRows := strings.Split(parts[2], ";")
	items := make([]MarketWatchItem, 0, len(rawRows))
	for _, row := range rawRows {
		if row == "" {
			continue
		}
		cols := strings.Split(row, ",")
		if len(cols) < 26 {
			continue
		}

		insCode := strings.TrimSpace(cols[0])
		flow := int(parseIntCol(cols[17]))
		secCode := strings.TrimSpace(cols[18])
		boardCode := strings.TrimSpace(cols[25])
		lastPrice := parseFloatCol(cols[7])
		eps := parseFloatCol(cols[14])
		pe := 0.0
		if eps != 0 && lastPrice > 0 {
			pe = lastPrice / eps
		}

		bids := bidsByCode[insCode]
		asks := asksByCode[insCode]
		sortOrderBookLevels(bids)
		sortOrderBookLevels(asks)

		items = append(items, MarketWatchItem{
			InsCode:           insCode,
			ISIN:              strings.TrimSpace(cols[1]),
			Symbol:            normalizer.NormalizePersian(cols[2]),
			CompanyName:       normalizer.NormalizePersian(cols[3]),
			HEven:             int(parseIntCol(cols[4])),
			FirstPrice:        parseFloatCol(cols[5]),
			ClosePrice:        parseFloatCol(cols[6]),
			LastPrice:         lastPrice,
			TradesCount:       parseIntCol(cols[8]),
			Volume:            parseIntCol(cols[9]),
			Value:             parseFloatCol(cols[10]),
			MinPrice:          parseFloatCol(cols[11]),
			MaxPrice:          parseFloatCol(cols[12]),
			YesterdayPrice:    parseFloatCol(cols[13]),
			EPS:               eps,
			PE:                pe,
			BaseVolume:        parseIntCol(cols[15]),
			Flow:              flow,
			SectorCode:        secCode,
			SectorName:        lookupSectorName(sectors, secCode),
			PermittedMaxPrice: parseFloatCol(cols[19]),
			PermittedMinPrice: parseFloatCol(cols[20]),
			TotalShares:       parseFloatCol(cols[21]),
			YVal:              strings.TrimSpace(cols[22]),
			NAV:               parseFloatCol(cols[23]),
			MarketBoardCode:   boardCode,
			MarketFlow:        resolveMarketFlowTitle(flow),
			MarketBoard:       resolveMarketBoardTitle(flow, boardCode),
			Bids:              bids,
			Asks:              asks,
		})
	}

	return &MarketWatchOutput{
		Items: items,
		Meta: MetaInfo{
			Source:     "old.tsetmc.com/tsev2/data/MarketWatchPlus.aspx",
			FetchedAt:  time.Now().UTC().Format(time.RFC3339),
			PriceUnit:  "IRR",
			VolumeUnit: "SHARES",
			ValueUnit:  "IRR",
		},
	}, nil
}

func convertRawMarketWatch(raw []RawMarketWatchItem, sectors map[string]string) *MarketWatchOutput {
	items := make([]MarketWatchItem, 0, len(raw))
	for _, r := range raw {
		secCode := strings.TrimSpace(r.CSV)
		boardCode := strings.TrimSpace(r.CGrValCot)
		pe := parseAnyFloat(r.PE)
		if pe == 0 && r.EPS != 0 && r.PDV > 0 {
			pe = r.PDV / r.EPS
		}

		bids := make([]OrderBookLevel, 0, len(r.BLDs))
		asks := make([]OrderBookLevel, 0, len(r.BLDs))
		for _, ob := range r.BLDs {
			if ob.N <= 0 {
				continue
			}
			if ob.PMD > 0 || ob.QMD > 0 {
				bids = append(bids, OrderBookLevel{Level: ob.N, OrderCount: ob.ZMD, Volume: ob.QMD, Price: ob.PMD})
			}
			if ob.PMO > 0 || ob.QMO > 0 {
				asks = append(asks, OrderBookLevel{Level: ob.N, OrderCount: ob.ZMO, Volume: ob.QMO, Price: ob.PMO})
			}
		}
		if len(bids) == 0 && r.PMD > 0 {
			bids = append(bids, OrderBookLevel{Level: 1, Price: r.PMD})
		}
		if len(asks) == 0 && r.PMO > 0 {
			asks = append(asks, OrderBookLevel{Level: 1, Price: r.PMO})
		}
		sortOrderBookLevels(bids)
		sortOrderBookLevels(asks)

		items = append(items, MarketWatchItem{
			InsCode:           strings.TrimSpace(r.InsCode),
			ISIN:              strings.TrimSpace(r.InsID),
			Symbol:            normalizer.NormalizePersian(r.LVA),
			CompanyName:       normalizer.NormalizePersian(r.LVC),
			HEven:             r.HEven,
			FirstPrice:        r.PF,
			ClosePrice:        r.PCL,
			LastPrice:         r.PDV,
			TradesCount:       int64(r.ZTT),
			Volume:            int64(r.QTJ),
			Value:             r.QTC,
			MinPrice:          r.PMN,
			MaxPrice:          r.PMX,
			YesterdayPrice:    r.PY,
			EPS:               r.EPS,
			PE:                pe,
			BaseVolume:        int64(r.BV),
			Flow:              r.Flow,
			SectorCode:        secCode,
			SectorName:        lookupSectorName(sectors, secCode),
			PermittedMaxPrice: r.PMax,
			PermittedMinPrice: r.PMin,
			TotalShares:       r.ZTD,
			YVal:              strconv.Itoa(r.YVal),
			MarketBoardCode:   boardCode,
			MarketFlow:        resolveMarketFlowTitle(r.Flow),
			MarketBoard:       resolveMarketBoardTitle(r.Flow, boardCode),
			Bids:              bids,
			Asks:              asks,
		})
	}

	return &MarketWatchOutput{
		Items: items,
		Meta: MetaInfo{
			Source:     "cdn.tsetmc.com/api/ClosingPrice/GetMarketWatch",
			FetchedAt:  time.Now().UTC().Format(time.RFC3339),
			PriceUnit:  "IRR",
			VolumeUnit: "SHARES",
			ValueUnit:  "IRR",
		},
	}
}

func parseClientTypeAllCSV(payload string) map[string]ClientTypeAllItem {
	rows := strings.Split(payload, ";")
	out := make(map[string]ClientTypeAllItem, len(rows))
	for _, row := range rows {
		if row == "" {
			continue
		}
		cols := strings.Split(row, ",")
		if len(cols) < 9 {
			continue
		}
		insCode := strings.TrimSpace(cols[0])
		if insCode == "" {
			continue
		}
		out[insCode] = ClientTypeAllItem{
			InsCode:     insCode,
			BuyCountI:   parseIntCol(cols[1]),
			BuyCountN:   parseIntCol(cols[2]),
			BuyIVolume:  parseIntCol(cols[3]),
			BuyNVolume:  parseIntCol(cols[4]),
			SellCountI:  parseIntCol(cols[5]),
			SellCountN:  parseIntCol(cols[6]),
			SellIVolume: parseIntCol(cols[7]),
			SellNVolume: parseIntCol(cols[8]),
		}
	}
	return out
}

func sortOrderBookLevels(levels []OrderBookLevel) {
	if len(levels) > 1 {
		sort.Slice(levels, func(i, j int) bool {
			return levels[i].Level < levels[j].Level
		})
	}
}

func parseIntCol(s string) int64 {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0
	}
	if v, err := strconv.ParseInt(t, 10, 64); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(t, 64); err == nil {
		return int64(f)
	}
	return 0
}

func parseFloatCol(s string) float64 {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseAnyFloat(v any) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case string:
		return parseFloatCol(val)
	default:
		return 0
	}
}

func lookupSectorName(sectors map[string]string, code string) string {
	if len(sectors) == 0 || code == "" {
		return ""
	}
	if name, ok := sectors[code]; ok {
		return name
	}
	trimmed := strings.TrimLeft(code, "0")
	if trimmed != "" {
		if name, ok := sectors[trimmed]; ok {
			return name
		}
	}
	return ""
}

func resolveMarketFlowTitle(flow int) string {
	switch flow {
	case 1:
		return "بازار بورس"
	case 2:
		return "بازار فرابورس"
	case 4:
		return "بازار پایه فرابورس"
	default:
		return "سایر"
	}
}

func resolveMarketBoardTitle(flow int, boardCode string) string {
	switch boardCode {
	case "N1":
		return "تابلوی اصلی بورس"
	case "N2", "91", "1N":
		return "بازار دوم بورس"
	case "Z1":
		return "بازار اول فرابورس"
	case "1Z", "71", "19", "D1", "K2", "2Z":
		return "بازار دوم فرابورس"
	case "V1", "W1":
		return "بازار نوآفرین فرابورس"
	case "P1":
		return "پایه زرد فرابورس"
	case "C1", "P2":
		return "پایه نارنجی فرابورس"
	case "L1":
		return "پایه قرمز فرابورس"
	default:
		return resolveMarketFlowTitle(flow)
	}
}
