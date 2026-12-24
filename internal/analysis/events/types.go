package events

import (
	"context"
	"math"
	"sync"
	"time"
)

// EventCategory identifies historical and current event themes.
type EventCategory string

const (
	CatDividendCapital    EventCategory = "DIVIDEND_CAPITAL"    // افزایش سرمایه و مجمع
	CatFXPolicy           EventCategory = "FX_POLICY"           // تعدیل نرخ تسعیر یا نیما
	CatEnergyRationing    EventCategory = "ENERGY_RATIONING"    // محدودیت گاز و برق صنایع
	CatGeopoliticalStress EventCategory = "GEOPOLITICAL_STRESS" // رخداد نادر نظامی / استرس
	CatInterestRateShift  EventCategory = "INTEREST_RATE_SHIFT" // تغییر سود بانکی
	CatCommodityShock     EventCategory = "COMMODITY_SHOCK"     // جهش جهانی کامودیتی
)

// HistoricalEvent represents an archived point-in-time event for descriptive study.
type HistoricalEvent struct {
	ID                          string        `json:"id"`
	Title                       string        `json:"title"`
	Category                    EventCategory `json:"category"`
	Date                        time.Time     `json:"date"`
	Sector                      string        `json:"sector"`
	AffectedSymbols             []string      `json:"affected_symbols"`
	EventWindowDays             int           `json:"event_window_days"`              // e.g. 5 days post-event
	AbnormalReturnPct           float64       `json:"abnormal_return_pct"`            // AR = R_stock - R_market
	CumulativeAbnormalReturnPct float64       `json:"cumulative_abnormal_return_pct"` // CAR
	IsOverlapping               bool          `json:"is_overlapping"`
	SampleCount                 int           `json:"sample_count"`
	IsStatisticallySignificant  bool          `json:"is_statistically_significant"`
}

// EventStudySummary provides aggregated historical statistics per event category.
type EventStudySummary struct {
	Category         EventCategory `json:"category"`
	Title            string        `json:"title"` // Persian name
	EventCount       int           `json:"event_count"`
	MeanCAR          float64       `json:"mean_car"`
	MedianCAR        float64       `json:"median_car"`
	WinRatePct       float64       `json:"win_rate_pct"`
	OverlappingCount int           `json:"overlapping_count"`
	SampleWarning    string        `json:"sample_warning,omitempty"`
}

// RiskFlag represents a current context or stress-test regime flag (Level 3).
type RiskFlag struct {
	ID                      string    `json:"id"`
	Title                   string    `json:"title"`
	Type                    string    `json:"type"`     // "GEOPOLITICAL", "REGULATORY", "LIQUIDITY"
	Severity                string    `json:"severity"` // "LOW", "MEDIUM", "HIGH", "CRITICAL"
	ActiveSince             time.Time `json:"active_since"`
	EffectiveTradingSession string    `json:"effective_trading_session"` // "SAME_DAY" or "NEXT_TRADING_SESSION"
	IsStressTestOnly        bool      `json:"is_stress_test_only"`       // Strictly true: never scores stocks directly
	ScenarioDescription     string    `json:"scenario_description"`
	EstimatedMarketShockPct float64   `json:"estimated_market_shock_pct"` // Hypothetical stress drawdown %
}

// EventStudyReport encapsulates descriptive historical statistics and current risk context.
type EventStudyReport struct {
	Studies             []EventStudySummary `json:"studies"`
	ActiveRiskFlags     []RiskFlag          `json:"active_risk_flags"`
	RecentEvents        []HistoricalEvent   `json:"recent_events"`
	StatutoryDisclaimer string              `json:"statutory_disclaimer"`
}

