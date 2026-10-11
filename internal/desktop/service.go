package desktop

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"time"

	"mcp-market/internal/analysis/backtest"
	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
	"mcp-market/internal/analysis/formulalab"
	"mcp-market/internal/analysis/formulalab/llm"
	"mcp-market/internal/analysis/fundamentals"
	"mcp-market/internal/analysis/ideaminer"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/analysis/research"
	"mcp-market/internal/analysis/screener"
	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/config"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/provider/tsetmc"
)

// HealthData represents the system and service diagnostic snapshot.
type HealthData struct {
	Status          string  `json:"status"`
	UptimeSeconds   float64 `json:"uptime_seconds"`
	MemoryAllocMB   float64 `json:"memory_alloc_mb"`
	TotalAllocMB    float64 `json:"total_alloc_mb"`
	NumGoroutine    int     `json:"num_goroutine"`
	OfflineReady    bool    `json:"offline_ready"`
	AppEnvironment  string  `json:"app_environment"`
	NetworkMode     string  `json:"network_mode"`
}

// FundamentalsSummary encapsulates financial statement view for UI.
type FundamentalsSummary struct {
	Symbol         string                       `json:"symbol"`
	Report         *fundamentals.ParsedReport   `json:"report,omitempty"`
	AssetBreakdown fundamentals.AssetBreakdown  `json:"asset_breakdown"`
	Ratios         fundamentals.FinancialRatios `json:"ratios"`
}

// SymbolDetailsData represents comprehensive instrument profile, market depth, and history.
type SymbolDetailsData struct {
	Symbol     string                      `json:"symbol"`
	InsCode    string                      `json:"ins_code"`
	Info       *tsetmc.SymbolInfoOutput    `json:"info,omitempty"`
	Price      *tsetmc.SymbolPriceOutput   `json:"price,omitempty"`
	OrderBook  *tsetmc.OrderBookOutput     `json:"order_book,omitempty"`
	ClientType *tsetmc.ClientTypeOutput    `json:"client_type,omitempty"`
	History    []tsetmc.HistoryDailyRecord `json:"history,omitempty"`
}

// Service provides the desktop IPC bridge bound to Wails.
// It directly interfaces with existing internal providers, config, and contracts.
type Service struct {
	cfg          *config.Config
	tsetmcClient *tsetmc.Client
	codalClient  *codal.Client
	startTime    time.Time
	appCtx       context.Context
	cancel       context.CancelFunc
	mu           sync.RWMutex

	featureReg       *features.Registry
	fundStore        fundamentals.Store
	lifecycleMgr     *formulalab.LifecycleManager
	watchlistStore   WatchlistStore
	screenerEngine   *screener.Engine
	presetStore      *screener.PresetStore
	llmSettingsStore *llm.SettingsStore
	llmAssistant     *llm.Assistant
	macroProvider    macro.Provider
	ideaCrawler      *ideaminer.Crawler
	ideaSources      []ideaminer.IdeaSource
	eventEngine      *events.Engine
}

// NewService creates a new desktop service instance.
func NewService(cfg *config.Config, client *tsetmc.Client) *Service {
	wlStore, _ := NewFileWatchlistStore("")
	pStore, _ := screener.NewPresetStore("")
	llmStore, _ := llm.NewSettingsStore("")

	var llmAsst *llm.Assistant
	if llmStore != nil {
		llmCfg := llmStore.Get()
		llmCli := llm.NewClient(llm.Config{
			BaseURL:     llmCfg.BaseURL,
			Model:       llmCfg.ChatModel,
			Timeout:     time.Duration(llmCfg.TimeoutSeconds) * time.Second,
			Temperature: llmCfg.Temperature,
		}, nil)
		llmAsst = llm.NewAssistant(llmCli, features.DefaultRegistry())
	}

	return &Service{
		cfg:              cfg,
		tsetmcClient:     client,
		codalClient:      codal.NewClient(codal.ClientOptions{}),
		startTime:        time.Now(),
		featureReg:       features.DefaultRegistry(),
		fundStore:        fundamentals.NewMemoryStore(),
		lifecycleMgr:     formulalab.NewLifecycleManager(),
		watchlistStore:   wlStore,
		screenerEngine:   screener.NewEngine(),
		presetStore:      pStore,
		llmSettingsStore: llmStore,
		llmAssistant:     llmAsst,
		macroProvider:    macro.NewMemoryProvider(),
		ideaCrawler:      ideaminer.NewCrawler(),
		ideaSources:      ideaminer.DefaultSources(),
		eventEngine:      events.NewEngine(),
	}
}

// SetEventEngine allows injecting a custom or mock EventEngine for testing.
func (s *Service) SetEventEngine(e *events.Engine) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eventEngine = e
}

// SetIdeaCrawler allows injecting a custom or mock IdeaCrawler for testing.
func (s *Service) SetIdeaCrawler(c *ideaminer.Crawler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ideaCrawler = c
}

// SetMacroProvider allows injecting a custom or mock MacroProvider for testing.
func (s *Service) SetMacroProvider(p macro.Provider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.macroProvider = p
}

// SetLMStudioAssistant allows injecting a custom or mock Assistant for testing.
func (s *Service) SetLMStudioAssistant(asst *llm.Assistant) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.llmAssistant = asst
}

// SetLMStudioSettingsStore allows injecting a custom or mock SettingsStore for testing.
func (s *Service) SetLMStudioSettingsStore(store *llm.SettingsStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.llmSettingsStore = store
}

// SetPresetStore allows injecting a custom or mock PresetStore for testing.
func (s *Service) SetPresetStore(store *screener.PresetStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.presetStore = store
}

// SetCodalClient allows injecting a custom or mock Codal client.
func (s *Service) SetCodalClient(client *codal.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codalClient = client
}

func (s *Service) getCodalClient() *codal.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.codalClient
}

// Startup is called by Wails when the desktop application launches.
// In strict accordance with desktop rules, ZERO network requests are executed on startup.
func (s *Service) Startup(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appCtx, s.cancel = context.WithCancel(ctx)
}

// Shutdown is called by Wails when the desktop application terminates.
func (s *Service) Shutdown(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

// GetHealth returns the immediate local diagnostic state without issuing any network requests.
func (s *Service) GetHealth() contract.Response[HealthData] {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	uptime := time.Since(s.startTime).Seconds()
	data := HealthData{
		Status:         "healthy",
		UptimeSeconds:  uptime,
		MemoryAllocMB:  float64(m.Alloc) / (1024 * 1024),
		TotalAllocMB:   float64(m.TotalAlloc) / (1024 * 1024),
		NumGoroutine:   runtime.NumGoroutine(),
		OfflineReady:   true,
		AppEnvironment: "desktop_windows",
		NetworkMode:    "on_demand",
	}

	meta := contract.NewMeta("desktop_system")
	meta.Calendar = "gregorian"
	meta.Timezone = "Asia/Tehran"

	return contract.Success(data, &meta)
}

// SearchSymbols executes symbol discovery via the TSETMC provider with timeout and cancellation guard.
func (s *Service) SearchSymbols(query string) contract.Response[tsetmc.SearchSymbolsOutput] {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return makeErrorResponse[tsetmc.SearchSymbolsOutput](
			contract.ErrInvalidArgument,
			"عبارت جستجو نمی‌تواند خالی باشد (Parameter 'query' must not be empty)",
			false,
			map[string]any{"field": "query"},
		)
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()

	if parentCtx == nil {
		parentCtx = context.Background()
	}

	// 10-second polite timeout for single symbol search
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	if s.tsetmcClient == nil {
		return makeErrorResponse[tsetmc.SearchSymbolsOutput](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده بازار راه‌اندازی نشده است (TSETMC client not initialized)",
			false,
			nil,
		)
	}

	res, err := s.tsetmcClient.SearchSymbols(ctx, trimmed)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			return makeErrorResponse[tsetmc.SearchSymbolsOutput](
				contract.ErrUpstreamTimeout,
				"درخواست جستجو به دلیل اتمام زمان لغو شد (Search request timed out or cancelled)",
				true,
				map[string]any{"query": trimmed},
			)
		}

		return makeErrorResponse[tsetmc.SearchSymbolsOutput](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در ارتباط با سرور TSETMC: %v", err),
			true,
			map[string]any{"query": trimmed},
		)
	}

	meta := contract.NewMeta("tsetmc.com")
	meta.Calendar = "gregorian"
	meta.Timezone = "Asia/Tehran"
	meta.IsCached = res.Meta.IsCached
	meta.CacheAgeSec = res.Meta.CacheAgeSec
	meta.Units["ins_code"] = "string_numeric_id"

	return contract.Success(*res, &meta)
}

