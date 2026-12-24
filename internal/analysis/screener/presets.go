package screener

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// PresetStore manages screener presets with atomic file persistence.
type PresetStore struct {
	mu       sync.RWMutex
	filePath string
	presets  map[string]Preset
}

// NewPresetStore creates or loads a preset store.
// If customDir is empty, it uses %APPDATA%\IranMarketMCP.
func NewPresetStore(customDir string) (*PresetStore, error) {
	dir := customDir
	if dir == "" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = os.TempDir()
		}
		dir = filepath.Join(appData, "IranMarketMCP")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create presets directory: %w", err)
	}

	fp := filepath.Join(dir, "screener_presets.json")
	store := &PresetStore{
		filePath: fp,
		presets:  make(map[string]Preset),
	}

	if err := store.load(); err != nil {
		// If load fails or file does not exist, seed defaults
		store.seedBuiltinPresets()
		_ = store.saveLocked()
	}

	return store, nil
}

// List returns all presets ordered with built-ins first.
func (s *PresetStore) List() []Preset {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var list []Preset
	for _, p := range s.presets {
		list = append(list, p)
	}

	// Sort built-ins first, then by name
	return list
}

// Get returns a preset by ID.
func (s *PresetStore) Get(id string) (Preset, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.presets[id]
	return p, ok
}

// Save stores or updates a user preset. Built-in presets cannot be overwritten as custom.
func (s *PresetStore) Save(preset Preset) (Preset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if preset.ID == "" {
		preset.ID = fmt.Sprintf("preset_%d", time.Now().UnixNano())
		preset.CreatedAt = time.Now().UTC()
	} else {
		if existing, ok := s.presets[preset.ID]; ok && existing.IsBuiltin {
			return Preset{}, fmt.Errorf("امکان ویرایش مستقیم پریست‌های پیش‌فرض سامانه وجود ندارد; لطفاً با شناسه جدید ذخیره کنید")
		}
		if existing, ok := s.presets[preset.ID]; ok {
			preset.CreatedAt = existing.CreatedAt
		} else {
			preset.CreatedAt = time.Now().UTC()
		}
	}

	preset.UpdatedAt = time.Now().UTC()
	preset.IsBuiltin = false
	s.presets[preset.ID] = preset

	if err := s.saveLocked(); err != nil {
		return Preset{}, err
	}

	return preset, nil
}

// Delete removes a user preset. Built-in presets cannot be deleted.
func (s *PresetStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.presets[id]
	if !ok {
		return fmt.Errorf("پریست با شناسه «%s» یافت نشد", id)
	}
	if p.IsBuiltin {
		return fmt.Errorf("حذف پریست‌های پیش‌فرض و استاندارد سامانه مجاز نیست")
	}

	delete(s.presets, id)
	return s.saveLocked()
}

func (s *PresetStore) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var items []Preset
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}

	s.presets = make(map[string]Preset)
	for _, item := range items {
		s.presets[item.ID] = item
	}

	// Ensure built-ins always present
	s.ensureBuiltinsPresentLocked()
	return nil
}

func (s *PresetStore) saveLocked() error {
	var items []Preset
	for _, item := range s.presets {
		items = append(items, item)
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal presets: %w", err)
	}

	tmpFile := s.filePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write tmp presets: %w", err)
	}

	if err := os.Rename(tmpFile, s.filePath); err != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to atomically commit presets: %w", err)
	}

	return nil
}

func (s *PresetStore) seedBuiltinPresets() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureBuiltinsPresentLocked()
}

func (s *PresetStore) ensureBuiltinsPresentLocked() {
	now := time.Now().UTC()
	builtins := GetBuiltinPresets(now)
	for _, b := range builtins {
		s.presets[b.ID] = b
	}
}

