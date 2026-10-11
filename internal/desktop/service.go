package desktop

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formulalab"
	"mcp-market/internal/analysis/fundamentals"
	"mcp-market/internal/config"
	"mcp-market/internal/contract"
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

// Service provides the desktop IPC bridge bound to Wails.
// It directly interfaces with existing internal providers, config, and contracts.
type Service struct {
	cfg          *config.Config
	tsetmcClient *tsetmc.Client
	startTime    time.Time
	appCtx       context.Context
	cancel       context.CancelFunc
	mu           sync.RWMutex

	featureReg   *features.Registry
	fundStore    fundamentals.Store
	lifecycleMgr *formulalab.LifecycleManager
}

// NewService creates a new desktop service instance.
func NewService(cfg *config.Config, client *tsetmc.Client) *Service {
	return &Service{
		cfg:          cfg,
		tsetmcClient: client,
		startTime:    time.Now(),
		featureReg:   features.DefaultRegistry(),
		fundStore:    fundamentals.NewMemoryStore(),
		lifecycleMgr: formulalab.NewLifecycleManager(),
	}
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