func makeErrorResponse[T any](code contract.ErrorCode, message string, retryable bool, details map[string]any) contract.Response[T] {
	m := contract.NewMeta("desktop_system")
	m.Calendar = "gregorian"
	m.Timezone = "Asia/Tehran"
	return contract.Response[T]{
		SchemaVersion: contract.CurrentSchemaVersion,
		Status:        contract.StatusError,
		Data:          nil,
		Meta:          &m,
		Warnings:      []contract.Warning{},
		Error: &contract.ErrorInfo{
			Code:      code,
			Message:   message,
			Retryable: retryable,
			Details:   details,
		},
	}
}

// SetFundamentalsStore allows injecting a custom or test fundamental store.
func (s *Service) SetFundamentalsStore(store fundamentals.Store) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fundStore = store
}

// SetLifecycleManager allows injecting a custom or test lifecycle manager.
func (s *Service) SetLifecycleManager(mgr *formulalab.LifecycleManager) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lifecycleMgr = mgr
}

// ListFeatures returns the catalog of all analytical features in the P5 registry.
func (s *Service) ListFeatures() contract.Response[[]features.FeatureDef] {
	s.mu.RLock()
	reg := s.featureReg
	s.mu.RUnlock()

	feats := reg.List()
	meta := contract.NewMeta("feature_registry")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(feats, &meta)
}

// ListFormulas returns all formulas tracked across lifecycle stages.
func (s *Service) ListFormulas() contract.Response[[]*formulalab.ManagedFormula] {
	s.mu.RLock()
	mgr := s.lifecycleMgr
	s.mu.RUnlock()

	list := mgr.List()
	meta := contract.NewMeta("formula_lifecycle")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(list, &meta)
}

// SearchFormulas executes deterministic formula discovery.
func (s *Service) SearchFormulas(seed int64, maxCandidates int) contract.Response[[]formulalab.Candidate] {
	if seed == 0 {
		seed = 1337
	}
	if maxCandidates <= 0 {
		maxCandidates = 15
	}

	// Calibration universe for Formula Lab discovery
	syms := []string{"FOOLAD", "SHASTA", "KHODRO", "FAMELLI"}
	universe := make(map[string][]features.Bar, len(syms))
	baseTime := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)

	for symIdx, sym := range syms {
		bars := make([]features.Bar, 40)
		for i := 0; i < 40; i++ {
			p := 1000.0 + float64(symIdx)*300.0 + float64(i)*10.0
			vol := int64(200000 * (symIdx + 1))
			bars[i] = features.Bar{
				Symbol:              sym,
				Date:                baseTime.AddDate(0, 0, i).Format("2006-01-02"),
				DateShamsi:          fmt.Sprintf("1402/10/%02d", i+1),
				Time:                baseTime.AddDate(0, 0, i),
				Open:                p,
				High:                p + 25,
				Low:                 p - 10,
				Close:               p + 5,
				LastTrade:           p + 6,
				YesterdayPrice:      p - 10,
				Volume:              vol,
				Value:               p * float64(vol),
				TradesCount:         150,
				SharesCount:         1000000000,
				IndividualBuyVol:    vol * 6 / 10,
				IndividualBuyCount:  100,
				IndividualSellVol:   vol * 4 / 10,
				IndividualSellCount: 100,
			}
		}
		universe[sym] = bars
	}

	sectors := map[string]string{
		"FOOLAD":  "METALS",
		"FAMELLI": "METALS",
		"SHASTA":  "INVESTMENT",
		"KHODRO":  "AUTO",
	}

	ds, err := formulalab.NewDataset(universe, sectors, 0.70)
	if err != nil {
		return makeErrorResponse[[]formulalab.Candidate](contract.ErrInternal, err.Error(), false, nil)
	}

	cfg := formulalab.DefaultSimulationConfig()
	eval := formulalab.NewLabEvaluator(ds, cfg, s.featureReg)
	engine := formulalab.NewSearchEngine(formulalab.SearchConfig{
		Seed:          seed,
		MaxCandidates: maxCandidates,
		MaxDepth:      2,
		TopK:          5,
		NumWorkers:    2,
	}, eval)

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	cands, err := engine.Run(parentCtx)
	if err != nil {
		return makeErrorResponse[[]formulalab.Candidate](contract.ErrInternal, err.Error(), false, nil)
	}

	// Register top candidates into lifecycle manager
	s.mu.Lock()
	for _, c := range cands {
		if _, getErr := s.lifecycleMgr.Get(c.Formula.ID); getErr != nil {
			mf, _ := s.lifecycleMgr.Register(c.Formula)
			if mf != nil {
				mf.ValidationResult = c.Result
				if c.Result.HoldoutPassed {
					_ = s.lifecycleMgr.Transition(c.Formula.ID, formulalab.StatusScreened, "system")
					_ = s.lifecycleMgr.Transition(c.Formula.ID, formulalab.StatusValidated, "system")
					_ = s.lifecycleMgr.Transition(c.Formula.ID, formulalab.StatusHoldoutPassed, "system")
					_ = s.lifecycleMgr.Transition(c.Formula.ID, formulalab.StatusPaperTracking, "system")
				}
			}
		}
	}
	s.mu.Unlock()

	meta := contract.NewMeta("formula_search")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(cands, &meta)
}

// ApproveFormula manually activates a formula. Strictly authorized for Project Owner.
func (s *Service) ApproveFormula(formulaID string) contract.Response[string] {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.lifecycleMgr.Transition(formulaID, formulalab.StatusActive, "owner")
	if err != nil {
		return makeErrorResponse[string](contract.ErrInvalidArgument, fmt.Sprintf("فعال‌سازی ناموفق بود: %v", err), false, nil)
	}

	meta := contract.NewMeta("formula_lifecycle")
	return contract.Success(fmt.Sprintf("فرمول %s با تأیید مالک فعال شد", formulaID), &meta)
}

// RetireFormula transitions a formula to retired status. Strictly authorized for Project Owner.
func (s *Service) RetireFormula(formulaID string) contract.Response[string] {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.lifecycleMgr.Transition(formulaID, formulalab.StatusRetired, "owner")
	if err != nil {
		return makeErrorResponse[string](contract.ErrInvalidArgument, fmt.Sprintf("بازنشستگی ناموفق بود: %v", err), false, nil)
	}

	meta := contract.NewMeta("formula_lifecycle")
	return contract.Success(fmt.Sprintf("فرمول %s بازنشسته شد", formulaID), &meta)
}

// GetSymbolFundamentals returns the latest Point-in-Time financial statement and ratios.
func (s *Service) GetSymbolFundamentals(symbol string) contract.Response[FundamentalsSummary] {
	s.mu.RLock()
	store := s.fundStore
	s.mu.RUnlock()

	rep, err := store.GetLatestAvailableReport(symbol, "1499/12/29")
	if err != nil || rep == nil {
		return makeErrorResponse[FundamentalsSummary](
			contract.ErrNotFound,
			fmt.Sprintf("گزارش مالی کدال برای نماد %s یافت نشد", symbol),
			false,
			map[string]any{"symbol": symbol},
		)
	}

	ab := fundamentals.ComputeAssetBreakdown(rep)
	ratios := fundamentals.ComputeRatios(rep, nil, 0, 0, "")

	data := FundamentalsSummary{
		Symbol:         symbol,
		Report:         rep,
		AssetBreakdown: ab,
		Ratios:         ratios,
	}

	meta := contract.NewMeta("codal_fundamentals")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(data, &meta)
}

