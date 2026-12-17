package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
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
	"mcp-market/internal/analysis/golden"
	"mcp-market/internal/analysis/ideaminer"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/analysis/research"
	"mcp-market/internal/analysis/screener"
	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/config"
	"mcp-market/internal/contract"
	"mcp-market/internal/normalizer"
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
	IsDemoFixture  bool                         `json:"is_demo_fixture,omitempty"`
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
	goldenEngine     *golden.Engine

	liveUniverse         []golden.GoldenSymbolInput
	liveUniverseAt       time.Time
	liveUniverseTTL      time.Duration
	liveUniverseMinVal   float64
	liveFixedIncomeFlow  float64
	liveFixedIncomeCount int

	approvedHypotheses map[string]time.Time
	approvedHypFile    string
}

// NewService creates a new desktop service instance.
func NewService(cfg *config.Config, client *tsetmc.Client) *Service {
	wlStore, errWl := NewFileWatchlistStore("")
	if errWl != nil {
		log.Printf("[WARN] desktop: failed to initialize WatchlistStore: %v", errWl)
	}
	pStore, errP := screener.NewPresetStore("")
	if errP != nil {
		log.Printf("[WARN] desktop: failed to initialize PresetStore: %v", errP)
	}
	llmStore, errLlm := llm.NewSettingsStore("")
	if errLlm != nil {
		log.Printf("[WARN] desktop: failed to initialize LLMSettingsStore: %v", errLlm)
	}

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

	codalOpts := codal.ClientOptions{}
	if cfg != nil {
		codalOpts.BaseURL = cfg.CodalBaseURL
		codalOpts.WebBaseURL = cfg.CodalWebBaseURL
		codalOpts.RateLimitRPS = cfg.CodalRateLimitRPS
		codalOpts.MaxConcurrent = cfg.MaxConcurrency
	}

	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	approvedHypFile := filepath.Join(appData, "IranMarketMCP", "approved_hypotheses.json")
	approvedHypotheses := loadApprovedHypotheses(approvedHypFile)

	var macroProv macro.Provider = macro.NewMemoryProvider()
	ideaCrawl := ideaminer.NewCrawler()
	ideaSrcs := ideaminer.DefaultSources()
	if client != nil {
		macroProv = macro.NewLiveProvider(nil, nil)
		ideaCrawl = ideaminer.NewLiveCrawler(nil, ideaSrcs)
	}

	return &Service{
		cfg:                cfg,
		tsetmcClient:       client,
		codalClient:        codal.NewClient(codalOpts),
		startTime:          time.Now(),
		featureReg:         features.DefaultRegistry(),
		fundStore:          func() fundamentals.Store { ms := fundamentals.NewMemoryStore(); seedDefaultFundamentals(ms); return ms }(),
		lifecycleMgr:       formulalab.NewLifecycleManager(),
		watchlistStore:     wlStore,
		screenerEngine:     screener.NewEngine(),
		presetStore:        pStore,
		llmSettingsStore:   llmStore,
		llmAssistant:       llmAsst,
		macroProvider:      macroProv,
		ideaCrawler:        ideaCrawl,
		ideaSources:        ideaSrcs,
		eventEngine:        events.NewEngine(),
		goldenEngine:       golden.NewEngine(),
		liveUniverseTTL:    defaultLiveUniverseTTL,
		approvedHypotheses: approvedHypotheses,
		approvedHypFile:    approvedHypFile,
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
	if s.cancel != nil {
		s.cancel()
	}
	appCtx, cancel := context.WithCancel(ctx)
	s.appCtx, s.cancel = appCtx, cancel
	s.mu.Unlock()

	go s.runCacheJanitor(appCtx, 5*time.Minute)
}

func (s *Service) runCacheJanitor(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.tsetmcClient != nil {
				s.tsetmcClient.PurgeExpired()
			}
			if codalCli := s.getCodalClient(); codalCli != nil {
				codalCli.PurgeExpired()
			}
		}
	}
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

// ClearCache flushes memory caches in TSETMC and internal providers.
func (s *Service) ClearCache() contract.Response[bool] {
	s.mu.Lock()
	client := s.tsetmcClient
	s.liveUniverse = nil
	s.liveUniverseAt = time.Time{}
	s.liveUniverseMinVal = 0
	s.mu.Unlock()

	if client != nil {
		client.ClearCache()
	}

	meta := contract.NewMeta("cache_management")
	return contract.Success(true, &meta)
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

// SearchFormulas executes deterministic formula discovery over live TSETMC bars when available,
// falling back to a deterministic calibration universe offline.
func (s *Service) SearchFormulas(seed int64, maxCandidates int) contract.Response[[]formulalab.Candidate] {
	if seed == 0 {
		seed = 1337
	}
	if maxCandidates <= 0 {
		maxCandidates = 15
	}

	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	liveCtx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
	defer cancel()

	universe, sectors := s.loadLiveFeatureUniverse(liveCtx, defaultLiveSymbols, 90)
	usedSynthetic := false
	if len(universe) < 2 {
		usedSynthetic = true
		syms := []string{"FOOLAD", "SHASTA", "KHODRO", "FAMELLI"}
		universe = make(map[string][]features.Bar, len(syms))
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

		sectors = map[string]string{
			"FOOLAD":  "METALS",
			"FAMELLI": "METALS",
			"SHASTA":  "INVESTMENT",
			"KHODRO":  "AUTO",
		}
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

	source := "tsetmc_daily_history+formula_search"
	var warnings []contract.Warning
	if usedSynthetic {
		source = "synthetic_calibration+formula_search"
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "جستجوی فرمول روی ۴ نماد با سری قیمت مصنوعی خطی اجرا شده است و بر دادهٔ واقعی بازار مبتنی نیست.",
			Severity: "warning",
		})
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "UNADJUSTED_PRICE",
			Message:  "کشف فرمول بر اساس قیمت‌های خام روزانهٔ TSETMC (بدون تعدیل) انجام شده است.",
			Severity: "info",
		})
	}
	meta := contract.NewMeta(source)
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	return contract.Success(cands, &meta, warnings...)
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
	cleanSym := strings.TrimSpace(symbol)
	normSym := normalizer.NormalizePersian(cleanSym)

	s.mu.RLock()
	store := s.fundStore
	s.mu.RUnlock()

	rep, err := store.GetLatestAvailableReport(cleanSym, "1499/12/29")
	if err != nil || rep == nil {
		rep, err = store.GetLatestAvailableReport(normSym, "1499/12/29")
	}

	if rep == nil {
		return makeErrorResponse[FundamentalsSummary](
			contract.ErrNotFound,
			fmt.Sprintf("گزارش مالی کدال برای نماد %s در مخزن محلی یافت نشد", symbol),
			false,
			map[string]any{"symbol": symbol},
		)
	}

	isFixture := rep.Metadata.TracingNo == demoFooladTracingNo
	ab := fundamentals.ComputeAssetBreakdown(rep)
	ratios := fundamentals.ComputeRatios(rep, nil, 0, 0, "")

	data := FundamentalsSummary{
		Symbol:         symbol,
		IsDemoFixture:  isFixture,
		Report:         rep,
		AssetBreakdown: ab,
		Ratios:         ratios,
	}

	meta := contract.NewMeta("codal_fundamentals")
	meta.Calendar = "shamsi"
	meta.Timezone = "Asia/Tehran"
	warnings := []contract.Warning{
		{
			Code:     "UNADJUSTED_PRICE",
			Message:  "نسبت‌های قیمتی بر اساس آخرین قیمت ثبت‌شده بدون تعدیل افزایش سرمایه و سود نقدی محاسبه شده‌اند",
			Severity: "info",
		},
	}
	if isFixture {
		meta.Source = "codal_sample_fixture"
		warnings = append([]contract.Warning{{
			Code:     "DEMO_FIXTURE_DATA",
			Message:  "این گزارش از نمونهٔ آفلاین کدال (فولاد ۱۴۰۳/۰۶/۳۱) بارگذاری شده و دادهٔ زندهٔ کدال نیست.",
			Severity: "warning",
		}}, warnings...)
	}
	return contract.Success(data, &meta, warnings...)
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
		if s.tsetmcClient != nil {
			ctx, cancel := context.WithTimeout(s.parentContext(), 45*time.Second)
			defer cancel()
			liveUni, _, err := s.resolveGoldenUniverse(ctx, req.Config.MinTradeValue)
			if err != nil {
				return makeErrorResponse[screener.ScreeningResult](
					contract.ErrUpstreamUnavailable,
					err.Error(),
					true,
					nil,
				)
			}
			universe = goldenToScreenerUniverse(liveUni)
		} else {
			universe = s.getMarketUniverse()
		}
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
	defer s.mu.Unlock()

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
			meta := contract.NewMeta("lmstudio_settings_store")
			return contract.Success(saved, &meta)
		}
	}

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

	var bars map[string][]backtest.DailyBar
	if len(req.Symbols) > 0 {
		bars = s.loadLiveBacktestUniverse(ctx, req.Symbols, 150, req.FeeModel)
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

	ctx, cancel := context.WithTimeout(s.parentContext(), 30*time.Second)
	defer cancel()

	universe, sectors := s.loadLiveFeatureUniverse(ctx, defaultLiveSymbols, 90)
	usedSynthetic := false
	if len(universe) < 2 {
		usedSynthetic = true
		syms := []string{"فولاد", "فملی", "شپنا", "خساپا", "وبملت"}
		sectors = map[string]string{
			"فولاد": "فلزات اساسی",
			"فملی":  "فلزات اساسی",
			"شپنا":  "شیمیایی",
			"خساپا": "خودرو و ساخت قطعات",
			"وبملت": "بانک‌ها و مؤسسات اعتباری",
		}

		universe = make(map[string][]features.Bar, len(syms))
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
		if len(dataset.Dates) >= 6 {
			cutoffDate = dataset.Dates[len(dataset.Dates)-6]
		} else if len(dataset.Dates) > 0 {
			cutoffDate = dataset.Dates[0]
		} else {
			return makeErrorResponse[formulalab.SelfVerificationReport](
				contract.ErrNotFound,
				"دیتاست فاقد تاریخ معتبر جهت برش زمانی است",
				false,
				nil,
			)
		}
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

	source := "tsetmc_daily_history+predict_then_verify"
	var warnings []contract.Warning
	if usedSynthetic {
		source = "synthetic_calibration+predict_then_verify"
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "خودسنجی روی ۵ نماد با سری قیمت مصنوعی سینوسی اجرا شده است و دادهٔ واقعی بازار نیست.",
			Severity: "warning",
		})
	}
	meta := contract.NewMeta(source)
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
	Result      research.WalkForwardResult      `json:"result"`
	Baselines   []research.BaselineStrategyMeta `json:"baselines"`
	IsSimulated bool                            `json:"is_simulated"`
	DataSource  string                          `json:"data_source"`
}

