package macro

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MacroCategory represents the grouping of macro variables.
type MacroCategory string

const (
	CategoryCurrency  MacroCategory = "CURRENCY"
	CategoryGold      MacroCategory = "GOLD"
	CategoryEnergy    MacroCategory = "ENERGY"
	CategoryMetals    MacroCategory = "METALS"
	CategoryPetrochem MacroCategory = "PETROCHEM"
	CategoryRates     MacroCategory = "RATES"
	CategoryInflation MacroCategory = "INFLATION"
)

// MacroIndicator represents a single quantitative macro variable with verified release time.
type MacroIndicator struct {
	ID                      string        `json:"id"`
	Name                    string        `json:"name"` // Persian title
	Category                MacroCategory `json:"category"`
	Unit                    string        `json:"unit"`
	Value                   float64       `json:"value"`
	PreviousValue           float64       `json:"previous_value"`
	ChangePct               float64       `json:"change_pct"`
	PublishedAt             time.Time     `json:"published_at"`              // Official point-in-time timestamp
	TradingSessionEffective string        `json:"trading_session_effective"` // "SAME_DAY" or "NEXT_TRADING_SESSION"
	Source                  string        `json:"source"`                    // Official primary source
	IsAvailable             bool          `json:"is_available"`              // Health/source reachability
	IsStale                 bool          `json:"is_stale"`                  // If data is older than threshold
	IsManual                bool          `json:"is_manual,omitempty"`       // True when supplied via local verified override
	FeatureCandidateKey     string        `json:"feature_candidate_key"`     // e.g. "macro_usd_free_pct"
	Notes                   string        `json:"notes,omitempty"`
}

// MacroSeriesPoint represents a historical observation point.
type MacroSeriesPoint struct {
	Date      string  `json:"date"` // Shamsi/Gregorian representation
	Value     float64 `json:"value"`
	ChangePct float64 `json:"change_pct"`
}

// MacroSeries holds chronological observations for an indicator.
type MacroSeries struct {
	IndicatorID string             `json:"indicator_id"`
	Name        string             `json:"name"`
	Unit        string             `json:"unit"`
	Source      string             `json:"source,omitempty"`
	IsSynthetic bool               `json:"is_synthetic,omitempty"`
	Points      []MacroSeriesPoint `json:"points"`
}

// MacroSnapshot summarizes all macro variables and candidate features for FormulaLab/ResearchLab.
type MacroSnapshot struct {
	AsOf                 time.Time        `json:"as_of"`
	Indicators           []MacroIndicator `json:"indicators"`
	CandidateFeatureKeys []string         `json:"candidate_feature_keys"`
	StatutoryDisclaimer  string           `json:"statutory_disclaimer"`
}

// Provider defines the interface for acquiring verified macro data.
type Provider interface {
	GetSnapshot(ctx context.Context) (*MacroSnapshot, error)
	GetHistory(ctx context.Context, indicatorID string, limit int) (*MacroSeries, error)
}

// MemoryProvider is a deterministic, offline-capable in-memory macro data provider.
type MemoryProvider struct {
	mu         sync.RWMutex
	indicators map[string]MacroIndicator
	histories  map[string][]MacroSeriesPoint
}

// StatutoryMacroDisclaimer specifies the regulatory and statistical boundary for macro features.
const StatutoryMacroDisclaimer = "متغیرهای شاخص‌های کلان عددی (نرخ ارز، نفت، طلا، فلزات، بهره و تورم) صرفاً به عنوان ویژگی‌های کاندید (Candidate Features) در آزمایشگاه روش و بکتست ارائه شده و تا زمانی که اثربخشی آن‌ها در پنجره‌های آزمون برون‌نمونه‌ای به صورت مستقل اثبات نشده و توسط شخص کاربر صراحتاً تأیید نگردد، به هیچ‌وجه وارد امتیازدهی زنده سهام نخواهند شد."