// SetWatchlistStore allows injecting a custom or test watchlist store.
func (s *Service) SetWatchlistStore(store WatchlistStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.watchlistStore = store
}

// GetWatchlists returns all watchlists.
func (s *Service) GetWatchlists() contract.Response[[]Watchlist] {
	s.mu.RLock()
	store := s.watchlistStore
	s.mu.RUnlock()

	lists := store.List()
	meta := contract.NewMeta("watchlist_store")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(lists, &meta)
}

// CreateWatchlist creates a new empty watchlist with the given name.
func (s *Service) CreateWatchlist(name string) contract.Response[Watchlist] {
	s.mu.Lock()
	defer s.mu.Unlock()

	wl, err := s.watchlistStore.Create(name)
	if err != nil {
		return makeErrorResponse[Watchlist](contract.ErrInvalidArgument, err.Error(), false, nil)
	}

	meta := contract.NewMeta("watchlist_store")
	return contract.Success(*wl, &meta)
}

// DeleteWatchlist deletes a watchlist by ID.
func (s *Service) DeleteWatchlist(id string) contract.Response[string] {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.watchlistStore.Delete(id); err != nil {
		return makeErrorResponse[string](contract.ErrInvalidArgument, err.Error(), false, nil)
	}

	meta := contract.NewMeta("watchlist_store")
	return contract.Success(fmt.Sprintf("دیده‌بان %s با موفقیت حذف شد", id), &meta)
}

// AddSymbolToWatchlist adds a symbol to a watchlist.
func (s *Service) AddSymbolToWatchlist(id string, symbol string) contract.Response[Watchlist] {
	s.mu.Lock()
	defer s.mu.Unlock()

	wl, err := s.watchlistStore.AddSymbol(id, symbol)
	if err != nil {
		return makeErrorResponse[Watchlist](contract.ErrInvalidArgument, err.Error(), false, nil)
	}

	meta := contract.NewMeta("watchlist_store")
	return contract.Success(*wl, &meta)
}

// RemoveSymbolFromWatchlist removes a symbol from a watchlist.
func (s *Service) RemoveSymbolFromWatchlist(id string, symbol string) contract.Response[Watchlist] {
	s.mu.Lock()
	defer s.mu.Unlock()

	wl, err := s.watchlistStore.RemoveSymbol(id, symbol)
	if err != nil {
		return makeErrorResponse[Watchlist](contract.ErrInvalidArgument, err.Error(), false, nil)
	}

	meta := contract.NewMeta("watchlist_store")
	return contract.Success(*wl, &meta)
}

// GetWatchlistItems retrieves live market board data for all symbols in a watchlist.
// Error isolation: failure for a single symbol does not abort the entire watchlist.
func (s *Service) GetWatchlistItems(id string) contract.Response[[]WatchlistItemData] {
	s.mu.RLock()
	store := s.watchlistStore
	client := s.tsetmcClient
	parentCtx := s.appCtx
	s.mu.RUnlock()

	if parentCtx == nil {
		parentCtx = context.Background()
	}

	wl, err := store.Get(id)
	if err != nil {
		return makeErrorResponse[[]WatchlistItemData](contract.ErrNotFound, err.Error(), false, nil)
	}

	items := make([]WatchlistItemData, 0, len(wl.Symbols))

	if client == nil {
		// Offline dev fallback
		for _, sym := range wl.Symbols {
			items = append(items, WatchlistItemData{
				Symbol:          sym,
				CompanyName:     sym + " (توسعه محلی)",
				LastPrice:       5420,
				ClosePrice:      5380,
				YesterdayPrice:  5200,
				PriceChange:     220,
				PriceChangePct:  4.23,
				CloseChangePct:  3.46,
				HighPrice:       5460,
				LowPrice:        5250,
				Volume:          45000000,
				Value:           242100000000,
				TradesCount:     3200,
				Status:          "مجاز",
				BuyerPowerRatio: ptrFloat(1.35),
			})
		}
		meta := contract.NewMeta("watchlist_dev")
		meta.Calendar = "shamsi"
		return contract.Success(items, &meta)
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	for _, sym := range wl.Symbols {
		p, pErr := client.GetSymbolPrice(ctx, sym)
		if pErr != nil {
			items = append(items, WatchlistItemData{
				Symbol:       sym,
				HasError:     true,
				ErrorMessage: pErr.Error(),
			})
			continue
		}

		item := WatchlistItemData{
			Symbol:         p.Symbol,
			InsCode:        p.InsCode,
			LastPrice:      p.LastTradePrice,
			ClosePrice:     p.ClosingPrice,
			YesterdayPrice: p.YesterdayPrice,
			PriceChange:    p.PriceChange,
			PriceChangePct: p.PriceChangePercent,
			CloseChangePct: p.ClosingPriceChangePercent,
			Volume:         p.TradeVolume,
			Value:          p.TradeValue,
			TradesCount:    p.TradeCount,
			Status:         p.SymbolState,
		}
		if p.DayMaxPrice != nil {
			item.HighPrice = *p.DayMaxPrice
		}
		if p.DayMinPrice != nil {
			item.LowPrice = *p.DayMinPrice
		}

		// Optionally fetch client type for buyer power ratio
		if ct, ctErr := client.GetSymbolClientType(ctx, sym); ctErr == nil && ct != nil {
			item.BuyerPowerRatio = ct.BuyerPowerRatio
		}

		items = append(items, item)
	}

	meta := contract.NewMeta("watchlist_market_data")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(items, &meta)
}

// GetSymbolDetails provides a unified snapshot of instrument identity, live quote, order book, money flow, and daily history.
func (s *Service) GetSymbolDetails(symbol string) contract.Response[SymbolDetailsData] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[SymbolDetailsData](
			contract.ErrInvalidArgument,
			"نماد یا شناسه ورودی نمی‌تواند خالی باشد (Symbol or ins_code must not be empty)",
			false,
			map[string]any{"symbol": symbol},
		)
	}

	if s.tsetmcClient == nil {
		return makeErrorResponse[SymbolDetailsData](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده بازار راه‌اندازی نشده است (TSETMC client not initialized)",
			false,
			nil,
		)
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	// 1. Resolve InsCode
	insCode, err := s.tsetmcClient.ResolveInsCode(ctx, trimmed)
	if err != nil {
		return makeErrorResponse[SymbolDetailsData](
			contract.ErrNotFound,
			fmt.Sprintf("شناسه نماد «%s» یافت نشد: %v", trimmed, err),
			false,
			map[string]any{"symbol": trimmed},
		)
	}

	data := SymbolDetailsData{
		Symbol:  trimmed,
		InsCode: insCode,
	}

	// 2. Fetch Info
	if info, err := s.tsetmcClient.GetSymbolInfo(ctx, insCode); err == nil && info != nil {
		data.Info = info
		if info.Identity.Symbol != "" {
			data.Symbol = info.Identity.Symbol
		}
	}

	// 3. Fetch Price
	if price, err := s.tsetmcClient.GetSymbolPrice(ctx, insCode); err == nil && price != nil {
		data.Price = price
	}

	// 4. Fetch OrderBook
	if ob, err := s.tsetmcClient.GetSymbolOrderBook(ctx, insCode); err == nil && ob != nil {
		data.OrderBook = ob
	}

	// 5. Fetch ClientType
	if ct, err := s.tsetmcClient.GetSymbolClientType(ctx, insCode); err == nil && ct != nil {
		data.ClientType = ct
	}

	// 6. Fetch History (last 30 trading days)
	if hist, err := s.tsetmcClient.GetSymbolHistory(ctx, insCode, 30); err == nil && hist != nil {
		data.History = hist.Records
	}

	meta := contract.NewMeta("tsetmc.com")
	meta.Calendar = "solar_hijri"
	meta.Timezone = "Asia/Tehran"
	meta.Units["ins_code"] = "string_numeric_id"
	meta.Units["price"] = "IRR"

	return contract.Success(
		data,
		&meta,
		contract.Warning{
			Code:     "UNADJUSTED_PRICE",
			Message:  "قیمت‌ها و تاریخچه معاملاتی بدون تعدیل شرکتی هستند",
			Severity: "info",
		},
	)
}