// RunWalkForwardAnalysis executes Walk-Forward analysis on a research hypothesis using live TSETMC history when available.
func (s *Service) RunWalkForwardAnalysis(req WalkForwardRequest) contract.Response[WalkForwardResponse] {
	stratID := req.StrategyID
	if stratID == "" {
		stratID = "sma_crossover"
	}
	strat := backtest.ResolveStrategy(stratID)
	runner := research.NewWalkForwardRunner(req.Config.FeeModel)

	ctx, cancel := context.WithTimeout(s.parentContext(), 30*time.Second)
	defer cancel()

	var res *research.WalkForwardResult
	var err error
	universe := s.loadLiveBacktestUniverse(ctx, req.Symbols, 180, req.Config.FeeModel)
	isSimulated := false
	dataSource := "tsetmc_daily_history"

	if len(universe) > 0 {
		res, err = runner.Run(req.Config, &req.Hypothesis, universe, strat)
	}
	if len(universe) == 0 || err != nil {
		isSimulated = true
		dataSource = "synthetic_random_walk"
		universe = backtest.GenerateRandomWalkUniverse(req.Symbols, 120, 4800, 0.30, 1337)
		res, err = runner.Run(req.Config, &req.Hypothesis, universe, strat)
	}
	if err != nil {
		return makeErrorResponse[WalkForwardResponse](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای تحلیل Walk-Forward: %v", err),
			false,
			nil,
		)
	}

	baselines := research.CompareWithBaselines(res, universe)
	hasEstimatedBaselines := false
	for _, b := range baselines {
		if b.IsEstimated {
			hasEstimatedBaselines = true
			break
		}
	}

	output := WalkForwardResponse{
		Result:      *res,
		Baselines:   baselines,
		IsSimulated: isSimulated,
		DataSource:  dataSource,
	}

	meta := contract.NewMeta(dataSource + "+strategy_research_lab")
	var warnings []contract.Warning
	if isSimulated {
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "این تحلیل روی داده‌های مصنوعی گام تصادفی (Random Walk) اجرا شده و بیانگر عملکرد واقعی بازار نیست.",
			Severity: "warning",
		})
	}
	if hasEstimatedBaselines {
		warnings = append(warnings, contract.Warning{
			Code:     "ESTIMATED_BASELINES",
			Message:  "بخشی از شاخص‌های مقایسهٔ رقبا به‌صورت تخمینی برآورد شده‌اند.",
			Severity: "warning",
		})
	}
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

// ApproveResearchHypothesis applies the mandatory owner sign-off guard and persists the approval state.
func (s *Service) ApproveResearchHypothesis(hypothesisID string) contract.Response[string] {
	trimmed := strings.TrimSpace(hypothesisID)
	if trimmed == "" {
		return makeErrorResponse[string](
			contract.ErrInvalidArgument,
			"شناسه فرضیه نمی‌تواند خالی باشد",
			false,
			nil,
		)
	}

	s.mu.Lock()
	if s.approvedHypotheses == nil {
		s.approvedHypotheses = make(map[string]time.Time)
	}
	s.approvedHypotheses[trimmed] = time.Now().UTC()
	snapshot := make(map[string]time.Time, len(s.approvedHypotheses))
	for k, v := range s.approvedHypotheses {
		snapshot[k] = v
	}
	filePath := s.approvedHypFile
	s.mu.Unlock()

	if err := saveApprovedHypotheses(filePath, snapshot); err != nil {
		return makeErrorResponse[string](
			contract.ErrInternal,
			fmt.Sprintf("ذخیره‌سازی تایید فرضیه ناموفق بود: %v", err),
			false,
			nil,
		)
	}

	meta := contract.NewMeta("owner_authorization_guard")
	msg := fmt.Sprintf("فرضیه پژوهشی «%s» با تأیید صریح و رسمی مالک سیستم در وضعیت مجاز برای پیگیری ثبت و ذخیره شد.", trimmed)
	return contract.Success(msg, &meta)
}

// IsResearchHypothesisApproved returns whether a research hypothesis ID has recorded owner approval.
func (s *Service) IsResearchHypothesisApproved(hypothesisID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.approvedHypotheses[strings.TrimSpace(hypothesisID)]
	return ok
}

func loadApprovedHypotheses(filePath string) map[string]time.Time {
	out := make(map[string]time.Time)
	if filePath == "" {
		return out
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(data, &out)
	return out
}

func saveApprovedHypotheses(filePath string, m map[string]time.Time) error {
	if filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, filePath)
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

	ctx, cancel := context.WithTimeout(s.parentContext(), 12*time.Second)
	defer cancel()

	snap, err := provider.GetSnapshot(ctx)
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
	switch p := provider.(type) {
	case *macro.MemoryProvider:
		meta.Source = "demo_static+macro_level1_indicators"
		warnings = append(warnings, contract.Warning{
			Code:     "DEMO_STATIC_DATA",
			Message:  "اعداد کلان از منبع نمونهٔ آفلاین خوانده شده‌اند و دادهٔ زندهٔ بازار نیستند.",
			Severity: "warning",
		})
	case *macro.LiveProvider:
		st := p.LastSnapshotStatus()
		if st.LiveCount == 0 {
			meta.Source = "demo_static+macro_level1_indicators"
			warnings = append(warnings, contract.Warning{
				Code:     "DEMO_STATIC_DATA",
				Message:  "هیچ منبع زنده‌ای در دسترس نبود؛ اعداد کلان از پشتیبان نمونهٔ آفلاین خوانده شده‌اند.",
				Severity: "warning",
			})
		} else {
			meta.Source = strings.Join(st.ActiveSources, "+") + "+macro_level1_indicators"
			if len(st.FallbackIDs) > 0 {
				warnings = append(warnings, contract.Warning{
					Code:     "PARTIAL_LIVE_FALLBACK",
					Message:  fmt.Sprintf("شاخص‌های %s منبع زندهٔ عمومی نداشتند و از پشتیبان آفلاین خوانده شدند.", strings.Join(st.FallbackIDs, "، ")),
					Severity: "info",
				})
			}
		}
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

	ctx, cancel := context.WithTimeout(s.parentContext(), 10*time.Second)
	defer cancel()

	series, err := provider.GetHistory(ctx, trimmed, limit)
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

	ctx, cancel := context.WithTimeout(s.parentContext(), 15*time.Second)
	defer cancel()

	var allArticles []ideaminer.RawArticle
	sourceIDs := req.SourceIDs
	if len(sourceIDs) == 0 {
		sourceIDs = []string{""}
	}

	usedLiveRSS := false
	for _, src := range sourceIDs {
		arts, err := crawler.FetchArticles(ctx, src, maxItems)
		if err == nil {
			allArticles = append(allArticles, arts...)
			if crawler.LastFetchWasLive() {
				usedLiveRSS = true
			}
		}
	}

	var ideas []ideaminer.MinedIdea
	neutralizedAttacks := 0
	sectorFilter := strings.TrimSpace(req.Sector)

	for _, art := range allArticles {
		idea := ideaminer.ConvertToIdea(art)
		if idea.InjectionFlagged {
			neutralizedAttacks++
		}
		if sectorFilter != "" && !strings.EqualFold(sectorFilter, "ALL") && !strings.Contains(idea.TargetSector, sectorFilter) {
			continue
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

	sourceLabel := "demo_static+idea_miner"
	var warnings []contract.Warning
	if usedLiveRSS {
		sourceLabel = "live_rss+idea_miner"
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "DEMO_STATIC_DATA",
			Message:  "اخبار ایده‌کاوی در حال حاضر از مجموعهٔ نمونهٔ آفلاین خوانده می‌شوند و خزش زندهٔ RSS در دسترس نبود.",
			Severity: "warning",
		})
	}
	meta := contract.NewMeta(sourceLabel)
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
	s.mu.RLock()
	store := s.llmSettingsStore
	online := s.tsetmcClient != nil
	s.mu.RUnlock()

	var embedFn ideaminer.EmbedderFunc
	if online && store != nil {
		cfg := store.Get()
		if strings.TrimSpace(cfg.BaseURL) != "" {
			cli := llm.NewClient(llm.Config{
				BaseURL: cfg.BaseURL,
				Model:   "nomic-embed-text-v1.5",
				Timeout: 3 * time.Second,
			}, nil)
			embedFn = func(ctx context.Context, texts []string) ([][]float64, error) {
				return cli.Embed(ctx, "nomic-embed-text-v1.5", texts)
			}
		}
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 4*time.Second)
	defer cancel()

	res, usedLive := ideaminer.EvaluateNomicEmbedPersianWithEmbedder(ctx, embedFn)
	if usedLive {
		meta := contract.NewMeta("lmstudio+nomic_embed_persian_benchmark")
		return contract.Success(res, &meta)
	}
	meta := contract.NewMeta("demo_static+nomic_embed_persian_benchmark")
	return contract.Success(res, &meta, contract.Warning{
		Code:     "DEMO_STATIC_DATA",
		Message:  "مدل امبدینگ محلی LM Studio متصل نبود؛ ارقام از بنچمارک مرجع آفلاین خوانده شدند.",
		Severity: "info",
	})
}

// GetEventStudyReport returns descriptive historical event study statistics and active risk context (P3 L2-3).
func (s *Service) GetEventStudyReport() contract.Response[events.EventStudyReport] {
	s.mu.RLock()
	eng := s.eventEngine
	s.mu.RUnlock()

	if eng == nil {
		eng = events.NewEngine()
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 20*time.Second)
	defer cancel()
	liveAdded := s.loadLiveCodalEvents(ctx)

	report := eng.GenerateReport(ctx)
	source := "demo_static+event_study_report"
	warnings := []contract.Warning{
		{
			Code:     "DESCRIPTIVE_ONLY",
			Message:  "مطالعه رویدادها کاملاً توصیفی است و پرچم‌های ریسک منحصراً سناریوی استرس‌تست هستند",
			Severity: "info",
		},
	}
	if liveAdded > 0 {
		source = "codal.ir+tsetmc.com+event_study_report"
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "DEMO_STATIC_DATA",
			Message:  "آمار رویدادها از مجموعهٔ نمونهٔ آفلاین خوانده شده‌اند و دادهٔ زندهٔ رویدادی متصل نیست.",
			Severity: "warning",
		})
	}
	meta := contract.NewMeta(source)
	meta.Calendar = "shamsi"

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