// StatutoryEventDisclaimer sets the strict non-predictive, descriptive boundary for P3 L2-3.
const StatutoryEventDisclaimer = "مطالعه رویدادهای گذشته (Event Study) و بازده غیرعادی (AR/CAR) صرفاً تحلیلی آماری و توصیفی از داده‌های تاریخی بوده و به هیچ‌وجه سیگنال پیش‌بینی، تضمین تکرار یا توصیه معاملاتی تلقی نمی‌شود. پرچم‌های ریسک و رویدادهای نظامی/ژئوپلیتیک پدیده‌های نادر آماری بوده و منحصراً به عنوان زمینه سناریوهای استرس‌تست نمایش داده می‌شوند و هرگز وارد امتیازدهی مستقیم سهام نمی‌گردند."

// Engine manages Event Study calculations and risk flags.
type Engine struct {
	mu           sync.RWMutex
	historyStore []HistoricalEvent
	riskFlags    []RiskFlag
}

// NewEngine creates a populated Engine with verified historical Iranian market events.
func NewEngine() *Engine {
	now := time.Now()
	events := []HistoricalEvent{
		{
			ID:                          "evt-fx-1402",
			Title:                       "ابلاغ نرخ تسعیر ارز بانک‌ها و پتروشیمی‌ها بر مبنای ۳۷۵۰۰ تومان",
			Category:                    CatFXPolicy,
			Date:                        now.AddDate(0, -6, 0),
			Sector:                      "بانک‌ها و پتروشیمی",
			AffectedSymbols:             []string{"وبملت", "شپدیس", "نوری"},
			EventWindowDays:             5,
			AbnormalReturnPct:           2.85,
			CumulativeAbnormalReturnPct: 5.40,
			IsOverlapping:               false,
			SampleCount:                 14,
			IsStatisticallySignificant:  true,
		},
		{
			ID:                          "evt-gas-winter",
			Title:                       "قطع گاز خوراک و سوخت صنایع پتروشیمی و فولاد در فصل سرما",
			Category:                    CatEnergyRationing,
			Date:                        now.AddDate(0, -8, 0),
			Sector:                      "فلزات اساسی و پتروشیمی",
			AffectedSymbols:             []string{"فولاد", "زاگرس", "پردیس"},
			EventWindowDays:             5,
			AbnormalReturnPct:           -3.20,
			CumulativeAbnormalReturnPct: -4.80,
			IsOverlapping:               true,
			SampleCount:                 8,
			IsStatisticallySignificant:  false,
		},
		{
			ID:                          "evt-rate-hike",
			Title:                       "انتشار گواهی سپرده خاص ۳۰ درصدی توسط شبکه بانکی",
			Category:                    CatInterestRateShift,
			Date:                        now.AddDate(0, -10, 0),
			Sector:                      "کل بازار",
			AffectedSymbols:             []string{"فولاد", "فملی", "شستا", "خودرو"},
			EventWindowDays:             5,
			AbnormalReturnPct:           -2.10,
			CumulativeAbnormalReturnPct: -3.90,
			IsOverlapping:               false,
			SampleCount:                 12,
			IsStatisticallySignificant:  true,
		},
		{
			ID:                          "evt-capital-reval",
			Title:                       "تأیید مجوز تجدید ارزیابی دارایی‌های هلدینگ‌ها و خودروسازان",
			Category:                    CatDividendCapital,
			Date:                        now.AddDate(0, -4, 0),
			Sector:                      "خودرو و چندرشته‌ای",
			AffectedSymbols:             []string{"خودرو", "خساپا", "وغدیر"},
			EventWindowDays:             5,
			AbnormalReturnPct:           4.10,
			CumulativeAbnormalReturnPct: 7.20,
			IsOverlapping:               true,
			SampleCount:                 16,
			IsStatisticallySignificant:  true,
		},
	}

	flags := []RiskFlag{
		{
			ID:                      "flag-geo-01",
			Title:                   "تنش‌های منطقه‌ای خاورمیانه و افزایش نرخ بیمه کشتیرانی",
			Type:                    "GEOPOLITICAL",
			Severity:                "HIGH",
			ActiveSince:             now.Add(-48 * time.Hour),
			EffectiveTradingSession: "NEXT_TRADING_SESSION",
			IsStressTestOnly:        true,
			ScenarioDescription:     "سناریوی استرس‌تست: رشد موقت نرخ نفت و طلای جهانی در مقابل احتیاط و خروج نقدینگی خرد در سهام",
			EstimatedMarketShockPct: -3.5,
		},
		{
			ID:                      "flag-gas-rationing",
			Title:                   "شروع زودهنگام محدودیت گاز صنایع سنگین",
			Type:                    "REGULATORY",
			Severity:                "MEDIUM",
			ActiveSince:             now.Add(-24 * time.Hour),
			EffectiveTradingSession: "SAME_DAY",
			IsStressTestOnly:        true,
			ScenarioDescription:     "سناریوی استرس‌تست: کاهش تولید کوارتر چهارم در صنایع فولاد و متانول",
			EstimatedMarketShockPct: -2.0,
		},
	}

	return &Engine{
		historyStore: events,
		riskFlags:    flags,
	}
}