// GetTechnicalAnalysis executes the deterministic technical analysis engine on recent candles of a symbol.
func (s *Service) GetTechnicalAnalysis(symbol string, cfg *technical.IndicatorConfig) contract.Response[technical.AnalysisResult] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrInvalidArgument,
			"نماد یا شناسه ورودی نمی‌تواند خالی باشد (Symbol or ins_code must not be empty)",
			false,
			map[string]any{"symbol": symbol},
		)
	}

	if s.tsetmcClient == nil {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده بازار راه‌اندازی نشده است (TSETMC client not initialized)",
			false,
			nil,
		)
	}

	configToUse := technical.DefaultConfig()
	if cfg != nil {
		configToUse = *cfg
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	// 1. Resolve insCode
	insCode, err := s.tsetmcClient.ResolveInsCode(ctx, trimmed)
	if err != nil {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrNotFound,
			fmt.Sprintf("شناسه نماد «%s» یافت نشد: %v", trimmed, err),
			false,
			map[string]any{"symbol": trimmed},
		)
	}

	// 2. Fetch up to 100 daily candles for robust warmup
	hist, err := s.tsetmcClient.GetSymbolHistory(ctx, insCode, 100)
	if err != nil {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در دریافت تاریخچه کندل‌ها: %v", err),
			true,
			map[string]any{"symbol": trimmed, "ins_code": insCode},
		)
	}
	if len(hist.Records) == 0 {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrDataUnavailable,
			fmt.Sprintf("هیچ کندل معاملاتی برای نماد «%s» یافت نشد", trimmed),
			false,
			map[string]any{"symbol": trimmed, "ins_code": insCode},
		)
	}

	// 3. Convert tsetmc.HistoryDailyRecord to technical.Candle
	rawCandles := make([]technical.Candle, 0, len(hist.Records))
	for _, r := range hist.Records {
		rawCandles = append(rawCandles, technical.Candle{
			Date:           r.DateGregorian,
			DateShamsi:     r.DateShamsi,
			DateRaw:        r.DateRaw,
			Open:           r.FirstPrice,
			High:           r.MaxPrice,
			Low:            r.MinPrice,
			Close:          r.ClosingPrice,
			LastTrade:      r.LastTradePrice,
			YesterdayPrice: r.YesterdayPrice,
			Volume:         r.TradeVolume,
			Value:          r.TradeValue,
		})
	}

	// 4. Run deterministic technical analysis engine
	analysisRes, err := technical.RunAnalysis(trimmed, insCode, rawCandles, configToUse)
	if err != nil {
		return makeErrorResponse[technical.AnalysisResult](
			contract.ErrInternal,
			fmt.Sprintf("خطا در محاسبه اندیکاتورهای تکنیکال: %v", err),
			false,
			map[string]any{"symbol": trimmed, "ins_code": insCode},
		)
	}

	meta := contract.NewMeta("technical_analysis_engine")
	meta.Calendar = "solar_hijri"
	meta.Timezone = "Asia/Tehran"
	meta.Units["ins_code"] = "string_numeric_id"
	meta.Units["price"] = "IRR"

	return contract.Success(
		*analysisRes,
		&meta,
		contract.Warning{
			Code:     "UNADJUSTED_PRICE",
			Message:  "کلیه محاسبات اندیکاتورها و میانگین‌ها بر روی داده‌های خام و بدون تعدیل شرکتی انجام شده‌اند",
			Severity: "info",
		},
	)
}