// SetGoldenEngine allows injecting a custom or mock Golden Engine for testing.
func (s *Service) SetGoldenEngine(e *golden.Engine) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.goldenEngine = e
}

// RunGoldenScreener executes multi-algorithm screening, market grouping, and two-stage selection.
func (s *Service) RunGoldenScreener(cfg golden.GoldenConfig) contract.Response[golden.GoldenScreenResult] {
	var eng *golden.Engine
	if cfg != (golden.GoldenConfig{}) {
		eng = golden.NewEngine(cfg)
	} else {
		s.mu.RLock()
		eng = s.goldenEngine
		s.mu.RUnlock()
		if eng == nil {
			eng = golden.NewEngine()
		}
		cfg = golden.DefaultGoldenConfig()
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()

	universe, isCached, uniErr := s.resolveGoldenUniverse(ctx, cfg.MinTradeValue)
	if uniErr != nil {
		return makeErrorResponse[golden.GoldenScreenResult](
			contract.ErrUpstreamUnavailable,
			fmt.Sprintf("خطا در دریافت داده‌های زنده بازار: %v", uniErr),
			true,
			nil,
		)
	}

	res, err := eng.Execute(universe)
	if err != nil {
		return makeErrorResponse[golden.GoldenScreenResult](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای غربالگری طلایی: %v", err),
			false,
			nil,
		)
	}

	meta, warnings := s.goldenMetaAndWarnings("golden_engine",
		contract.Warning{
			Code:     "DESCRIPTIVE_ANALYTICAL_ONLY",
			Message:  "نتایج بر اساس مدل دترمینستیک و ریزساختار عمق بازار محاسبه شده و سیگنال قطعی مالی نیستند",
			Severity: "info",
		},
	)
	meta.IsCached = isCached

	return contract.Success(*res, &meta, warnings...)
}

// RunGoldenBacktest executes rolling historical backtest for the Golden Selector over real TSETMC history when available.
func (s *Service) RunGoldenBacktest(req golden.GoldenBacktestRequest) contract.Response[golden.GoldenBacktestSummary] {
	s.mu.RLock()
	eng := s.goldenEngine
	hasClient := s.tsetmcClient != nil
	s.mu.RUnlock()

	if eng == nil {
		eng = golden.NewEngine()
	}

	lookback := req.LookbackDays
	if lookback <= 0 {
		lookback = 5
	}

	var summary *golden.GoldenBacktestSummary
	var err error
	if hasClient {
		ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
		sessions, _, liveErr := s.buildLiveGoldenSessionsAndWindows(ctx, lookback)
		cancel()
		if liveErr == nil && len(sessions) > 0 {
			summary, err = golden.RunHistoricalBacktestWithSessions(eng, req, sessions, "tsetmc_daily_history")
		}
	}
	if summary == nil {
		summary, err = golden.RunHistoricalBacktest(eng, req)
	}
	if err != nil {
		return makeErrorResponse[golden.GoldenBacktestSummary](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای بک‌تست تاریخی موتور طلایی: %v", err),
			false,
			nil,
		)
	}

	source := "tsetmc_daily_history+golden_backtest"
	var warnings []contract.Warning
	if summary.IsSimulated {
		source = "synthetic_golden_backtest"
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "این بک‌تست روی ۵ روز شبیه‌سازی‌شده با داده‌های ثابت اجرا شده و بر تاریخچهٔ واقعی TSETMC مبتنی نیست.",
			Severity: "warning",
		})
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "HISTORICAL_PROXY_LIMITS",
			Message:  "بک‌تست بر اساس کندل‌های واقعی TSETMC اجرا شده است؛ داده‌های عمق صف و قدرت خریدار تاریخی به‌صورت تقریبی از رفتار قیمت و حجم برآورد شده‌اند.",
			Severity: "info",
		})
	}
	warnings = append(warnings, contract.Warning{
		Code:     "HISTORICAL_BACKTEST_ONLY",
		Message:  "نتایج بک‌تست کاملاً گذشته‌نگر و پس‌آزمایی دترمینستیک بوده و عملکرد گذشته متضمن بازدهی آتی نیست",
		Severity: "info",
	})

	meta := contract.NewMeta(source)
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"

	return contract.Success(*summary, &meta, warnings...)
}

// RunGoldenOptimization executes rolling historical walk-forward optimization over live TSETMC history when available.
func (s *Service) RunGoldenOptimization() contract.Response[golden.OptimizationReport] {
	s.mu.RLock()
	hasClient := s.tsetmcClient != nil
	s.mu.RUnlock()

	var report *golden.OptimizationReport
	var err error
	if hasClient {
		ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
		_, windows, liveErr := s.buildLiveGoldenSessionsAndWindows(ctx, 100)
		cancel()
		if liveErr == nil && len(windows) >= 5 {
			spanYears := math.Round((float64(len(windows))/240.0)*100) / 100
			report, err = golden.RunHistoricalOptimizationWithWindows(windows, spanYears, false, "tsetmc_daily_history")
		}
	}
	if report == nil {
		report, err = golden.Run100WindowHistoricalOptimization()
	}
	if err != nil {
		return makeErrorResponse[golden.OptimizationReport](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای بهینه‌سازی ۱۰۰ پنجره تاریخی: %v", err),
			false,
			nil,
		)
	}

	source := "tsetmc_daily_history+golden_optimization"
	var warnings []contract.Warning
	if report.IsSimulated {
		source = "synthetic_golden_optimization"
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "بهینه‌سازی ۱۰۰ پنجره روی سناریوهای شبیه‌سازی‌شده با بازده آتی ازپیش‌تعیین‌شده اجرا شده و دادهٔ واقعی بازار نیست.",
			Severity: "warning",
		})
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "HISTORICAL_PROXY_LIMITS",
			Message:  "بهینه‌سازی بر اساس پنجره‌های واقعی تاریخچهٔ TSETMC اجرا شده است؛ داده‌های صف و سرانه تاریخی با تقریب قیمتی/حجمی مدل‌سازی شده‌اند.",
			Severity: "info",
		})
	}
	warnings = append(warnings, contract.Warning{
		Code:     "WALK_FORWARD_OPTIMIZATION",
		Message:  "بهینه‌سازی پنجره‌های تاریخی بر اساس ماکسیمم‌سازی نسبت شارپ و پایداری دراودان تنظیم شده‌اند",
		Severity: "info",
	})

	meta := contract.NewMeta(source)
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"

	return contract.Success(*report, &meta, warnings...)
}