// NewMemoryProvider initializes a rich set of Iranian market macro indicators.
func NewMemoryProvider() *MemoryProvider {
	now := time.Now()
	// Market closes at 12:30 Tehran time; check if published after close
	sessionRule := "SAME_DAY"
	if now.Hour() >= 13 {
		sessionRule = "NEXT_TRADING_SESSION"
	}

	p := &MemoryProvider{
		indicators: make(map[string]MacroIndicator),
		histories:  make(map[string][]MacroSeriesPoint),
	}

	rawList := []MacroIndicator{
		{
			ID:                      "USD_FREE",
			Name:                    "دلار آزاد (تهران)",
			Category:                CategoryCurrency,
			Unit:                    "ریال",
			Value:                   615000,
			PreviousValue:           612000,
			ChangePct:               0.49,
			PublishedAt:             now.Add(-2 * time.Hour),
			TradingSessionEffective: sessionRule,
			Source:                  "مرکز داده‌های ارزی بازار",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_usd_free_pct",
			Notes:                   "نرخ معاملات نقدی فردوسی",
		},
		{
			ID:                      "USD_NIMA",
			Name:                    "حواله دلار نیما / مرکز مبادله",
			Category:                CategoryCurrency,
			Unit:                    "ریال",
			Value:                   485000,
			PreviousValue:           484200,
			ChangePct:               0.17,
			PublishedAt:             now.Add(-4 * time.Hour),
			TradingSessionEffective: "SAME_DAY",
			Source:                  "بانک مرکزی ج.ا.ا",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_usd_nima_pct",
			Notes:                   "نرخ رسمی تخصیص کالاهای اساسی و صنایع",
		},
		{
			ID:                      "BRENT_OIL",
			Name:                    "نفت خام برنت جهانی",
			Category:                CategoryEnergy,
			Unit:                    "دلار/بشکه",
			Value:                   78.40,
			PreviousValue:           77.10,
			ChangePct:               1.69,
			PublishedAt:             now.Add(-1 * time.Hour),
			TradingSessionEffective: sessionRule,
			Source:                  "ICE / Platts Benchmark",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_brent_oil_pct",
			Notes:                   "شاخص جهانی مؤثر بر صنایع پتروپالایشی",
		},
		{
			ID:                      "GOLD_OUNCE",
			Name:                    "انس جهانی طلا",
			Category:                CategoryGold,
			Unit:                    "دلار/انس",
			Value:                   2655.80,
			PreviousValue:           2648.20,
			ChangePct:               0.29,
			PublishedAt:             now.Add(-30 * time.Minute),
			TradingSessionEffective: sessionRule,
			Source:                  "LBMA / COMEX",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_gold_ounce_pct",
			Notes:                   "پشتوانه ارزش صندوق‌های طلای بورس کالا",
		},
		{
			ID:                      "COIN_EMAMI",
			Name:                    "سکه تمام بهار آزادی طرح جدید (امامی)",
			Category:                CategoryGold,
			Unit:                    "ریال",
			Value:                   495000000,
			PreviousValue:           491000000,
			ChangePct:               0.81,
			PublishedAt:             now.Add(-2 * time.Hour),
			TradingSessionEffective: sessionRule,
			Source:                  "اتحادیه طلا و صرافان تهران",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_coin_emami_pct",
			Notes:                   "شاخص حباب سکه و تقاضای احتیاطی نقدینگی",
		},
		{
			ID:                      "COPPER_LME",
			Name:                    "مس کاتد (بورس فلزات لندن LME)",
			Category:                CategoryMetals,
			Unit:                    "دلار/تن",
			Value:                   9820,
			PreviousValue:           9740,
			ChangePct:               0.82,
			PublishedAt:             now.Add(-5 * time.Hour),
			TradingSessionEffective: "SAME_DAY",
			Source:                  "London Metal Exchange",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_copper_lme_pct",
			Notes:                   "متغیر اساسی قیمت‌گذاری فملی و صنایع وابسته",
		},
		{
			ID:                      "UREA_GLOBAL",
			Name:                    "اوره گرانول جهانی (خلیج فارس)",
			Category:                CategoryPetrochem,
			Unit:                    "دلار/تن",
			Value:                   345,
			PreviousValue:           342,
			ChangePct:               0.88,
			PublishedAt:             now.Add(-24 * time.Hour),
			TradingSessionEffective: "SAME_DAY",
			Source:                  "Fertecon / Argus",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_urea_global_pct",
			Notes:                   "نرخ تسویه شرکت‌های اوره‌ساز پتروشیمی (شپدیس، کرماشا، پردیس)",
		},
		{
			ID:                      "INTERBANK_RATE",
			Name:                    "نرخ سود بین‌بانکی",
			Category:                CategoryRates,
			Unit:                    "درصد سالانه",
			Value:                   23.85,
			PreviousValue:           23.78,
			ChangePct:               0.29,
			PublishedAt:             now.Add(-48 * time.Hour),
			TradingSessionEffective: "SAME_DAY",
			Source:                  "بانک مرکزی ج.ا.ا",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_interbank_rate",
			Notes:                   "هزینه تأمین مالی بانک‌ها و رقیب بازدهی نقدی بورس",
		},
		{
			ID:                      "INFLATION_CPI",
			Name:                    "تورم نقطه به نقطه رسمی (CPI)",
			Category:                CategoryInflation,
			Unit:                    "درصد سالانه",
			Value:                   31.9,
			PreviousValue:           32.4,
			ChangePct:               -1.54,
			PublishedAt:             now.Add(-120 * time.Hour),
			TradingSessionEffective: "SAME_DAY",
			Source:                  "مرکز آمار ایران",
			IsAvailable:             true,
			IsStale:                 false,
			FeatureCandidateKey:     "macro_inflation_cpi",
			Notes:                   "شاخص سنجش بازده واقعی دارایی‌ها در اقتصاد تورمی",
		},
	}

	for _, ind := range rawList {
		p.indicators[ind.ID] = ind
		// Generate 30 daily sample history points for charts and series
		var pts []MacroSeriesPoint
		val := ind.Value
		for day := 30; day >= 0; day-- {
			dt := now.AddDate(0, 0, -day).Format("2006-01-02")
			chg := float64((day*7)%9-4) * 0.25
			pts = append(pts, MacroSeriesPoint{
				Date:      dt,
				Value:     val * (1.0 - float64(day)*0.003 + chg*0.01),
				ChangePct: chg,
			})
		}
		p.histories[ind.ID] = pts
	}

	return p
}