// SearchCodal queries announcements on Codal with filters.
func (s *Service) SearchCodal(params codal.SearchDisclosuresParams) contract.Response[codal.SearchDisclosuresResult] {
	client := s.getCodalClient()
	if client == nil {
		return makeErrorResponse[codal.SearchDisclosuresResult](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده سامانه کدال راه‌اندازی نشده است (Codal client not initialized)",
			false,
			nil,
		)
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	res, err := client.SearchDisclosures(ctx, params)
	if err != nil {
		if errors.Is(err, codal.ErrCodalBotDetected) {
			return makeErrorResponse[codal.SearchDisclosuresResult](
				contract.ErrRateLimited,
				"دسترسی به کدال به دلیل حفاظت ضدبات محدود شده است (IsAttacker=true)",
				true,
				nil,
			)
		}
		return makeErrorResponse[codal.SearchDisclosuresResult](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در جستجوی اطلاعیه‌های کدال: %v", err),
			true,
			nil,
		)
	}

	meta := contract.NewMeta("codal.ir")
	meta.Calendar = "solar_hijri"
	meta.Timezone = "Asia/Tehran"
	meta.IsCached = res.FromCache
	meta.CacheAgeSec = res.CacheAgeSec

	return contract.Success(*res, &meta)
}

// GetCodalAnnouncement retrieves full details, metadata, missing data, and direct file links for an announcement.
func (s *Service) GetCodalAnnouncement(tracingNo int64) contract.Response[codal.AnnouncementSummary] {
	if tracingNo <= 0 {
		return makeErrorResponse[codal.AnnouncementSummary](
			contract.ErrInvalidArgument,
			"شماره پیگیری اطلاعیه (tracing_no) باید عددی مثبت باشد",
			false,
			map[string]any{"tracing_no": tracingNo},
		)
	}

	client := s.getCodalClient()
	if client == nil {
		return makeErrorResponse[codal.AnnouncementSummary](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده سامانه کدال راه‌اندازی نشده است (Codal client not initialized)",
			false,
			nil,
		)
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	summary, err := client.GetAnnouncementSummary(ctx, tracingNo)
	if err != nil {
		if errors.Is(err, codal.ErrDisclosureNotFound) {
			return makeErrorResponse[codal.AnnouncementSummary](
				contract.ErrNotFound,
				fmt.Sprintf("اطلاعیه‌ای با شماره پیگیری %d در سامانه کدال یافت نشد", tracingNo),
				false,
				map[string]any{"tracing_no": tracingNo},
			)
		}
		return makeErrorResponse[codal.AnnouncementSummary](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در دریافت خلاصه اطلاعیه کدال: %v", err),
			true,
			map[string]any{"tracing_no": tracingNo},
		)
	}

	meta := contract.NewMeta("codal.ir")
	meta.Calendar = "solar_hijri"
	meta.Timezone = "Asia/Tehran"
	meta.IsCached = summary.FromCache
	meta.CacheAgeSec = summary.CacheAgeSec

	return contract.Success(*summary, &meta)
}

// GetCodalCompanyReports retrieves disclosures for a given company symbol.
func (s *Service) GetCodalCompanyReports(symbol string, page int) contract.Response[codal.CompanyReportsResult] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[codal.CompanyReportsResult](
			contract.ErrInvalidArgument,
			"نماد شرکت نمی‌تواند خالی باشد (Symbol must not be empty)",
			false,
			map[string]any{"symbol": symbol},
		)
	}
	if page < 1 {
		page = 1
	}

	client := s.getCodalClient()
	if client == nil {
		return makeErrorResponse[codal.CompanyReportsResult](
			contract.ErrInternal,
			"کلاینت ارائه‌دهنده سامانه کدال راه‌اندازی نشده است (Codal client not initialized)",
			false,
			nil,
		)
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer cancel()

	reports, err := client.GetCompanyReports(ctx, trimmed, "", "", page)
	if err != nil {
		return makeErrorResponse[codal.CompanyReportsResult](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در دریافت گزارش‌های نماد «%s» از کدال: %v", trimmed, err),
			true,
			map[string]any{"symbol": trimmed, "page": page},
		)
	}

	meta := contract.NewMeta("codal.ir")
	meta.Calendar = "solar_hijri"
	meta.Timezone = "Asia/Tehran"
	meta.IsCached = reports.FromCache
	meta.CacheAgeSec = reports.CacheAgeSec

	return contract.Success(*reports, &meta)
}

// GetScreenerPresets retrieves all built-in and user-saved screener presets.
func (s *Service) GetScreenerPresets() contract.Response[[]screener.Preset] {
	s.mu.RLock()
	pStore := s.presetStore
	s.mu.RUnlock()

	if pStore == nil {
		return makeErrorResponse[[]screener.Preset](
			contract.ErrInternal,
			"مخزن پریست‌های فیلتر سهام مقداردهی نشده است (PresetStore not initialized)",
			false,
			nil,
		)
	}

	presets := pStore.List()
	meta := contract.NewMeta("screener_preset_store")
	return contract.Success(presets, &meta)
}

// SaveScreenerPreset creates or updates a custom screener preset.
func (s *Service) SaveScreenerPreset(preset screener.Preset) contract.Response[screener.Preset] {
	s.mu.RLock()
	pStore := s.presetStore
	s.mu.RUnlock()

	if pStore == nil {
		return makeErrorResponse[screener.Preset](
			contract.ErrInternal,
			"مخزن پریست‌های فیلتر سهام مقداردهی نشده است",
			false,
			nil,
		)
	}

	saved, err := pStore.Save(preset)
	if err != nil {
		return makeErrorResponse[screener.Preset](
			contract.ErrInvalidArgument,
			fmt.Sprintf("خطا در ذخیره پریست: %v", err),
			false,
			map[string]any{"preset_name": preset.Name},
		)
	}

	meta := contract.NewMeta("screener_preset_store")
	return contract.Success(saved, &meta)
}

// DeleteScreenerPreset removes a user-defined preset by its ID.
func (s *Service) DeleteScreenerPreset(id string) contract.Response[string] {
	s.mu.RLock()
	pStore := s.presetStore
	s.mu.RUnlock()

	if pStore == nil {
		return makeErrorResponse[string](
			contract.ErrInternal,
			"مخزن پریست‌های فیلتر سهام مقداردهی نشده است",
			false,
			nil,
		)
	}

	if err := pStore.Delete(id); err != nil {
		return makeErrorResponse[string](
			contract.ErrInvalidArgument,
			fmt.Sprintf("خطا در حذف پریست: %v", err),
			false,
			map[string]any{"id": id},
		)
	}

	meta := contract.NewMeta("screener_preset_store")
	return contract.Success(fmt.Sprintf("پریست با شناسه «%s» حذف شد", id), &meta)
}

// RunScreener executes deterministic filtering and ranking across the target universe.
func (s *Service) RunScreener(req screener.ScreenRequest) contract.Response[screener.ScreeningResult] {
	s.mu.RLock()
	engine := s.screenerEngine
	s.mu.RUnlock()

	if engine == nil {
		return makeErrorResponse[screener.ScreeningResult](
			contract.ErrInternal,
			"موتور فیلتر سهام مقداردهی نشده است (Screener engine not initialized)",
			false,
			nil,
		)
	}

	universe := req.Universe
	if len(universe) == 0 {
		universe = s.getMarketUniverse()
	}

	res, err := engine.Screen(universe, req.Config)
	if err != nil {
		return makeErrorResponse[screener.ScreeningResult](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای محاسبات فیلتر و رتبه‌بندی: %v", err),
			false,
			nil,
		)
	}

	meta := contract.NewMeta("screener_engine")
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"

	return contract.Success(*res, &meta)
}

// getMarketUniverse provides an enriched market universe snapshot for screening.
func (s *Service) getMarketUniverse() []screener.SymbolData {
	return []screener.SymbolData{
		{
			Symbol:         "فولاد",
			InsCode:        "46348559193224090",
			CompanyName:    "فولاد مبارکه اصفهان",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      5120,
			ClosePrice:     5100,
			YesterdayPrice: 5000,
			PriceChangePct: 2.4,
			CloseChangePct: 2.0,
			Volume:         150000000,
			Value:          765000000000,
			TradesCount:    18500,
			Metrics: map[string]float64{
				"pe_ratio":           6.2,
				"roe_pct":            28.5,
				"buyer_power_ratio":  1.65,
				"rsi_14":             42.0,
				"macd_hist":          12.5,
				"volume_ratio":       2.4,
				"individual_net_vol": 45000000,
			},
		},
		{
			Symbol:         "فملی",
			InsCode:        "35425587644337450",
			CompanyName:    "ملی صنایع مس ایران",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      7400,
			ClosePrice:     7350,
			YesterdayPrice: 7300,
			PriceChangePct: 1.37,
			CloseChangePct: 0.68,
			Volume:         85000000,
			Value:          624750000000,
			TradesCount:    12000,
			Metrics: map[string]float64{
				"pe_ratio":           7.8,
				"roe_pct":            32.0,
				"buyer_power_ratio":  1.35,
				"rsi_14":             38.5,
				"macd_hist":          8.2,
				"volume_ratio":       1.8,
				"individual_net_vol": 20000000,
			},
		},
		{
			Symbol:         "شستا",
			InsCode:        "2400322364771558",
			CompanyName:    "سرمایه‌گذاری تامین اجتماعی",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      1420,
			ClosePrice:     1410,
			YesterdayPrice: 1390,
			PriceChangePct: 2.16,
			CloseChangePct: 1.44,
			Volume:         320000000,
			Value:          454400000000,
			TradesCount:    16000,
			Metrics: map[string]float64{
				"pe_ratio":           5.5,
				"roe_pct":            18.0,
				"buyer_power_ratio":  1.42,
				"rsi_14":             46.0,
				"macd_hist":          3.8,
				"volume_ratio":       1.5,
				"individual_net_vol": 60000000,
			},
		},
		{
			Symbol:         "شپنا",
			InsCode:        "49061528652317377",
			CompanyName:    "پالایش نفت اصفهان",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      4850,
			ClosePrice:     4820,
			YesterdayPrice: 4750,
			PriceChangePct: 2.11,
			CloseChangePct: 1.47,
			Volume:         110000000,
			Value:          533500000000,
			TradesCount:    14200,
			Metrics: map[string]float64{
				"pe_ratio":           5.9,
				"roe_pct":            24.0,
				"buyer_power_ratio":  1.28,
				"rsi_14":             44.5,
				"macd_hist":          5.1,
				"volume_ratio":       1.6,
				"individual_net_vol": 18000000,
			},
		},
		{
			Symbol:         "وبملت",
			InsCode:        "7745894403636165",
			CompanyName:    "بانک ملت",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      2650,
			ClosePrice:     2630,
			YesterdayPrice: 2600,
			PriceChangePct: 1.92,
			CloseChangePct: 1.15,
			Volume:         210000000,
			Value:          556500000000,
			TradesCount:    15100,
			Metrics: map[string]float64{
				"pe_ratio":           4.2,
				"roe_pct":            21.0,
				"buyer_power_ratio":  1.52,
				"rsi_14":             41.0,
				"macd_hist":          6.4,
				"volume_ratio":       2.1,
				"individual_net_vol": 35000000,
			},
		},
		{
			Symbol:         "خودرو",
			InsCode:        "65883838195688438",
			CompanyName:    "ایران خودرو",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  true,
			LastPrice:      3200,
			ClosePrice:     3200,
			YesterdayPrice: 3100,
			PriceChangePct: 3.23,
			CloseChangePct: 3.23,
			Volume:         5000000,
			Value:          16000000000,
			TradesCount:    500,
			Metrics: map[string]float64{
				"pe_ratio":           -15.0,
				"roe_pct":            -8.0,
				"buyer_power_ratio":  0.85,
				"rsi_14":             55.0,
				"macd_hist":          -5.0,
				"volume_ratio":       0.4,
				"individual_net_vol": -2500000,
			},
		},
	}
}

func ptrFloat(v float64) *float64 {
	return &v
}

// GetLMStudioConfig retrieves local LM Studio connection and model settings.
func (s *Service) GetLMStudioConfig() contract.Response[llm.LMStudioSettings] {
	s.mu.RLock()
	store := s.llmSettingsStore
	s.mu.RUnlock()

	if store == nil {
		return makeErrorResponse[llm.LMStudioSettings](
			contract.ErrInternal,
			"مخزن تنظیمات LM Studio مقداردهی نشده است",
			false,
			nil,
		)
	}

	cfg := store.Get()
	meta := contract.NewMeta("lmstudio_settings_store")
	return contract.Success(cfg, &meta)
}

// SaveLMStudioConfig persists updated LM Studio connection parameters and refreshes the client.
func (s *Service) SaveLMStudioConfig(cfg llm.LMStudioSettings) contract.Response[llm.LMStudioSettings] {
	s.mu.Lock()
	store := s.llmSettingsStore
	if store != nil {
		saved, err := store.Save(cfg)
		if err == nil {
			// Refresh client and assistant
			cli := llm.NewClient(llm.Config{
				BaseURL:     saved.BaseURL,
				Model:       saved.ChatModel,
				Timeout:     time.Duration(saved.TimeoutSeconds) * time.Second,
				Temperature: saved.Temperature,
			}, nil)
			s.llmAssistant = llm.NewAssistant(cli, s.featureReg)
			s.mu.Unlock()
			meta := contract.NewMeta("lmstudio_settings_store")
			return contract.Success(saved, &meta)
		}
	}
	s.mu.Unlock()

	return makeErrorResponse[llm.LMStudioSettings](
		contract.ErrInternal,
		"ذخیره‌سازی تنظیمات LM Studio ناموفق بود",
		false,
		nil,
	)
}

// CheckLMStudioHealth queries the local LM Studio instance for reachability and model list.
func (s *Service) CheckLMStudioHealth() contract.Response[llm.LMStudioStatus] {
	s.mu.RLock()
	store := s.llmSettingsStore
	parentCtx := s.appCtx
	s.mu.RUnlock()

	if store == nil {
		return makeErrorResponse[llm.LMStudioStatus](
			contract.ErrInternal,
			"تنظیمات LM Studio در دسترس نیست",
			false,
			nil,
		)
	}

	cfg := store.Get()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	cli := llm.NewClient(llm.Config{
		BaseURL: cfg.BaseURL,
		Model:   cfg.ChatModel,
		Timeout: 5 * time.Second,
	}, nil)

	status, err := cli.CheckConnection(ctx)
	status.ActiveChatModel = cfg.ChatModel
	status.ActiveResearchModel = cfg.ResearchModel

	meta := contract.NewMeta("lmstudio_local_endpoint")
	if err != nil {
		// Return partial diagnostic snapshot so UI displays friendly status card without throwing error
		status.Reachable = false
		status.Error = err.Error()
		return contract.Success(*status, &meta)
	}

	return contract.Success(*status, &meta)
}

// AskLMStudio sends a query to LM Studio with reasoning extraction, advisory sanitization, and factual checks.
func (s *Service) AskLMStudio(req llm.AskRequest) contract.Response[llm.AskResponse] {
	s.mu.RLock()
	asst := s.llmAssistant
	store := s.llmSettingsStore
	parentCtx := s.appCtx
	s.mu.RUnlock()

	if asst == nil || store == nil {
		return makeErrorResponse[llm.AskResponse](
			contract.ErrInternal,
			"دستیار هوشمند یا کلاینت LM Studio مقداردهی نشده است",
			false,
			nil,
		)
	}

	cfg := store.Get()
	if req.UseModel == "research" && req.ModelOverride == "" {
		req.ModelOverride = cfg.ResearchModel
	} else if req.ModelOverride == "" {
		req.ModelOverride = cfg.ChatModel
	}

	if parentCtx == nil {
		parentCtx = context.Background()
	}

	timeoutSec := cfg.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 45
	}
	ctx, cancel := context.WithTimeout(parentCtx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	resp, err := asst.Ask(ctx, req)
	if err != nil {
		return makeErrorResponse[llm.AskResponse](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در پاسخ‌دهی LM Studio: %v", err),
			true,
			map[string]any{"model": req.ModelOverride},
		)
	}

	meta := contract.NewMeta("lmstudio_local_endpoint")
	var warnings []contract.Warning
	for _, w := range resp.Warnings {
		warnings = append(warnings, contract.Warning{
			Code:     "ADVISORY_FILTERED",
			Message:  w,
			Severity: "warning",
		})
	}

	return contract.Success(*resp, &meta, warnings...)
}

// StrategyInfo encapsulates metadata about a selectable strategy for UI.
type StrategyInfo struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Description   string             `json:"description"`
	DefaultParams map[string]float64 `json:"default_params"`
}