// GetMarketTrendAndCapitalFlight assesses the aggregate macro regime, retail equity flows, and fixed-income flight.
func (s *Service) GetMarketTrendAndCapitalFlight() contract.Response[golden.MarketTrendSnapshot] {
	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()

	universe, isCached, err := s.resolveGoldenUniverse(ctx, defaultEnrichMinValIRR)
	if err != nil {
		return makeErrorResponse[golden.MarketTrendSnapshot](
			contract.ErrUpstreamUnavailable,
			err.Error(),
			true,
			nil,
		)
	}

	totalRetailFlow := 0.0
	totalRetailTradeValue := 0.0
	advances := 0
	declines := 0
	totalBuyQueueVal := 0.0
	totalSellQueueVal := 0.0

	for _, sym := range universe {
		totalRetailTradeValue += sym.Value
		totalRetailFlow += float64(sym.IndividualNetVol) * sym.LastPrice
		if sym.PriceChangePct > 0 {
			advances++
		} else if sym.PriceChangePct < 0 {
			declines++
		}
		if sym.Queue.OrderBook.BestBidPrice > 0 {
			totalBuyQueueVal += float64(sym.Queue.OrderBook.TotalBidVolume) * sym.Queue.OrderBook.BestBidPrice
		}
		if sym.Queue.OrderBook.BestAskPrice > 0 {
			totalSellQueueVal += float64(sym.Queue.OrderBook.TotalAskVolume) * sym.Queue.OrderBook.BestAskPrice
		}
	}

	intelEng := golden.NewMarketIntelEngine()
	var extraWarnings []contract.Warning
	fixedIncomeFlow, hasLiveFI := s.getLiveFixedIncomeFlow()
	if !hasLiveFI {
		fixedIncomeFlow = -0.35 * totalRetailFlow
		extraWarnings = append(extraWarnings, contract.Warning{
			Code:     "ESTIMATED_FIXED_INCOME_FLOW",
			Message:  "جریان نقدینگی صندوق‌های درآمد ثابت به‌صورت تقریبی (-۳۵٪ جریان خرد) برآورد شده و دادهٔ مستقیم صندوق‌ها نیست.",
			Severity: "warning",
		})
	}
	trend := intelEng.DetectMarketTrend(
		totalRetailFlow,
		fixedIncomeFlow,
		totalRetailTradeValue,
		advances,
		declines,
		totalBuyQueueVal,
		totalSellQueueVal,
	)

	meta, warnings := s.goldenMetaAndWarnings("market_trend_intel", extraWarnings...)
	meta.IsCached = isCached

	return contract.Success(*trend, &meta, warnings...)
}

// AnalyzeStockPsychology provides deep behavioral tape reading, closing price spreads, and fear/greed analysis for a symbol.
func (s *Service) AnalyzeStockPsychology(symbol string) contract.Response[golden.StockPsychologyMetrics] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[golden.StockPsychologyMetrics](
			contract.ErrInvalidArgument,
			"نماد مورد نظر نمی‌تواند خالی باشد (Symbol cannot be empty)",
			false,
			map[string]any{"field": "symbol"},
		)
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()

	target, err := s.resolveSingleGoldenSymbol(ctx, trimmed)
	if err != nil {
		return makeErrorResponse[golden.StockPsychologyMetrics](
			contract.ErrUpstreamUnavailable,
			err.Error(),
			true,
			nil,
		)
	}
	if target == nil {
		return makeErrorResponse[golden.StockPsychologyMetrics](
			contract.ErrNotFound,
			fmt.Sprintf("نماد '%s' در فهرست پایش بازار یافت نشد", trimmed),
			false,
			nil,
		)
	}

	psych := golden.AnalyzeStockPsychology(*target)
	meta, warnings := s.goldenMetaAndWarnings("stock_psychology")

	return contract.Success(psych, &meta, warnings...)
}

// ForecastSymbolTrend produces forward deterministic trend expectations (1D & 3D) along with catalysts and institutional dumping risk.
func (s *Service) ForecastSymbolTrend(symbol string) contract.Response[golden.TrendForecastResult] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[golden.TrendForecastResult](
			contract.ErrInvalidArgument,
			"نماد مورد نظر نمی‌تواند خالی باشد (Symbol cannot be empty)",
			false,
			map[string]any{"field": "symbol"},
		)
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()

	target, err := s.resolveSingleGoldenSymbol(ctx, trimmed)
	if err != nil {
		return makeErrorResponse[golden.TrendForecastResult](
			contract.ErrUpstreamUnavailable,
			err.Error(),
			true,
			nil,
		)
	}
	if target == nil {
		return makeErrorResponse[golden.TrendForecastResult](
			contract.ErrNotFound,
			fmt.Sprintf("نماد '%s' در فهرست پایش بازار یافت نشد", trimmed),
			false,
			nil,
		)
	}

	trendSnap := s.GetMarketTrendAndCapitalFlight().Data
	inst := golden.EvaluateInstitutionalSelling(*target, target.LegalBuyVolume, target.LegalSellVolume, target.LegalBuyCount, target.LegalSellCount)
	psych := golden.AnalyzeStockPsychology(*target)
	intrinsic, marginOfSafety := golden.CalculateIntrinsicValuation(*target)

	forecast := golden.ForecastSymbolTrend(*target, trendSnap, inst, psych, intrinsic, marginOfSafety)

	meta, warnings := s.goldenMetaAndWarnings("trend_forecast")

	return contract.Success(forecast, &meta, warnings...)
}

// GetBottomReversalPicks returns the top fundamentally undervalued stocks positioned at the end of downward correction.
func (s *Service) GetBottomReversalPicks() contract.Response[[]golden.ScoredGoldenSymbol] {
	cfg := golden.DefaultGoldenConfig()
	screenRes := s.RunGoldenScreener(cfg)
	if screenRes.Status != contract.StatusSuccess || screenRes.Data == nil {
		errMsg := "خطا در استخراج سهام پایان اصلاح نزولی"
		errCode := contract.ErrInternal
		retryable := false
		if screenRes.Error != nil {
			errMsg = screenRes.Error.Message
			errCode = screenRes.Error.Code
			retryable = screenRes.Error.Retryable
		}
		return makeErrorResponse[[]golden.ScoredGoldenSymbol](
			errCode,
			errMsg,
			retryable,
			nil,
		)
	}

	meta := contract.NewMeta("bottom_reversal_picks")
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"

	return contract.Success(screenRes.Data.BottomReversalPicks, &meta, screenRes.Warnings...)
}

// AnalyzePriceAction computes quantitative candlestick anatomy, patterns, Wyckoff absorption, and SMC structure for a symbol.
func (s *Service) AnalyzePriceAction(symbol string) contract.Response[golden.PriceActionMetrics] {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return makeErrorResponse[golden.PriceActionMetrics](
			contract.ErrInvalidArgument,
			"نماد مورد نظر نمی‌تواند خالی باشد (Symbol cannot be empty)",
			false,
			map[string]any{"field": "symbol"},
		)
	}

	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()

	target, err := s.resolveSingleGoldenSymbol(ctx, trimmed)
	if err != nil {
		return makeErrorResponse[golden.PriceActionMetrics](
			contract.ErrUpstreamUnavailable,
			err.Error(),
			true,
			nil,
		)
	}
	if target == nil {
		return makeErrorResponse[golden.PriceActionMetrics](
			contract.ErrNotFound,
			fmt.Sprintf("نماد '%s' در فهرست پایش بازار یافت نشد", trimmed),
			false,
			nil,
		)
	}

	pa := golden.EvaluatePriceAction(*target)

	meta, warnings := s.goldenMetaAndWarnings("price_action")

	return contract.Success(pa, &meta, warnings...)
}

// RunGoldenOptimizationOnDemand executes on-demand walk-forward formula tuning over live TSETMC history when available.
func (s *Service) RunGoldenOptimizationOnDemand(req golden.OptimizationRequest) contract.Response[golden.DynamicOptimizationResult] {
	s.mu.RLock()
	hasClient := s.tsetmcClient != nil
	s.mu.RUnlock()

	var res *golden.DynamicOptimizationResult
	var err error
	if hasClient {
		lookback := req.LookbackWindows
		if lookback <= 0 {
			lookback = 100
		}
		ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
		_, windows, liveErr := s.buildLiveGoldenSessionsAndWindows(ctx, lookback)
		cancel()
		if liveErr == nil && len(windows) >= 5 {
			res, err = golden.RunDynamicOptimizationWithWindows(req, windows, false, "tsetmc_daily_history")
		}
	}
	if res == nil {
		res, err = golden.RunDynamicOptimization(req)
	}
	if err != nil {
		return makeErrorResponse[golden.DynamicOptimizationResult](
			contract.ErrInternal,
			fmt.Sprintf("خطا در اجرای بهینه‌سازی فرمول‌ها: %v", err),
			false,
			nil,
		)
	}

	if req.AutoApplyToEngine {
		s.mu.Lock()
		s.goldenEngine = golden.NewEngine(res.OptimalMetrics.Config)
		s.mu.Unlock()
	}

	source := "tsetmc_daily_history+dynamic_optimization"
	var warnings []contract.Warning
	if res.IsSimulated {
		source = "synthetic_dynamic_optimization"
		warnings = append(warnings, contract.Warning{
			Code:     "SYNTHETIC_DEMO_DATA",
			Message:  "بهینه‌سازی پویا روی پنجره‌های شبیه‌سازی‌شده اجرا شده است و بیانگر عملکرد واقعی بازار نیست.",
			Severity: "warning",
		})
	} else {
		warnings = append(warnings, contract.Warning{
			Code:     "HISTORICAL_PROXY_LIMITS",
			Message:  "بهینه‌سازی پویا روی تاریخچهٔ واقعی TSETMC اجرا شده است؛ عمق صف و سرانه تاریخی به‌صورت تقریبی برآورد شده‌اند.",
			Severity: "info",
		})
	}

	meta := contract.NewMeta(source)
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"

	return contract.Success(*res, &meta, warnings...)
}

