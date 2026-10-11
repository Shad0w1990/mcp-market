package desktop

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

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

// Service provides the desktop IPC bridge bound to Wails.
// It directly interfaces with existing internal providers, config, and contracts.
type Service struct {
	cfg          *config.Config
	tsetmcClient *tsetmc.Client
	startTime    time.Time
	appCtx       context.Context
	cancel       context.CancelFunc
	mu           sync.RWMutex
}

// NewService creates a new desktop service instance.
func NewService(cfg *config.Config, client *tsetmc.Client) *Service {
	return &Service{
		cfg:          cfg,
		tsetmcClient: client,
		startTime:    time.Now(),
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