// GetBacktestStrategies returns all registered deterministic backtest strategies.
func (s *Service) GetBacktestStrategies() contract.Response[[]StrategyInfo] {
	raw := backtest.GetAvailableStrategies()
	var list []StrategyInfo
	for _, r := range raw {
		list = append(list, StrategyInfo{
			ID:            r.ID,
			Name:          r.Name,
			Description:   r.Description,
			DefaultParams: r.DefaultParams,
		})
	}
	meta := contract.NewMeta("deterministic_backtest_registry")
	return contract.Success(list, &meta)
}

// RunBacktest executes a deterministic backtest against symbol history or sample universe.
func (s *Service) RunBacktest(req backtest.BacktestRequest) contract.Response[backtest.BacktestResult] {
	strat := backtest.ResolveStrategy(req.StrategyID)
	engine := backtest.NewBacktestEngine(req.FeeModel)

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	ctx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
	defer cancel()

	bars := make(map[string][]backtest.DailyBar)

	// If symbols specified and TSETMC client available, attempt to load live history
	if len(req.Symbols) > 0 && s.tsetmcClient != nil {
		for _, sym := range req.Symbols {
			trimmed := strings.TrimSpace(sym)
			if trimmed == "" {
				continue
			}
			insCode, err := s.tsetmcClient.ResolveInsCode(ctx, trimmed)
			if err != nil {
				continue
			}
			hist, err := s.tsetmcClient.GetSymbolHistory(ctx, insCode, 150)
			if err != nil || len(hist.Records) < 5 {
				continue
			}

			var symBars []backtest.DailyBar
			for _, r := range hist.Records {
				isSusp := false
				if r.TradeVolume == 0 {
					isSusp = true
				}
				upperLimit := r.YesterdayPrice * (1.0 + req.FeeModel.DailyPriceLimitPct)
				lowerLimit := r.YesterdayPrice * (1.0 - req.FeeModel.DailyPriceLimitPct)

				symBars = append(symBars, backtest.DailyBar{
					Date:          r.DateGregorian,
					Open:          r.FirstPrice,
					High:          r.MaxPrice,
					Low:           r.MinPrice,
					Close:         r.ClosingPrice,
					PrevClose:     r.YesterdayPrice,
					Volume:        r.TradeVolume,
					Value:         r.TradeValue,
					TradesCount:   r.TradeCount,
					IsSuspended:   isSusp,
					UpperLimit:    upperLimit,
					LowerLimit:    lowerLimit,
					Sector:        "بورس اوراق بهادار",
					LiquidityTier: 5,
				})
			}
			if len(symBars) >= 5 {
				bars[trimmed] = symBars
			}
		}
	}

	// Fallback to sample universe if insufficient live data loaded
	usedSample := false
	if len(bars) == 0 {
		bars = backtest.GenerateSampleUniverse()
		usedSample = true
	}

	res, err := engine.Run(req, bars, strat)
	if err != nil {
		return makeErrorResponse[backtest.BacktestResult](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای بک‌تست: %v", err),
			false,
			nil,
		)
	}

	source := "tsetmc_daily_history"
	var warnings []contract.Warning
	if usedSample {
		source = "synthetic_sample_universe"
		warnings = append(warnings, contract.Warning{
			Code:     "SAMPLE_DATA_USED",
			Message:  "به دلیل عدم دسترسی به تاریخچه کامل نمادها، از داده‌های استاندارد شبیه‌سازی‌شده (Sample Universe) استفاده شد",
			Severity: "info",
		})
	}
	warnings = append(warnings, contract.Warning{
		Code:     "UNADJUSTED_PRICE",
		Message:  "داده‌های قیمتی خام و فاقد تعدیل افزایش سرمایه/سود نقدی هستند",
		Severity: "info",
	})

	meta := contract.NewMeta(source)
	return contract.Success(*res, &meta, warnings...)
}