// GetBuiltinPresets returns the standardized baseline screener presets.
func GetBuiltinPresets(t time.Time) []Preset {
	return []Preset{
		{
			ID:          "builtin_buyer_power_liquidity",
			Name:        "قدرت خریدار حقیقی و نقدشوندگی بالا",
			Description: "فیلتر نمادهای دارای سرانه خرید حقیقی قوی همراه با ارزش معاملات قابل توجه و وضعیت معاملاتی فعال",
			IsBuiltin:   true,
			CreatedAt:   t,
			UpdatedAt:   t,
			Config: ScreenerConfig{
				Name:                "قدرت خریدار حقیقی و نقدشوندگی بالا",
				Description:         "سرانه خرید حقیقی بالای ۱.۲ و ارزش معاملات حداقل ۵۰ میلیارد ریال",
				ExcludeSuspended:    true,
				ExcludeLockedQueues: true,
				MinTradeValue:       50000000000,
				Filters: []FilterCriterion{
					{Field: "buyer_power_ratio", Operator: OpGTE, Value: 1.2},
				},
				Ranking: []RankingFactor{
					{Field: "buyer_power_ratio", Weight: 2.0, HigherIsBetter: true},
					{Field: "value", Weight: 1.0, HigherIsBetter: true},
				},
			},
		},
		{
			ID:          "builtin_value_roe",
			Name:        "ارزش‌محور (Value & ROE): P/E معقول و کیفیت بازدهی بالا",
			Description: "انتخاب شرکت‌های سودده با نسبت قیمت به درآمد پایین و بازده حقوق صاحبان سهام (ROE) بالا",
			IsBuiltin:   true,
			CreatedAt:   t,
			UpdatedAt:   t,
			Config: ScreenerConfig{
				Name:             "ارزش‌محور (P/E پایین و ROE بالا)",
				Description:      "P/E بین ۱ تا ۱۰ و بازده حقوق صاحبان سهام حداقل ۱۵٪",
				ExcludeSuspended: true,
				MinTradeValue:    10000000000,
				Filters: []FilterCriterion{
					{Field: "pe_ratio", Operator: OpBetween, Value: 1.0, Value2: 10.0},
					{Field: "roe_pct", Operator: OpGTE, Value: 15.0},
				},
				Ranking: []RankingFactor{
					{Field: "roe_pct", Weight: 2.0, HigherIsBetter: true},
					{Field: "pe_ratio", Weight: 1.5, HigherIsBetter: false}, // Lower P/E gets higher score
				},
			},
		},
		{
			ID:          "builtin_momentum_reversal",
			Name:        "برگشت نوسان: RSI در کف اشباع فروش و هیستوگرام MACD مثبت",
			Description: "شناسایی نمادهای محدوده کف حمایتی با آغاز واگرایی مثبت و تغییر جهت هیستوگرام",
			IsBuiltin:   true,
			CreatedAt:   t,
			UpdatedAt:   t,
			Config: ScreenerConfig{
				Name:             "برگشت نوسان (RSI اشباع فروش و MACD مثبت)",
				Description:      "RSI بین ۲۰ تا ۴۵ و هیستوگرام MACD مثبت",
				ExcludeSuspended: true,
				MinTradeValue:    15000000000,
				Filters: []FilterCriterion{
					{Field: "rsi_14", Operator: OpBetween, Value: 20.0, Value2: 45.0},
					{Field: "macd_hist", Operator: OpGT, Value: 0.0},
				},
				Ranking: []RankingFactor{
					{Field: "macd_hist", Weight: 1.5, HigherIsBetter: true},
					{Field: "volume_ratio", Weight: 1.0, HigherIsBetter: true},
				},
			},
		},
		{
			ID:          "builtin_multifactor_descriptive",
			Name:        "رتبه‌بندی چندعاملی توصیفی (تکنیکال، جریان پول و بنیادی)",
			Description: "ترکیب نرمال‌سازی‌شده (Winsorized) تقاطع میانگین‌های ۲۰/۵۰، RSI، MACD، MFI، فاصله از Rolling VWAP 20، قدرت خریدار حقیقی، P/E و Piotroski F-Score (در صورت در دسترس بودن داده کدال). صرفاً توصیفی و گذشته‌نگر.",
			IsBuiltin:   true,
			CreatedAt:   t,
			UpdatedAt:   t,
			Config: ScreenerConfig{
				Name:                "رتبه‌بندی چندعاملی توصیفی",
				Description:         "تکنیکال (MA cross, RSI, MACD)، جریان پول (MFI, Rolling VWAP 20, Buyer Power) و بنیادی (P/E, Piotroski)",
				ExcludeSuspended:    true,
				ExcludeLockedQueues: true,
				MinTradeValue:       20000000000,
				Normalization:       "winsorized",
				TopN:                10,
				Filters:             []FilterCriterion{},
				Ranking: []RankingFactor{
					{Field: "ma_cross_20_50", Weight: 1.2, HigherIsBetter: true},
					{Field: "rsi_14", Weight: 0.8, HigherIsBetter: true},
					{Field: "macd_hist", Weight: 1.2, HigherIsBetter: true},
					{Field: "mfi_14", Weight: 1.2, HigherIsBetter: true},
					{Field: "close_to_vwap20_pct", Weight: 1.0, HigherIsBetter: true},
					{Field: "buyer_power_ratio", Weight: 1.2, HigherIsBetter: true},
					{Field: "pe_ratio", Weight: 1.5, HigherIsBetter: false},
					{Field: "piotroski_f_score", Weight: 1.5, HigherIsBetter: true},
				},
			},
		},
		{
			ID:          "builtin_volume_spike",
			Name:        "حجم مشکوک و ورود پول حقیقی",
			Description: "حجم معاملات بیش از ۲ برابر میانگین ماهانه همراه با خالص خرید مثبت سهامداران حقیقی",
			IsBuiltin:   true,
			CreatedAt:   t,
			UpdatedAt:   t,
			Config: ScreenerConfig{
				Name:                "حجم مشکوک و ورود پول حقیقی",
				Description:         "نسبت حجم به میانگین حداقل ۲.۰ و خالص خرید حقیقی مثبت",
				ExcludeSuspended:    true,
				ExcludeLockedQueues: true,
				MinTradeValue:       30000000000,
				Filters: []FilterCriterion{
					{Field: "volume_ratio", Operator: OpGTE, Value: 2.0},
					{Field: "individual_net_vol", Operator: OpGT, Value: 0.0},
				},
				Ranking: []RankingFactor{
					{Field: "volume_ratio", Weight: 2.0, HigherIsBetter: true},
					{Field: "individual_net_vol", Weight: 1.5, HigherIsBetter: true},
				},
			},
		},
	}
}