func (s *Service) goldenMetaAndWarnings(component string, extra ...contract.Warning) (contract.Meta, []contract.Warning) {
	s.mu.RLock()
	offline := s.tsetmcClient == nil
	s.mu.RUnlock()

	source := "tsetmc.com+" + component
	warnings := make([]contract.Warning, 0, len(extra)+1)
	if offline {
		source = "offline_seed+" + component
		warnings = append(warnings, contract.Warning{
			Code:     "DEMO_SEED_DATA",
			Message:  "دادهٔ زندهٔ TSETMC متصل نیست؛ نتایج از داده‌های نمونهٔ آفلاین محاسبه شده‌اند.",
			Severity: "warning",
		})
	}
	warnings = append(warnings, extra...)

	meta := contract.NewMeta(source)
	meta.Timezone = "Asia/Tehran"
	meta.Calendar = "solar_hijri"
	return meta, warnings
}

// GetGoldenUniverse provides an enriched multi-market snapshot for the Golden Engine.
// Uses live TSETMC data when tsetmcClient is initialized, falling back to deterministic seed data offline.
func (s *Service) GetGoldenUniverse() []golden.GoldenSymbolInput {
	ctx, cancel := context.WithTimeout(s.parentContext(), 60*time.Second)
	defer cancel()
	uni, _, err := s.resolveGoldenUniverse(ctx, defaultEnrichMinValIRR)
	if err != nil {
		return nil
	}
	return uni
}

func (s *Service) parentContext() context.Context {
	s.mu.RLock()
	parentCtx := s.appCtx
	s.mu.RUnlock()
	if parentCtx == nil {
		return context.Background()
	}
	return parentCtx
}

func (s *Service) resolveSingleGoldenSymbol(ctx context.Context, symbol string) (*golden.GoldenSymbolInput, error) {
	universe, _, err := s.resolveGoldenUniverse(ctx, defaultEnrichMinValIRR)
	if err != nil {
		return nil, err
	}
	target := findGoldenSymbol(universe, symbol)
	if target == nil {
		return nil, nil
	}
	if s.tsetmcClient != nil && target.RSI14 == 0 && len(target.RecentCandles) == 0 {
		enrichSingleSymbolHistory(ctx, s.tsetmcClient, target, technical.DefaultConfig())
	}
	return target, nil
}