// GetSnapshot returns the current state of all monitored macro indicators.
func (p *MemoryProvider) GetSnapshot(ctx context.Context) (*MacroSnapshot, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var list []MacroIndicator
	var keys []string
	for _, ind := range p.indicators {
		list = append(list, ind)
		if ind.FeatureCandidateKey != "" {
			keys = append(keys, ind.FeatureCandidateKey)
		}
	}

	return &MacroSnapshot{
		AsOf:                 time.Now(),
		Indicators:           list,
		CandidateFeatureKeys: keys,
		StatutoryDisclaimer:  StatutoryMacroDisclaimer,
	}, nil
}

// GetHistory returns historical points for a given indicator ID.
func (p *MemoryProvider) GetHistory(ctx context.Context, indicatorID string, limit int) (*MacroSeries, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	ind, ok := p.indicators[indicatorID]
	if !ok {
		return nil, fmt.Errorf("شاخص کلان با شناسه %s یافت نشد", indicatorID)
	}

	pts := p.histories[indicatorID]
	if limit > 0 && len(pts) > limit {
		pts = pts[len(pts)-limit:]
	}

	return &MacroSeries{
		IndicatorID: ind.ID,
		Name:        ind.Name,
		Unit:        ind.Unit,
		Source:      "offline_baseline",
		IsSynthetic: true,
		Points:      pts,
	}, nil
}

// CalculateTradingSessionEffective determines whether a macro event applies to the current or next session.
func CalculateTradingSessionEffective(publishTime time.Time, marketCloseHour int, marketCloseMinute int) string {
	tehranLoc := time.FixedZone("Asia/Tehran", 3*3600+1800)
	tInTehran := publishTime.In(tehranLoc)
	closeTime := time.Date(
		tInTehran.Year(),
		tInTehran.Month(),
		tInTehran.Day(),
		marketCloseHour,
		marketCloseMinute,
		0,
		0,
		tehranLoc,
	)

	if tInTehran.After(closeTime) {
		return "NEXT_TRADING_SESSION"
	}
	return "SAME_DAY"
}