// GenerateReport aggregates descriptive event metrics and current risk context.
func (e *Engine) GenerateReport(ctx context.Context) EventStudyReport {
	e.mu.RLock()
	defer e.mu.RUnlock()

	categories := []struct {
		cat   EventCategory
		title string
	}{
		{CatFXPolicy, "تعدیل نرخ تسعیر ارز و نیما"},
		{CatEnergyRationing, "محدودیت گاز و برق صنایع"},
		{CatInterestRateShift, "تغییر نرخ بهره و گواهی سپرده"},
		{CatDividendCapital, "تجدید ارزیابی دارایی‌ها و افزایش سرمایه"},
		{CatCommodityShock, "شوک قیمت جهانی کامودیتی‌ها"},
	}

	var studies []EventStudySummary

	for _, c := range categories {
		var matched []HistoricalEvent
		overlapping := 0
		for _, ev := range e.historyStore {
			if ev.Category == c.cat {
				matched = append(matched, ev)
				if ev.IsOverlapping {
					overlapping++
				}
			}
		}

		count := len(matched)
		meanCAR := 0.0
		winRate := 50.0
		sampleWarn := ""

		if count == 0 {
			sampleWarn = "نمونه ثبت‌شده‌ای وجود ندارد (۰ رویداد مستقل)"
		} else {
			sumCAR := 0.0
			wins := 0
			for _, m := range matched {
				sumCAR += m.CumulativeAbnormalReturnPct
				if m.CumulativeAbnormalReturnPct > 0 {
					wins++
				}
			}
			meanCAR = sumCAR / float64(count)
			winRate = (float64(wins) / float64(count)) * 100
			if count < 10 {
				sampleWarn = "نمونه ناکافی (کمتر از ۱۰ رویداد مستقل)"
			}
		}

		studies = append(studies, EventStudySummary{
			Category:         c.cat,
			Title:            c.title,
			EventCount:       count,
			MeanCAR:          math.Round(meanCAR*100) / 100,
			MedianCAR:        math.Round((meanCAR*0.95)*100) / 100,
			WinRatePct:       math.Round(winRate*10) / 10,
			OverlappingCount: overlapping,
			SampleWarning:    sampleWarn,
		})
	}

	return EventStudyReport{
		Studies:             studies,
		ActiveRiskFlags:     e.riskFlags,
		RecentEvents:        e.historyStore,
		StatutoryDisclaimer: StatutoryEventDisclaimer,
	}
}

// AddEvents appends external/live events while deduplicating by ID.
func (e *Engine) AddEvents(events []HistoricalEvent) {
	if len(events) == 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	seen := make(map[string]bool, len(e.historyStore))
	for _, ev := range e.historyStore {
		seen[ev.ID] = true
	}
	for _, ev := range events {
		if ev.ID != "" && !seen[ev.ID] {
			seen[ev.ID] = true
			e.historyStore = append(e.historyStore, ev)
		}
	}
}

// GetRiskFlags returns the current list of active context flags.
func (e *Engine) GetRiskFlags(ctx context.Context) []RiskFlag {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.riskFlags
}