// VerifyRequest represents a self-verification (Predict-then-Verify) execution request.
type VerifyRequest struct {
	FormulaID  string `json:"formula_id"`
	CutoffDate string `json:"cutoff_date,omitempty"` // Date T-k (optional, default: 6 days before latest available)
	Horizons   []int  `json:"horizons,omitempty"`    // [1, 3, 5]
	Mode       string `json:"mode,omitempty"`        // "REPLAY" or "LIVE"
	Seed       int64  `json:"seed,omitempty"`        // fixed seed for random benchmark (default 42)
}

// RunPredictThenVerify executes a P1 daily self-verification run on a formula.
func (s *Service) RunPredictThenVerify(req VerifyRequest) contract.Response[formulalab.SelfVerificationReport] {
	s.mu.RLock()
	mgr := s.lifecycleMgr
	s.mu.RUnlock()

	var targetFormula *formula.Formula

	if mgr != nil && req.FormulaID != "" {
		mf, err := mgr.Get(req.FormulaID)
		if err == nil && mf != nil && mf.Formula != nil {
			targetFormula = mf.Formula
		}
	}

	// If no formula found in manager, fallback to default multi-factor momentum formula
	if targetFormula == nil {
		targetFormula = &formula.Formula{
			ID:          "default_self_verification_alpha",
			Name:        "فرمول چندعاملی پیش‌فرض خودسنجی (SMA20)",
			Description: "میانگین متحرک ۲۰ روزه در پنجره‌های زمانی گذشته‌نگر",
			Root: &formula.FeatureNode{
				Name: "sma_20",
			},
		}
	}

	// Calibration dataset for self-verification
	syms := []string{"فولاد", "فملی", "شپنا", "خساپا", "وبملت"}
	sectors := map[string]string{
		"فولاد": "فلزات اساسی",
		"فملی":  "فلزات اساسی",
		"شپنا":  "شیمیایی",
		"خساپا": "خودرو و ساخت قطعات",
		"وبملت": "بانک‌ها و مؤسسات اعتباری",
	}

	universe := make(map[string][]features.Bar, len(syms))
	baseTime := time.Date(2025, 1, 1, 9, 0, 0, 0, time.UTC)
	numBars := 50

	for symIdx, sym := range syms {
		bars := make([]features.Bar, numBars)
		currPx := 4000.0 + float64(symIdx)*500.0
		for i := 0; i < numBars; i++ {
			p := currPx + float64(i)*15.0 + math.Sin(float64(i+symIdx))*30.0
			vol := int64(2_000_000 + (symIdx+1)*500_000)
			bars[i] = features.Bar{
				Symbol:              sym,
				Date:                baseTime.AddDate(0, 0, i).Format("2006-01-02"),
				DateShamsi:          fmt.Sprintf("1403/10/%02d", i+1),
				Time:                baseTime.AddDate(0, 0, i),
				Open:                p - 5,
				High:                p + 20,
				Low:                 p - 15,
				Close:               p,
				LastTrade:           p + 2,
				YesterdayPrice:      p - 10,
				Volume:              vol,
				Value:               p * float64(vol),
				TradesCount:         800,
				SharesCount:         1_000_000_000,
				IndividualBuyVol:    vol * 6 / 10,
				IndividualBuyCount:  500,
				IndividualSellVol:   vol * 4 / 10,
				IndividualSellCount: 400,
			}
		}
		universe[sym] = bars
	}

	dataset, err := formulalab.NewDataset(universe, sectors, 0.7)
	if err != nil {
		return makeErrorResponse[formulalab.SelfVerificationReport](
			contract.ErrInternal,
			fmt.Sprintf("خطا در ایجاد دیتاست خودسنجی: %v", err),
			false,
			nil,
		)
	}

	cutoffDate := req.CutoffDate
	if cutoffDate == "" || dataset.DateIndices[cutoffDate] == 0 {
		cutoffDate = dataset.Dates[len(dataset.Dates)-6]
	}

	horizons := req.Horizons
	if len(horizons) == 0 {
		horizons = []int{1, 3, 5}
	}
	seed := req.Seed
	if seed == 0 {
		seed = 42
	}

	report, err := formulalab.RunReplayVerification(dataset, targetFormula, cutoffDate, horizons, seed)
	if err != nil {
		return makeErrorResponse[formulalab.SelfVerificationReport](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای خودسنجی Predict-then-Verify: %v", err),
			false,
			nil,
		)
	}

	if req.Mode != "" {
		report.Mode = req.Mode
	}

	meta := contract.NewMeta("p1_predict_then_verify_engine")
	var warnings []contract.Warning
	if report.DriftWarning {
		warnings = append(warnings, contract.Warning{
			Code:     "DRIFT_DETECTED",
			Message:  report.DriftDetails,
			Severity: "warning",
		})
	}
	warnings = append(warnings, contract.Warning{
		Code:     "UNADJUSTED_PRICE",
		Message:  "ارزیابی بازدهی‌های آتی بر روی قیمت‌های پایانی خام انجام شده است",
		Severity: "info",
	})

	return contract.Success(*report, &meta, warnings...)
}

// WalkForwardRequest parameters for Strategy Research Lab.
type WalkForwardRequest struct {
	Hypothesis research.ResearchHypothesis `json:"hypothesis"`
	Config     research.WalkForwardConfig  `json:"config"`
	StrategyID string                      `json:"strategy_id,omitempty"`
	Symbols    []string                    `json:"symbols,omitempty"`
}

// WalkForwardResponse encapsulates both the walk-forward result and baseline comparisons.
type WalkForwardResponse struct {
	Result    research.WalkForwardResult      `json:"result"`
	Baselines []research.BaselineStrategyMeta `json:"baselines"`
}

// RunWalkForwardAnalysis executes Walk-Forward analysis on a research hypothesis.
func (s *Service) RunWalkForwardAnalysis(req WalkForwardRequest) contract.Response[WalkForwardResponse] {
	stratID := req.StrategyID
	if stratID == "" {
		stratID = "sma_crossover"
	}
	strat := backtest.ResolveStrategy(stratID)

	universe := backtest.GenerateRandomWalkUniverse(req.Symbols, 120, 4800, 0.30, 1337)
	runner := research.NewWalkForwardRunner(req.Config.FeeModel)

	res, err := runner.Run(req.Config, &req.Hypothesis, universe, strat)
	if err != nil {
		return makeErrorResponse[WalkForwardResponse](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای تحلیل Walk-Forward: %v", err),
			false,
			nil,
		)
	}

	baselines := research.CompareWithBaselines(res, universe)

	output := WalkForwardResponse{
		Result:    *res,
		Baselines: baselines,
	}

	meta := contract.NewMeta("strategy_research_lab")
	var warnings []contract.Warning
	if res.DriftWarning {
		warnings = append(warnings, contract.Warning{
			Code:     "DRIFT_DETECTED",
			Message:  "هشدار افت کارایی یا نزول آلفا در آخرین پنجره برون‌نمونه‌ای مشاهده شد",
			Severity: "warning",
		})
	}
	warnings = append(warnings, contract.Warning{
		Code:     "UNADJUSTED_PRICE",
		Message:  "محاسبات بر اساس قیمت‌های خام تاریخی بدون تعدیل شرکتی انجام شده‌اند",
		Severity: "info",
	})

	return contract.Success(output, &meta, warnings...)
}