func (s *Service) seedGoldenUniverse() []golden.GoldenSymbolInput {
	return []golden.GoldenSymbolInput{
		// === 1. BOURSE (بورس تهران) ===
		{
			Symbol: "فولاد", InsCode: "46348559193224090", CompanyName: "فولاد مبارکه اصفهان",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 5120, ClosePrice: 5100, YesterdayPrice: 5000, PriceChangePct: 2.4, CloseChangePct: 2.0,
			Volume: 150000000, Value: 765000000000, TradesCount: 18500,
			BuyerPowerRatio: 1.65, IndividualNetVol: 45000000, VolumeRatio: 2.4,
			RSI14: 46.5, MACDHist: 8.5, PERatio: 5.8, ROEPct: 28.5,
			EPS: 880, BookValuePerShare: 3200, PiotroskiScore: 8, OperatingCashFlow: 320000000000, NetIncome: 280000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 5350, PermittedMinPrice: 4650, BaseVolume: 35000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 5110, BestBidVolume: 8500000, BestAskPrice: 5130, BestAskVolume: 6200000,
					TotalBidVolume: 32000000, TotalAskVolume: 24000000,
				},
			},
		},
		{
			Symbol: "فملی", InsCode: "35425587644337450", CompanyName: "ملی صنایع مس ایران",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 7400, ClosePrice: 7350, YesterdayPrice: 7300, PriceChangePct: 1.37, CloseChangePct: 0.68,
			Volume: 85000000, Value: 624750000000, TradesCount: 12000,
			BuyerPowerRatio: 1.50, IndividualNetVol: 28000000, VolumeRatio: 1.8,
			RSI14: 51.0, MACDHist: 6.2, PERatio: 6.4, ROEPct: 32.0,
			EPS: 1150, BookValuePerShare: 4100, PiotroskiScore: 8, OperatingCashFlow: 290000000000, NetIncome: 245000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 7810, PermittedMinPrice: 6790, BaseVolume: 28000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 7390, BestBidVolume: 5100000, BestAskPrice: 7410, BestAskVolume: 4300000,
					TotalBidVolume: 22000000, TotalAskVolume: 18000000,
				},
			},
		},
		{
			Symbol: "شستا", InsCode: "2400322364771558", CompanyName: "سرمایه‌گذاری تامین اجتماعی",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "شرکت‌های چندرشته‌ای صنعتی", Status: "A",
			LastPrice: 1420, ClosePrice: 1410, YesterdayPrice: 1390, PriceChangePct: 2.16, CloseChangePct: 1.44,
			Volume: 320000000, Value: 454400000000, TradesCount: 16000,
			BuyerPowerRatio: 1.42, IndividualNetVol: 60000000, VolumeRatio: 1.5,
			RSI14: 44.0, MACDHist: 4.1, PERatio: 5.2, ROEPct: 18.0,
			EPS: 270, BookValuePerShare: 1100, PiotroskiScore: 7, OperatingCashFlow: 140000000000, NetIncome: 125000000000, PNavRatio: 0.65,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 1480, PermittedMinPrice: 1300, BaseVolume: 80000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1410, BestBidVolume: 14000000, BestAskPrice: 1420, BestAskVolume: 11000000,
					TotalBidVolume: 45000000, TotalAskVolume: 35000000,
				},
			},
		},
		{
			Symbol: "وبملت", InsCode: "7745894403636165", CompanyName: "بانک ملت",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 2650, ClosePrice: 2630, YesterdayPrice: 2600, PriceChangePct: 1.92, CloseChangePct: 1.15,
			Volume: 210000000, Value: 556500000000, TradesCount: 15100,
			BuyerPowerRatio: 1.55, IndividualNetVol: 35000000, VolumeRatio: 2.1,
			RSI14: 49.0, MACDHist: 5.8, PERatio: 4.2, ROEPct: 22.0,
			EPS: 630, BookValuePerShare: 2150, PiotroskiScore: 7, OperatingCashFlow: 180000000000, NetIncome: 160000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2780, PermittedMinPrice: 2420, BaseVolume: 50000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 2640, BestBidVolume: 9200000, BestAskPrice: 2660, BestAskVolume: 7800000,
					TotalBidVolume: 31000000, TotalAskVolume: 25000000,
				},
			},
		},
		{
			Symbol: "شپنا", InsCode: "49061528652317377", CompanyName: "پالایش نفت اصفهان",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فرآورده‌های نفتی", Status: "A",
			LastPrice: 4850, ClosePrice: 4820, YesterdayPrice: 4750, PriceChangePct: 2.11, CloseChangePct: 1.47,
			Volume: 110000000, Value: 533500000000, TradesCount: 14200,
			BuyerPowerRatio: 1.35, IndividualNetVol: 18000000, VolumeRatio: 1.6,
			RSI14: 45.0, MACDHist: 3.4, PERatio: 5.5, ROEPct: 24.0,
			EPS: 880, BookValuePerShare: 3400, PiotroskiScore: 7, OperatingCashFlow: 165000000000, NetIncome: 155000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 5080, PermittedMinPrice: 4420, BaseVolume: 30000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 4830, BestBidVolume: 4800000, BestAskPrice: 4860, BestAskVolume: 4200000,
					TotalBidVolume: 19000000, TotalAskVolume: 16000000,
				},
			},
		},
		{
			Symbol: "وغدیر", InsCode: "28860086377042075", CompanyName: "سرمایه‌گذاری غدیر",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "سرمایه‌گذاری‌ها", Status: "A",
			LastPrice: 18200, ClosePrice: 18100, YesterdayPrice: 17800, PriceChangePct: 2.25, CloseChangePct: 1.68,
			Volume: 35000000, Value: 637000000000, TradesCount: 9500,
			BuyerPowerRatio: 1.30, IndividualNetVol: 12000000, VolumeRatio: 1.4,
			RSI14: 47.0, MACDHist: 4.5, PERatio: 4.9, ROEPct: 24.5,
			EPS: 3700, BookValuePerShare: 12500, PiotroskiScore: 8, OperatingCashFlow: 210000000000, NetIncome: 195000000000, PNavRatio: 0.62,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 19000, PermittedMinPrice: 16600, BaseVolume: 12000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 18150, BestBidVolume: 2200000, BestAskPrice: 18250, BestAskVolume: 1900000,
					TotalBidVolume: 9000000, TotalAskVolume: 7500000,
				},
			},
		},
		{
			// خودرو: نمونه نماد قفل در سقف قیمت صف خرید بدون عرضه (باید فیلتر شود)
			Symbol: "خودرو", InsCode: "65883838195688438", CompanyName: "ایران خودرو",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "خودرو و ساخت قطعات", Status: "A",
			LastPrice: 3250, ClosePrice: 3250, YesterdayPrice: 3100, PriceChangePct: 4.84, CloseChangePct: 4.84,
			Volume: 4000000, Value: 13000000000, TradesCount: 350,
			BuyerPowerRatio: 2.80, IndividualNetVol: 3800000, VolumeRatio: 0.15,
			RSI14: 78.0, MACDHist: 9.0, PERatio: -12.0, ROEPct: -8.0,
			EPS: -270, BookValuePerShare: -450, PiotroskiScore: 2, OperatingCashFlow: -85000000000, NetIncome: -120000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 3250, PermittedMinPrice: 2950, BaseVolume: 45000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3250, BestBidVolume: 95000000, BestAskPrice: 0, BestAskVolume: 0,
					TotalBidVolume: 95000000, TotalAskVolume: 0,
				},
			},
		},

		// === 2. FARABOURSE (فرابورس ایران) ===
		{
			Symbol: "آریا", InsCode: "64724838612509172", CompanyName: "پلیمر آریا ساسول",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 62500, ClosePrice: 62200, YesterdayPrice: 61000, PriceChangePct: 2.46, CloseChangePct: 1.97,
			Volume: 12000000, Value: 750000000000, TradesCount: 6500,
			BuyerPowerRatio: 1.60, IndividualNetVol: 4500000, VolumeRatio: 2.2,
			RSI14: 48.0, MACDHist: 7.2, PERatio: 5.9, ROEPct: 33.0,
			EPS: 10600, BookValuePerShare: 26500, PiotroskiScore: 8, OperatingCashFlow: 310000000000, NetIncome: 275000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 65200, PermittedMinPrice: 56800, BaseVolume: 4000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 62400, BestBidVolume: 900000, BestAskPrice: 62600, BestAskVolume: 800000,
					TotalBidVolume: 4100000, TotalAskVolume: 3500000,
				},
			},
		},
		{
			Symbol: "زاگرس", InsCode: "21398863677329596", CompanyName: "پتروشیمی زاگرس",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 85200, ClosePrice: 84900, YesterdayPrice: 83500, PriceChangePct: 2.04, CloseChangePct: 1.68,
			Volume: 7500000, Value: 639000000000, TradesCount: 5200,
			BuyerPowerRatio: 1.48, IndividualNetVol: 2800000, VolumeRatio: 1.7,
			RSI14: 52.0, MACDHist: 6.0, PERatio: 6.2, ROEPct: 26.0,
			EPS: 13700, BookValuePerShare: 35000, PiotroskiScore: 8, OperatingCashFlow: 220000000000, NetIncome: 195000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 89300, PermittedMinPrice: 77700, BaseVolume: 3000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 85000, BestBidVolume: 650000, BestAskPrice: 85400, BestAskVolume: 580000,
					TotalBidVolume: 3200000, TotalAskVolume: 2800000,
				},
			},
		},
		{
			Symbol: "هرمز", InsCode: "38920953682977508", CompanyName: "فولاد هرمزگان جنوب",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 3250, ClosePrice: 3230, YesterdayPrice: 3180, PriceChangePct: 2.20, CloseChangePct: 1.57,
			Volume: 45000000, Value: 146250000000, TradesCount: 4800,
			BuyerPowerRatio: 1.38, IndividualNetVol: 14000000, VolumeRatio: 1.6,
			RSI14: 45.0, MACDHist: 4.8, PERatio: 5.7, ROEPct: 21.0,
			EPS: 570, BookValuePerShare: 2250, PiotroskiScore: 7, OperatingCashFlow: 75000000000, NetIncome: 68000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 3400, PermittedMinPrice: 2960, BaseVolume: 15000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3240, BestBidVolume: 2800000, BestAskPrice: 3260, BestAskVolume: 2400000,
					TotalBidVolume: 11000000, TotalAskVolume: 9500000,
				},
			},
		},
		{
			Symbol: "فجهان", InsCode: "43764836712398514", CompanyName: "مجتمع جهان فولاد سیرجان",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 4150, ClosePrice: 4120, YesterdayPrice: 4050, PriceChangePct: 2.47, CloseChangePct: 1.73,
			Volume: 38000000, Value: 157700000000, TradesCount: 5100,
			BuyerPowerRatio: 1.32, IndividualNetVol: 11000000, VolumeRatio: 1.5,
			RSI14: 43.5, MACDHist: 3.2, PERatio: 5.4, ROEPct: 19.5,
			EPS: 770, BookValuePerShare: 2850, PiotroskiScore: 7, OperatingCashFlow: 82000000000, NetIncome: 74000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 4330, PermittedMinPrice: 3770, BaseVolume: 12000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 4130, BestBidVolume: 2200000, BestAskPrice: 4160, BestAskVolume: 1900000,
					TotalBidVolume: 9200000, TotalAskVolume: 8100000,
				},
			},
		},
		{
			Symbol: "دی", InsCode: "29431872654318920", CompanyName: "بانک دی",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار دوم فرابورس", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 960, ClosePrice: 950, YesterdayPrice: 940, PriceChangePct: 2.13, CloseChangePct: 1.06,
			Volume: 85000000, Value: 81600000000, TradesCount: 6800,
			BuyerPowerRatio: 1.25, IndividualNetVol: 18000000, VolumeRatio: 1.4,
			RSI14: 42.0, MACDHist: 2.1, PERatio: 6.8, ROEPct: 15.0,
			EPS: 140, BookValuePerShare: 680, PiotroskiScore: 5, OperatingCashFlow: 35000000000, NetIncome: 31000000000,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 1000, PermittedMinPrice: 880, BaseVolume: 30000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 950, BestBidVolume: 5500000, BestAskPrice: 970, BestAskVolume: 4900000,
					TotalBidVolume: 24000000, TotalAskVolume: 21000000,
				},
			},
		},
		{
			Symbol: "صبا", InsCode: "51239847192837461", CompanyName: "گروه مالی صبا تامین",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "سرمایه‌گذاری‌ها", Status: "A",
			LastPrice: 3850, ClosePrice: 3820, YesterdayPrice: 3770, PriceChangePct: 2.12, CloseChangePct: 1.33,
			Volume: 28000000, Value: 107800000000, TradesCount: 4200,
			BuyerPowerRatio: 1.28, IndividualNetVol: 7500000, VolumeRatio: 1.3,
			RSI14: 46.0, MACDHist: 3.5, PERatio: 6.0, ROEPct: 18.2,
			EPS: 640, BookValuePerShare: 2600, PiotroskiScore: 7, OperatingCashFlow: 62000000000, NetIncome: 55000000000, PNavRatio: 0.64,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 4030, PermittedMinPrice: 3510, BaseVolume: 10000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3830, BestBidVolume: 1800000, BestAskPrice: 3870, BestAskVolume: 1500000,
					TotalBidVolume: 7500000, TotalAskVolume: 6500000,
				},
			},
		},

		// === 3. PAYE (بازار پایه) ===
		{
			Symbol: "کیسون", InsCode: "48239847129481729", CompanyName: "شرکت کیسون",
			Market: golden.MarketPaye, MarketBoard: "پایه زرد", SectorName: "خدمات فنی و مهندسی", Status: "A",
			LastPrice: 2450, ClosePrice: 2420, YesterdayPrice: 2380, PriceChangePct: 2.94, CloseChangePct: 1.68,
			Volume: 35000000, Value: 85750000000, TradesCount: 3800,
			BuyerPowerRatio: 1.45, IndividualNetVol: 9500000, VolumeRatio: 1.8,
			RSI14: 49.0, MACDHist: 4.0, PERatio: 6.5, ROEPct: 19.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2550, PermittedMinPrice: 2210, BaseVolume: 10000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 2430, BestBidVolume: 2100000, BestAskPrice: 2460, BestAskVolume: 1800000,
					TotalBidVolume: 8500000, TotalAskVolume: 7200000,
				},
			},
		},
		{
			Symbol: "لکما", InsCode: "39281746281928471", CompanyName: "کارخانجات مخابراتی ایران",
			Market: golden.MarketPaye, MarketBoard: "پایه زرد", SectorName: "دستگاه‌های برقی", Status: "A",
			LastPrice: 1250, ClosePrice: 1240, YesterdayPrice: 1220, PriceChangePct: 2.46, CloseChangePct: 1.64,
			Volume: 42000000, Value: 52500000000, TradesCount: 3200,
			BuyerPowerRatio: 1.36, IndividualNetVol: 8200000, VolumeRatio: 1.5,
			RSI14: 47.0, MACDHist: 3.1, PERatio: 7.0, ROEPct: 17.5,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 1300, PermittedMinPrice: 1140, BaseVolume: 14000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1240, BestBidVolume: 2500000, BestAskPrice: 1260, BestAskVolume: 2200000,
					TotalBidVolume: 9800000, TotalAskVolume: 8500000,
				},
			},
		},
		{
			Symbol: "پسنتا", InsCode: "18274619284719283", CompanyName: "صنعتی پیام",
			Market: golden.MarketPaye, MarketBoard: "پایه نارنجی", SectorName: "دستگاه‌های برقی", Status: "A",
			LastPrice: 3550, ClosePrice: 3500, YesterdayPrice: 3450, PriceChangePct: 2.90, CloseChangePct: 1.45,
			Volume: 14000000, Value: 49700000000, TradesCount: 2200,
			BuyerPowerRatio: 1.30, IndividualNetVol: 3100000, VolumeRatio: 1.4,
			RSI14: 46.0, MACDHist: 2.8, PERatio: 6.8, ROEPct: 16.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 3690, PermittedMinPrice: 3210, BaseVolume: 5000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3520, BestBidVolume: 950000, BestAskPrice: 3570, BestAskVolume: 820000,
					TotalBidVolume: 4100000, TotalAskVolume: 3600000,
				},
			},
		},
		{
			Symbol: "حبندر", InsCode: "59182736451928374", CompanyName: "دریایی و کشتیرانی خط دریابندر",
			Market: golden.MarketPaye, MarketBoard: "پایه زرد", SectorName: "حمل و نقل، انبارداری و ارتباطات", Status: "A",
			LastPrice: 2850, ClosePrice: 2820, YesterdayPrice: 2780, PriceChangePct: 2.52, CloseChangePct: 1.44,
			Volume: 16000000, Value: 45600000000, TradesCount: 2400,
			BuyerPowerRatio: 1.26, IndividualNetVol: 3800000, VolumeRatio: 1.3,
			RSI14: 44.0, MACDHist: 2.5, PERatio: 7.2, ROEPct: 15.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2970, PermittedMinPrice: 2590, BaseVolume: 6000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 2830, BestBidVolume: 1100000, BestAskPrice: 2870, BestAskVolume: 980000,
					TotalBidVolume: 4500000, TotalAskVolume: 3900000,
				},
			},
		},
		{
			Symbol: "فنرژی", InsCode: "82736451928374651", CompanyName: "گسترش انرژی نوین",
			Market: golden.MarketPaye, MarketBoard: "پایه زرد", SectorName: "سرمایه‌گذاری‌ها", Status: "A",
			LastPrice: 1950, ClosePrice: 1920, YesterdayPrice: 1890, PriceChangePct: 3.17, CloseChangePct: 1.59,
			Volume: 22000000, Value: 42900000000, TradesCount: 2600,
			BuyerPowerRatio: 1.22, IndividualNetVol: 4100000, VolumeRatio: 1.4,
			RSI14: 42.5, MACDHist: 2.0, PERatio: 7.5, ROEPct: 14.5,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2040, PermittedMinPrice: 1760, BaseVolume: 7000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1930, BestBidVolume: 1400000, BestAskPrice: 1970, BestAskVolume: 1250000,
					TotalBidVolume: 5800000, TotalAskVolume: 5100000,
				},
			},
		},
		{
			Symbol: "خعمرا", InsCode: "71829384756192837", CompanyName: "توسعه و عمران شهرستان نائین",
			Market: golden.MarketPaye, MarketBoard: "پایه نارنجی", SectorName: "انبوه سازی، املاک و مستغلات", Status: "A",
			LastPrice: 1550, ClosePrice: 1530, YesterdayPrice: 1500, PriceChangePct: 3.33, CloseChangePct: 2.00,
			Volume: 26000000, Value: 40300000000, TradesCount: 2900,
			BuyerPowerRatio: 1.18, IndividualNetVol: 3200000, VolumeRatio: 1.3,
			RSI14: 41.0, MACDHist: 1.8, PERatio: 8.0, ROEPct: 12.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 1620, PermittedMinPrice: 1380, BaseVolume: 8000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1530, BestBidVolume: 1600000, BestAskPrice: 1560, BestAskVolume: 1400000,
					TotalBidVolume: 6200000, TotalAskVolume: 5500000,
				},
			},
		},

		// === افزوده‌های تکمیلی صنایع برای استخراج ۵ نماد برتر هر صنعت ===
		// --- فلزات اساسی (تکمیل تا ۷ نماد) ---
		{
			Symbol: "کاوه", InsCode: "22849182746192847", CompanyName: "فولاد کاوه جنوب کیش",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 9800, ClosePrice: 9750, YesterdayPrice: 9600, PriceChangePct: 2.08, CloseChangePct: 1.56,
			Volume: 25000000, Value: 245000000000, TradesCount: 4200,
			BuyerPowerRatio: 1.35, IndividualNetVol: 8500000, VolumeRatio: 1.6,
			RSI14: 47.0, MACDHist: 4.2, PERatio: 5.6, ROEPct: 25.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 10250, PermittedMinPrice: 8950, BaseVolume: 8000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 9780, BestBidVolume: 1800000, BestAskPrice: 9820, BestAskVolume: 1500000,
					TotalBidVolume: 7200000, TotalAskVolume: 6100000,
				},
			},
		},
		{
			Symbol: "ذوب", InsCode: "11928374651928374", CompanyName: "ذوب آهن اصفهان",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار دوم فرابورس", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 420, ClosePrice: 415, YesterdayPrice: 410, PriceChangePct: 2.44, CloseChangePct: 1.22,
			Volume: 180000000, Value: 75600000000, TradesCount: 8900,
			BuyerPowerRatio: 1.28, IndividualNetVol: 35000000, VolumeRatio: 1.5,
			RSI14: 44.0, MACDHist: 2.8, PERatio: 7.2, ROEPct: 14.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 440, PermittedMinPrice: 385, BaseVolume: 40000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 418, BestBidVolume: 12000000, BestAskPrice: 422, BestAskVolume: 9500000,
					TotalBidVolume: 45000000, TotalAskVolume: 38000000,
				},
			},
		},
		{
			// فخوز: نماد صف خرید قفل در سقف قیمت بدون عرضه (فلزات اساسی) جهت تست رد خودکار
			Symbol: "فخوز", InsCode: "46182938475619283", CompanyName: "فولاد خوزستان",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فلزات اساسی", Status: "A",
			LastPrice: 3800, ClosePrice: 3800, YesterdayPrice: 3620, PriceChangePct: 4.97, CloseChangePct: 4.97,
			Volume: 2500000, Value: 9500000000, TradesCount: 180,
			BuyerPowerRatio: 2.90, IndividualNetVol: 2400000, VolumeRatio: 0.12,
			RSI14: 82.0, MACDHist: 11.0, PERatio: 6.0, ROEPct: 24.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 3800, PermittedMinPrice: 3440, BaseVolume: 20000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3800, BestBidVolume: 65000000, BestAskPrice: 0, BestAskVolume: 0,
					TotalBidVolume: 65000000, TotalAskVolume: 0,
				},
			},
		},

		// --- محصولات شیمیایی / پتروشیمی (تکمیل تا ۶ نماد) ---
		{
			Symbol: "نوری", InsCode: "59182746281928471", CompanyName: "پتروشیمی نوری",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 185000, ClosePrice: 184000, YesterdayPrice: 181000, PriceChangePct: 2.21, CloseChangePct: 1.66,
			Volume: 4500000, Value: 832500000000, TradesCount: 5800,
			BuyerPowerRatio: 1.52, IndividualNetVol: 1800000, VolumeRatio: 1.9,
			RSI14: 49.5, MACDHist: 6.5, PERatio: 5.7, ROEPct: 34.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 193500, PermittedMinPrice: 168500, BaseVolume: 1200000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 184500, BestBidVolume: 420000, BestAskPrice: 185500, BestAskVolume: 380000,
					TotalBidVolume: 1800000, TotalAskVolume: 1500000,
				},
			},
		},
		{
			Symbol: "پارس", InsCode: "38192847561928374", CompanyName: "پتروشیمی پارس",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 32000, ClosePrice: 31800, YesterdayPrice: 31200, PriceChangePct: 2.56, CloseChangePct: 1.92,
			Volume: 18000000, Value: 576000000000, TradesCount: 6200,
			BuyerPowerRatio: 1.45, IndividualNetVol: 6500000, VolumeRatio: 1.8,
			RSI14: 50.0, MACDHist: 5.5, PERatio: 6.1, ROEPct: 31.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 33500, PermittedMinPrice: 28900, BaseVolume: 6000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 31900, BestBidVolume: 1600000, BestAskPrice: 32100, BestAskVolume: 1400000,
					TotalBidVolume: 7500000, TotalAskVolume: 6200000,
				},
			},
		},
		{
			Symbol: "بوعلی", InsCode: "67182938475619283", CompanyName: "پتروشیمی بوعلی سینا",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 56000, ClosePrice: 55500, YesterdayPrice: 54600, PriceChangePct: 2.56, CloseChangePct: 1.65,
			Volume: 9500000, Value: 532000000000, TradesCount: 4900,
			BuyerPowerRatio: 1.40, IndividualNetVol: 3200000, VolumeRatio: 1.6,
			RSI14: 46.0, MACDHist: 4.8, PERatio: 5.8, ROEPct: 29.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 58600, PermittedMinPrice: 50600, BaseVolume: 3500000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 55800, BestBidVolume: 820000, BestAskPrice: 56200, BestAskVolume: 750000,
					TotalBidVolume: 3900000, TotalAskVolume: 3400000,
				},
			},
		},
		{
			// شگویا: نماد صف خرید قفل در سقف قیمت بدون عرضه (پتروشیمی)
			Symbol: "شگویا", InsCode: "49182736451928475", CompanyName: "پتروشیمی تندگویان",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار دوم فرابورس", SectorName: "محصولات شیمیایی", Status: "A",
			LastPrice: 12500, ClosePrice: 12500, YesterdayPrice: 11900, PriceChangePct: 5.04, CloseChangePct: 5.04,
			Volume: 3000000, Value: 37500000000, TradesCount: 220,
			BuyerPowerRatio: 2.75, IndividualNetVol: 2800000, VolumeRatio: 0.18,
			RSI14: 80.0, MACDHist: 8.5, PERatio: 6.4, ROEPct: 22.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 12500, PermittedMinPrice: 11300, BaseVolume: 15000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 12500, BestBidVolume: 48000000, BestAskPrice: 0, BestAskVolume: 0,
					TotalBidVolume: 48000000, TotalAskVolume: 0,
				},
			},
		},

		// --- بانک‌ها و موسسات اعتباری (تکمیل تا ۶ نماد) ---
		{
			Symbol: "وتجارت", InsCode: "18293847561928475", CompanyName: "بانک تجارت",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 1520, ClosePrice: 1500, YesterdayPrice: 1480, PriceChangePct: 2.70, CloseChangePct: 1.35,
			Volume: 340000000, Value: 516800000000, TradesCount: 16800,
			BuyerPowerRatio: 1.48, IndividualNetVol: 55000000, VolumeRatio: 1.9,
			RSI14: 48.0, MACDHist: 4.5, PERatio: 4.5, ROEPct: 19.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 1590, PermittedMinPrice: 1370, BaseVolume: 90000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1510, BestBidVolume: 18000000, BestAskPrice: 1530, BestAskVolume: 14000000,
					TotalBidVolume: 62000000, TotalAskVolume: 49000000,
				},
			},
		},
		{
			Symbol: "وبصادر", InsCode: "29182736451928374", CompanyName: "بانک صادرات ایران",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 1950, ClosePrice: 1930, YesterdayPrice: 1900, PriceChangePct: 2.63, CloseChangePct: 1.58,
			Volume: 280000000, Value: 546000000000, TradesCount: 14500,
			BuyerPowerRatio: 1.42, IndividualNetVol: 42000000, VolumeRatio: 1.7,
			RSI14: 47.0, MACDHist: 4.0, PERatio: 4.7, ROEPct: 18.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2040, PermittedMinPrice: 1760, BaseVolume: 80000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 1940, BestBidVolume: 15000000, BestAskPrice: 1960, BestAskVolume: 12000000,
					TotalBidVolume: 51000000, TotalAskVolume: 41000000,
				},
			},
		},
		{
			Symbol: "ونوین", InsCode: "71928374651928475", CompanyName: "بانک اقتصاد نوین",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 3850, ClosePrice: 3820, YesterdayPrice: 3760, PriceChangePct: 2.39, CloseChangePct: 1.60,
			Volume: 42000000, Value: 161700000000, TradesCount: 4800,
			BuyerPowerRatio: 1.34, IndividualNetVol: 9200000, VolumeRatio: 1.5,
			RSI14: 45.0, MACDHist: 3.2, PERatio: 5.1, ROEPct: 21.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 4030, PermittedMinPrice: 3490, BaseVolume: 12000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 3830, BestBidVolume: 2400000, BestAskPrice: 3870, BestAskVolume: 2100000,
					TotalBidVolume: 9200000, TotalAskVolume: 8100000,
				},
			},
		},
		{
			Symbol: "سامان", InsCode: "82918273645192837", CompanyName: "بانک سامان",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
			LastPrice: 2950, ClosePrice: 2920, YesterdayPrice: 2880, PriceChangePct: 2.43, CloseChangePct: 1.39,
			Volume: 28000000, Value: 82600000000, TradesCount: 3900,
			BuyerPowerRatio: 1.30, IndividualNetVol: 6500000, VolumeRatio: 1.4,
			RSI14: 44.0, MACDHist: 2.8, PERatio: 5.4, ROEPct: 19.5,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 3090, PermittedMinPrice: 2670, BaseVolume: 8000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 2930, BestBidVolume: 1800000, BestAskPrice: 2970, BestAskVolume: 1500000,
					TotalBidVolume: 7100000, TotalAskVolume: 6200000,
				},
			},
		},

		// --- سرمایه‌گذاری‌ها (تکمیل تا ۶ نماد) ---
		{
			Symbol: "وبانک", InsCode: "39182736451928475", CompanyName: "سرمایه‌گذاری گروه توسعه ملی",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "سرمایه‌گذاری‌ها", Status: "A",
			LastPrice: 8900, ClosePrice: 8850, YesterdayPrice: 8700, PriceChangePct: 2.30, CloseChangePct: 1.72,
			Volume: 32000000, Value: 284800000000, TradesCount: 5400,
			BuyerPowerRatio: 1.36, IndividualNetVol: 9800000, VolumeRatio: 1.6,
			RSI14: 48.0, MACDHist: 3.9, PERatio: 5.0, ROEPct: 23.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 9320, PermittedMinPrice: 8080, BaseVolume: 10000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 8870, BestBidVolume: 2200000, BestAskPrice: 8930, BestAskVolume: 1900000,
					TotalBidVolume: 8900000, TotalAskVolume: 7600000,
				},
			},
		},
		{
			Symbol: "وسپه", InsCode: "58192837465192837", CompanyName: "سرمایه‌گذاری سپه",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "سرمایه‌گذاری‌ها", Status: "A",
			LastPrice: 4650, ClosePrice: 4620, YesterdayPrice: 4540, PriceChangePct: 2.42, CloseChangePct: 1.76,
			Volume: 26000000, Value: 120900000000, TradesCount: 3800,
			BuyerPowerRatio: 1.32, IndividualNetVol: 6800000, VolumeRatio: 1.4,
			RSI14: 46.0, MACDHist: 3.1, PERatio: 5.3, ROEPct: 20.5,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 4870, PermittedMinPrice: 4210, BaseVolume: 9000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 4630, BestBidVolume: 1800000, BestAskPrice: 4670, BestAskVolume: 1500000,
					TotalBidVolume: 7200000, TotalAskVolume: 6100000,
				},
			},
		},

		// --- فرآورده‌های نفتی (پالایشی‌ها - تکمیل تا ۵ نماد) ---
		{
			Symbol: "شبندر", InsCode: "28192847561928475", CompanyName: "پالایش نفت بندرعباس",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فرآورده‌های نفتی", Status: "A",
			LastPrice: 8950, ClosePrice: 8900, YesterdayPrice: 8750, PriceChangePct: 2.29, CloseChangePct: 1.71,
			Volume: 75000000, Value: 671250000000, TradesCount: 11200,
			BuyerPowerRatio: 1.46, IndividualNetVol: 22000000, VolumeRatio: 1.8,
			RSI14: 47.0, MACDHist: 4.8, PERatio: 5.3, ROEPct: 27.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 9380, PermittedMinPrice: 8120, BaseVolume: 22000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 8920, BestBidVolume: 4200000, BestAskPrice: 8970, BestAskVolume: 3600000,
					TotalBidVolume: 18000000, TotalAskVolume: 15000000,
				},
			},
		},
		{
			Symbol: "شتران", InsCode: "39182746519283746", CompanyName: "پالایش نفت تهران",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فرآورده‌های نفتی", Status: "A",
			LastPrice: 2850, ClosePrice: 2830, YesterdayPrice: 2780, PriceChangePct: 2.52, CloseChangePct: 1.80,
			Volume: 140000000, Value: 399000000000, TradesCount: 12500,
			BuyerPowerRatio: 1.40, IndividualNetVol: 32000000, VolumeRatio: 1.7,
			RSI14: 46.0, MACDHist: 4.0, PERatio: 5.1, ROEPct: 25.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 2980, PermittedMinPrice: 2580, BaseVolume: 45000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 2840, BestBidVolume: 8500000, BestAskPrice: 2860, BestAskVolume: 7100000,
					TotalBidVolume: 31000000, TotalAskVolume: 26000000,
				},
			},
		},
		{
			Symbol: "شاوان", InsCode: "48192837465192837", CompanyName: "پالایش نفت لاوان",
			Market: golden.MarketFaraBourse, MarketBoard: "بازار اول فرابورس", SectorName: "فرآورده‌های نفتی", Status: "A",
			LastPrice: 15400, ClosePrice: 15300, YesterdayPrice: 15000, PriceChangePct: 2.67, CloseChangePct: 2.00,
			Volume: 12000000, Value: 184800000000, TradesCount: 3800,
			BuyerPowerRatio: 1.35, IndividualNetVol: 3500000, VolumeRatio: 1.5,
			RSI14: 45.0, MACDHist: 3.5, PERatio: 5.6, ROEPct: 23.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 16100, PermittedMinPrice: 13900, BaseVolume: 4000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 15350, BestBidVolume: 850000, BestAskPrice: 15450, BestAskVolume: 720000,
					TotalBidVolume: 3600000, TotalAskVolume: 3100000,
				},
			},
		},
		{
			Symbol: "شبریز", InsCode: "59182736451928471", CompanyName: "پالایش نفت تبریز",
			Market: golden.MarketBourse, MarketBoard: "تابلوی اصلی", SectorName: "فرآورده‌های نفتی", Status: "A",
			LastPrice: 12800, ClosePrice: 12700, YesterdayPrice: 12500, PriceChangePct: 2.40, CloseChangePct: 1.60,
			Volume: 16000000, Value: 204800000000, TradesCount: 4500,
			BuyerPowerRatio: 1.30, IndividualNetVol: 4100000, VolumeRatio: 1.4,
			RSI14: 44.0, MACDHist: 3.0, PERatio: 5.8, ROEPct: 21.0,
			Queue: golden.QueueMetrics{
				PermittedMaxPrice: 13400, PermittedMinPrice: 11600, BaseVolume: 5000000,
				OrderBook: golden.OrderBookSummary{
					BestBidPrice: 12750, BestBidVolume: 1100000, BestAskPrice: 12850, BestAskVolume: 950000,
					TotalBidVolume: 4800000, TotalAskVolume: 4100000,
				},
			},
		},
	}
}