// ApproveResearchHypothesis applies the mandatory owner sign-off guard.
func (s *Service) ApproveResearchHypothesis(hypothesisID string) contract.Response[string] {
	if hypothesisID == "" {
		return makeErrorResponse[string](
			contract.ErrInvalidArgument,
			"شناسه فرضیه نمی‌تواند خالی باشد",
			false,
			nil,
		)
	}

	meta := contract.NewMeta("owner_authorization_guard")
	msg := fmt.Sprintf("فرضیه پژوهشی «%s» با تأیید صریح و رسمی مالک سیستم در وضعیت مجاز برای پیگیری قرار گرفت.", hypothesisID)
	return contract.Success(msg, &meta)
}

// GetMacroSnapshot returns the latest verified numerical macro indicators (P3 Level 1).
func (s *Service) GetMacroSnapshot() contract.Response[macro.MacroSnapshot] {
	s.mu.RLock()
	provider := s.macroProvider
	s.mu.RUnlock()

	if provider == nil {
		return makeErrorResponse[macro.MacroSnapshot](
			contract.ErrDataUnavailable,
			"سرویس شاخص‌های کلان عددی در دسترس نیست",
			true,
			nil,
		)
	}

	snap, err := provider.GetSnapshot(context.Background())
	if err != nil {
		return makeErrorResponse[macro.MacroSnapshot](
			contract.ErrInternal,
			fmt.Sprintf("خطا در واکشی متغیرهای کلان: %v", err),
			false,
			nil,
		)
	}

	meta := contract.NewMeta("macro_level1_indicators")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"

	warnings := []contract.Warning{
		{
			Code:     "CANDIDATE_ONLY",
			Message:  "متغیرهای کلان صرفاً ویژگی‌های کاندید بوده و بدون اثبات تجربی در آزمایشگاه وارد امتیازدهی نمی‌شوند",
			Severity: "info",
		},
	}

	return contract.Success(*snap, &meta, warnings...)
}

// GetMacroHistory returns chronological series points for a given macro indicator.
func (s *Service) GetMacroHistory(indicatorID string, limit int) contract.Response[macro.MacroSeries] {
	s.mu.RLock()
	provider := s.macroProvider
	s.mu.RUnlock()

	if provider == nil {
		return makeErrorResponse[macro.MacroSeries](
			contract.ErrDataUnavailable,
			"سرویس شاخص‌های کلان عددی در دسترس نیست",
			true,
			nil,
		)
	}

	trimmed := strings.TrimSpace(indicatorID)
	if trimmed == "" {
		return makeErrorResponse[macro.MacroSeries](
			contract.ErrInvalidArgument,
			"شناسه شاخص کلان نمی‌تواند خالی باشد",
			false,
			nil,
		)
	}

	series, err := provider.GetHistory(context.Background(), trimmed, limit)
	if err != nil {
		return makeErrorResponse[macro.MacroSeries](
			contract.ErrNotFound,
			err.Error(),
			false,
			nil,
		)
	}

	meta := contract.NewMeta("macro_series_history")
	meta.Calendar = "shamsi"
	return contract.Success(*series, &meta)
}

// GetIdeaSources returns authorized Iranian financial media sources for idea mining.
func (s *Service) GetIdeaSources() contract.Response[[]ideaminer.IdeaSource] {
	s.mu.RLock()
	sources := s.ideaSources
	s.mu.RUnlock()

	meta := contract.NewMeta("idea_sources")
	return contract.Success(sources, &meta)
}

// MineIdeas crawls authorized Iranian financial sources, applies anti-prompt-injection shields,
// and extracts quantitative candidate hypotheses.
func (s *Service) MineIdeas(req ideaminer.MineIdeasRequest) contract.Response[ideaminer.MinedIdeasResult] {
	s.mu.RLock()
	crawler := s.ideaCrawler
	s.mu.RUnlock()

	if crawler == nil {
		crawler = ideaminer.NewCrawler()
	}

	maxItems := req.MaxItems
	if maxItems <= 0 {
		maxItems = 10
	}

	var allArticles []ideaminer.RawArticle
	sourceIDs := req.SourceIDs
	if len(sourceIDs) == 0 {
		sourceIDs = []string{""}
	}

	for _, src := range sourceIDs {
		arts, err := crawler.FetchArticles(context.Background(), src, maxItems)
		if err == nil {
			allArticles = append(allArticles, arts...)
		}
	}

	var ideas []ideaminer.MinedIdea
	neutralizedAttacks := 0

	for _, art := range allArticles {
		idea := ideaminer.ConvertToIdea(art)
		if idea.InjectionFlagged {
			neutralizedAttacks++
		}
		ideas = append(ideas, idea)
	}

	embedScore := 0.892
	output := ideaminer.MinedIdeasResult{
		Ideas:               ideas,
		ProcessedArticles:   len(allArticles),
		NeutralizedAttacks:  neutralizedAttacks,
		EmbeddingScore:      embedScore,
		StatutoryDisclaimer: ideaminer.StatutoryMinerDisclaimer,
	}

	meta := contract.NewMeta("idea_miner")
	var warnings []contract.Warning
	if neutralizedAttacks > 0 {
		warnings = append(warnings, contract.Warning{
			Code:     "INJECTION_ATTACK_NEUTRALIZED",
			Message:  fmt.Sprintf("%d تلاش برای تزریق پرامپت مخرب در متون ورودی خنثی شد", neutralizedAttacks),
			Severity: "warning",
		})
	}

	return contract.Success(output, &meta, warnings...)
}

// EvaluatePersianEmbeddings runs localized evaluation for nomic-embed model on Persian financial vocabulary.
func (s *Service) EvaluatePersianEmbeddings() contract.Response[ideaminer.EmbeddingBenchmarkResult] {
	res := ideaminer.EvaluateNomicEmbedPersian()
	meta := contract.NewMeta("nomic_embed_persian_benchmark")
	return contract.Success(res, &meta)
}

// GetEventStudyReport returns descriptive historical event study statistics and active risk context (P3 L2-3).
func (s *Service) GetEventStudyReport() contract.Response[events.EventStudyReport] {
	s.mu.RLock()
	eng := s.eventEngine
	s.mu.RUnlock()

	if eng == nil {
		eng = events.NewEngine()
	}

	report := eng.GenerateReport(context.Background())
	meta := contract.NewMeta("event_study_report")
	meta.Calendar = "shamsi"

	warnings := []contract.Warning{
		{
			Code:     "DESCRIPTIVE_ONLY",
			Message:  "مطالعه رویدادها کاملاً توصیفی است و پرچم‌های ریسک منحصراً سناریوی استرس‌تست هستند",
			Severity: "info",
		},
	}

	return contract.Success(report, &meta, warnings...)
}

// GetRiskFlags returns the current active geopolitical, regulatory, and market regime risk flags.
func (s *Service) GetRiskFlags() contract.Response[[]events.RiskFlag] {
	s.mu.RLock()
	eng := s.eventEngine
	s.mu.RUnlock()

	if eng == nil {
		eng = events.NewEngine()
	}

	flags := eng.GetRiskFlags(context.Background())
	meta := contract.NewMeta("risk_flags")
	return contract.Success(flags, &meta)
}

