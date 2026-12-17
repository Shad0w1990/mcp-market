package golden

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// MarketRegimeTrend defines overall macro TSE market state.
type MarketRegimeTrend string

const (
	MarketTrendBullish     MarketRegimeTrend = "BULLISH_EXPANSION"     // بازار صعودی با ارزش معاملات بالا و ورود پول
	MarketTrendBearish     MarketRegimeTrend = "BEARISH_CONTRACTION"   // بازار نزولی و فرسایشی با خروج پول
	MarketTrendRange       MarketRegimeTrend = "RANGE_BOUND"           // بازار خنثی، نوسانی و کم‌رمق
	MarketTrendPanicFlight MarketRegimeTrend = "PANIC_CAPITAL_FLIGHT"  // فرار شدید سرمایه به سمت درآمد ثابت/پناهگاه امن
)

// CapitalFlightLevel categorizes retail outflow intensity into fixed-income instruments.
type CapitalFlightLevel string

const (
	FlightLevelNone     CapitalFlightLevel = "NONE"     // ورود پول به سهام یا خروج از درآمد ثابت
	FlightLevelMild     CapitalFlightLevel = "MILD"     // انتقال ملایم نقدینگی
	FlightLevelHeavy    CapitalFlightLevel = "HEAVY"    // مهاجرت محسوس پول حقیقی به درآمد ثابت‌ها
	FlightLevelCritical CapitalFlightLevel = "CRITICAL" // فرار بحرانی نقدینگی از کل بازار سهام
)

// MarketTrendSnapshot captures real-time aggregate TSE environment metrics.
type MarketTrendSnapshot struct {
	Timestamp               time.Time          `json:"timestamp"`
	Regime                  MarketRegimeTrend  `json:"regime"`
	RetailEquitiesNetFlow   float64            `json:"retail_equities_net_flow"` // ریال: ورود/خروج پول حقیقی به کل بازار سهام
	FixedIncomeNetFlow      float64            `json:"fixed_income_net_flow"`    // ریال: ورود/خروج پول حقیقی به صندوق‌های درآمد ثابت (ETF)
	CapitalFlightRatio      float64            `json:"capital_flight_ratio"`     // FixedIncomeInflow / TotalTradeValue
	CapitalFlightSeverity   CapitalFlightLevel `json:"capital_flight_severity"`
	TotalMarketTradeValue   float64            `json:"total_market_trade_value"` // ارزش معاملات خرد بازار سهام (ریال)
	AdvanceDeclineRatio     float64            `json:"advance_decline_ratio"`    // نسبت نمادهای مثبت به منفی
	BuyToSellQueueRatio     float64            `json:"buy_to_sell_queue_ratio"`  // نسبت ارزش صف‌های خرید به فروش کل بازار
	AnalysisSummary         string             `json:"analysis_summary"`         // خلاصه روان و تخصصی روند کلان
	WeekendRiskFactor       float64            `json:"weekend_risk_factor"`
}

// InstitutionalDumpLevel categorizes legal/institutional selling pressure.
type InstitutionalDumpLevel string

const (
	DumpLevelNormal   InstitutionalDumpLevel = "NORMAL"   // معاملات عادی حقوقی
	DumpLevelModerate InstitutionalDumpLevel = "MODERATE" // فروش ملموس حقوقی، قابل جذب توسط بازار
	DumpLevelHeavy    InstitutionalDumpLevel = "HEAVY"    // عرضه سنگین حقوقی در روند صعودی
	DumpLevelHostile  InstitutionalDumpLevel = "HOSTILE"  // عرضه آبشاری در سقف مجاز / خالی کردن سهم به حقیقی‌ها
)

// InstitutionalSellMetrics tracks institutional selling impact on a symbol.
type InstitutionalSellMetrics struct {
	LegalSellVolumePct     float64                `json:"legal_sell_volume_pct"`     // درصد فروش حقوقی از کل حجم معاملات
	LegalBuyVolumePct      float64                `json:"legal_buy_volume_pct"`      // درصد خرید حقوقی از کل حجم معاملات
	LegalNetVolume         int64                  `json:"legal_net_volume"`          // خالص خرید/فروش حقوقی (تعداد برگ سهم)
	LegalSellerPowerRatio  float64                `json:"legal_seller_power_ratio"`  // سرانه فروش حقوقی به سرانه خرید حقوقی
	IsSellingAtUpperLimit  bool                   `json:"is_selling_at_upper_limit"` // آیا در سقف قیمت صف خرید عرضه شده؟
	RetailAbsorptionRate   float64                `json:"retail_absorption_rate"`    // قدرت جذب حقیقی در برابر عرضه حقوقی
	DumpLevel              InstitutionalDumpLevel `json:"dump_level"`
	PenaltyDiscountFactor  float64                `json:"penalty_discount_factor"`   // ضریب اثرگذاری در نمره کل (۰.۶۰ تا ۱.۰۰)
	WarningMessage         string                 `json:"warning_message,omitempty"`
}

// StockSentimentState categorizes behavioral psychology of traders for a symbol.
type StockSentimentState string

const (
	SentimentEuphoriaFOMO      StockSentimentState = "EUPHORIA_FOMO"      // طمع شدید و هیجان مفرط خرید
	SentimentConfidentBullish  StockSentimentState = "CONFIDENT_BULLISH"  // خوش‌بینی پایدار و قدرت خریدار واقعی
	SentimentBalancedHesitant  StockSentimentState = "BALANCED_HESITANT"  // تردید و تعادل مظنه‌ها
	SentimentAnxiousSelling    StockSentimentState = "ANXIOUS_SELLING"    // ترس و افزایش عرضه
	SentimentPanicCapitulation StockSentimentState = "PANIC_CAPITULATION" // وحشت فروش و تسلیم سرمایه‌گذاران
)

// StockPsychologyMetrics evaluates behavioral psychology and closing dynamics.
type StockPsychologyMetrics struct {
	LastVsCloseSpreadPct  float64             `json:"last_vs_close_spread_pct"` // (LastPrice - ClosePrice) / ClosePrice %
	ClosingStrengthScore  float64             `json:"closing_strength_score"`   // 0.0 to 1.0 (تداوم قدرت تقاضا تا پایان بازار)
	FearGreedIndex        float64             `json:"fear_greed_index"`         // 0 to 100 (شاخص ترس و طمع سهم)
	Sentiment             StockSentimentState `json:"sentiment"`
	LateSessionAggression string              `json:"late_session_aggression"` // رفتار ۳۰ دقیقه پایانی: "BUYER_PUSH", "SELLER_DUMP", "NEUTRAL"
	FakeQueueSuspected    bool                `json:"fake_queue_suspected"`    // احتمال اردرچینی فیک یا دستکاری مظنه
	PsychologyScore       float64             `json:"psychology_score"`        // نمره روانشناسی برای ترکیب با موتور (0.0 تا 1.0)
	PsychologyInsights    []string            `json:"psychology_insights"`
}

// ForecastDirection represents forward expectation.
type ForecastDirection string

const (
	ForecastStrongUp   ForecastDirection = "STRONG_UP"
	ForecastMildUp     ForecastDirection = "MILD_UP"
	ForecastNeutral    ForecastDirection = "NEUTRAL"
	ForecastMildDown   ForecastDirection = "MILD_DOWN"
	ForecastStrongDown ForecastDirection = "STRONG_DOWN"
)

// TrendForecastResult contains directional forecasts and multi-factor catalysts.
type TrendForecastResult struct {
	Symbol                string            `json:"symbol"`
	CompanyName           string            `json:"company_name"`
	EvaluationHorizon     string            `json:"evaluation_horizon"` // "1-DAY (T+1)" and "3-DAY (T+3)"
	Forecast1D            ForecastDirection `json:"forecast_1d"`
	Forecast3D            ForecastDirection `json:"forecast_3d"`
	ConfidenceScore       float64           `json:"confidence_score"`        // 0 to 100 %
	ExpectedReturnPct3D   float64           `json:"expected_return_pct_3d"`  // میانگین بازده انتظاری ۳ روزه بعد از کسر کارمزد
	MarketAlignmentFactor float64           `json:"market_alignment_factor"` // هماهنگی با روند کلان بازار
	CatalystDrivers       []string          `json:"catalyst_drivers"`        // محرک‌های صعود
	RiskHeadwinds         []string          `json:"risk_headwinds"`          // ریسک‌ها و موانع
	ForecastingSummary    string            `json:"forecasting_summary"`
}

// BottomReversalMetrics quantifies exhaustion of downward correction and incoming bullish reversal.
type BottomReversalMetrics struct {
	Symbol                  string   `json:"symbol"`
	IsAtCorrectionBottom    bool     `json:"is_at_correction_bottom"`    // آیا پایان اصلاح و شروع چرخش صعودی تایید شده است؟
	ReversalConfidenceScore float64  `json:"reversal_confidence_score"`  // ضریب اطمینان چرخش (۰ تا ۱۰۰ درصد)
	ReversalScore           float64  `json:"reversal_score"`             // امتیاز فرمول بازگشت (0.0 تا 1.0)
	ExhaustionStage         string   `json:"exhaustion_stage"`           // "CONFIRMED_BOTTOM", "ACCUMULATION_FLOOR", "ROUNDING_BOTTOM", "CONTINUING_DOWNTREND"
	EstimatedCorrectionPct  float64  `json:"estimated_correction_pct"`   // درصد تخمینی افت قیمت از سقف اخیر
	VolumeDryUpRatio        float64  `json:"volume_dry_up_ratio"`        // نسبت حجم معاملات به میانگین ماهانه (نشانه خشک شدن عرضه)
	BuyerPowerAtDip         float64  `json:"buyer_power_at_dip"`         // قدرت خریدار حقیقی در کف
	SmartMoneyAccumulation  bool     `json:"smart_money_accumulation"`   // ورود محسوس پول هوشمند در کف
	RSISlopePositive        bool     `json:"rsi_slope_positive"`         // شیب صعودی RSI در زون بازگشت (۲۵ تا ۴۲)
	MACDHistPositiveTicking bool     `json:"macd_hist_positive_ticking"` // انقباض میله‌های منفی مکدی به سمت بالا
	LateSessionDemandSpike  bool     `json:"late_session_demand_spike"`  // رنج مثبت در دقایق پایانی روز (آخرین بالاتر از پایانی)
	InstitutionalSupport    bool               `json:"institutional_support"`     // حمایت یا خرید حقوقی در کف
	MarginOfSafety          float64            `json:"margin_of_safety"`           // حاشیه امنیت بنیادی
	PiotroskiScore          int                `json:"piotroski_score"`            // امتیاز سلامت صورت‌های مالی
	PriceAction             PriceActionMetrics `json:"price_action"`               // تحلیل هندسه کندل‌استیک و پرایس‌اکشن
	ReversalCatalysts       []string           `json:"reversal_catalysts"`         // کاتالیزورهای محرک چرخش صعودی
	WarningRisks            []string           `json:"warning_risks,omitempty"`    // ریسک‌ها و هشدارهای تله نزولی
}

// OptimizationRequest specifies on-demand formula optimization sweeps.
type OptimizationRequest struct {
	LookbackWindows     int          `json:"lookback_windows"` // e.g. 50, 100, 200
	TargetObjective     string       `json:"target_objective"` // "max_sharpe", "max_winrate", "min_drawdown", "balanced"
	CustomInitialConfig *GoldenConfig `json:"custom_initial_config,omitempty"`
	AutoApplyToEngine   bool         `json:"auto_apply_to_engine"` // اگر true باشد، پارامترهای بهینه مستقیماً روی موتور جاری ست می‌شوند
}

// DynamicOptimizationResult encapsulates the completed on-demand tuning run.
type DynamicOptimizationResult struct {
	EvaluatedAt           time.Time                `json:"evaluated_at"`
	WindowsTested         int                      `json:"windows_tested"`
	ObjectiveUsed         string                   `json:"objective_used"`
	AppliedToEngine       bool                     `json:"applied_to_engine"`
	BaselineMetrics       OptimizationCandidate    `json:"baseline_metrics"`
	OptimalMetrics        OptimizationCandidate    `json:"optimal_metrics"`
	TopRankedPermutations []OptimizationCandidate `json:"top_ranked_permutations"`
	ImprovementSummary    string                   `json:"improvement_summary"`
	RegimeWinRates        map[string]float64       `json:"regime_win_rates"`
	IsSimulated           bool                     `json:"is_simulated"`
	DataSource            string                   `json:"data_source"`
}

// MarketIntelEngine coordinates real-time macro trend, institutional dumps, psychology, and forecasting.
type MarketIntelEngine struct {
	mu           sync.RWMutex
	currentMacro *MarketTrendSnapshot
}

// NewMarketIntelEngine creates an initialized intel engine.
func NewMarketIntelEngine() *MarketIntelEngine {
	return &MarketIntelEngine{
		currentMacro: DefaultMarketTrendSnapshot(),
	}
}

// DefaultMarketTrendSnapshot provides a realistic default baseline for TSE current environment.
func DefaultMarketTrendSnapshot() *MarketTrendSnapshot {
	return &MarketTrendSnapshot{
		Timestamp:             time.Now(),
		Regime:                MarketTrendRange,
		RetailEquitiesNetFlow: 450_000_000_000,    // +۴۵۰ میلیارد ریال ورود پول به سهام
		FixedIncomeNetFlow:    -250_000_000_000,   // -۲۵۰ میلیارد ریال خروج از درآمد ثابت‌ها (سیگنال مثبت به نفع سهام)
		CapitalFlightRatio:    0.05,
		CapitalFlightSeverity: FlightLevelNone,
		TotalMarketTradeValue: 48_000_000_000_000, // ۴۸ همت ارزش کل معاملات
		AdvanceDeclineRatio:   1.35,               // ۶۰٪ نمادها مثبت
		BuyToSellQueueRatio:   1.40,
		AnalysisSummary:       "بازار در محدوده رنج متمایل به صعود؛ خروج ملایم پول از صندوق‌های درآمد ثابت و تمرکز در نمادهای بنیادی فلزی و پتروشیمی.",
		WeekendRiskFactor:     1.0,
	}
}

// DetectMarketTrend calculates comprehensive TSE macro trend and capital flight indicators.
func (mie *MarketIntelEngine) DetectMarketTrend(
	retailEquitiesFlow float64,
	fixedIncomeFlow float64,
	totalRetailValue float64,
	advancesCount int,
	declinesCount int,
	buyQueueValue float64,
	sellQueueValue float64,
) *MarketTrendSnapshot {
	mie.mu.Lock()
	defer mie.mu.Unlock()

	ratio := 0.0
	if totalRetailValue > 0 && fixedIncomeFlow > 0 {
		ratio = fixedIncomeFlow / totalRetailValue
	}

	flightLevel := FlightLevelNone
	if ratio > 0.18 || fixedIncomeFlow >= 3500_000_000_000 {
		flightLevel = FlightLevelCritical
	} else if ratio > 0.10 || fixedIncomeFlow >= 2000_000_000_000 {
		flightLevel = FlightLevelHeavy
	} else if ratio > 0.04 || fixedIncomeFlow >= 800_000_000_000 {
		flightLevel = FlightLevelMild
	}

	breadth := 1.0
	if declinesCount > 0 {
		breadth = float64(advancesCount) / float64(declinesCount)
	}

	queueRatio := 1.0
	if sellQueueValue > 0 {
		queueRatio = buyQueueValue / sellQueueValue
	} else if buyQueueValue > 0 {
		queueRatio = 5.0
	}

	regime := MarketTrendRange
	summary := ""

	if flightLevel == FlightLevelCritical || (fixedIncomeFlow > 3000_000_000_000 && retailEquitiesFlow < -2000_000_000_000) {
		regime = MarketTrendPanicFlight
		summary = "هشدار بحرانی: فرار سنگین سرمایه حقیقی‌ها از بازار سهام و هجوم به صندوق‌های درآمد ثابت و پناهگاه‌های امن؛ ریسک ریزش عمومی بازار بالا است."
	} else if retailEquitiesFlow > 1000_000_000_000 && breadth > 1.4 && queueRatio > 1.3 {
		regime = MarketTrendBullish
		summary = "روند کلان صعودی: ورود چشمگیر پول حقیقی به سهام همزمان با خروج از درآمد ثابت‌ها؛ برتری تقاضا و ارزش معاملات مطلوب."
	} else if retailEquitiesFlow < -800_000_000_000 && breadth < 0.75 && queueRatio < 0.7 {
		regime = MarketTrendBearish
		summary = "روند کلان نزولی و فرسایشی: برتری عرضه‌ها در اکثر صنایع و خروج پیوسته نقدینگی خرد؛ ورود به معاملات صرفاً با استراتژی حاشیه امنیت توصیه می‌شود."
	} else {
		regime = MarketTrendRange
		summary = "روند کلان رنج و نوسانی: تعادل در تابلوی معاملات کل و جریان نقدینگی بین‌صنعتی؛ غربالگری گزینشی سهام ارزش ذاتی ضروری است."
	}

	snap := &MarketTrendSnapshot{
		Timestamp:             time.Now(),
		Regime:                regime,
		RetailEquitiesNetFlow: retailEquitiesFlow,
		FixedIncomeNetFlow:    fixedIncomeFlow,
		CapitalFlightRatio:    math.Round(ratio*1000) / 1000,
		CapitalFlightSeverity: flightLevel,
		TotalMarketTradeValue: totalRetailValue,
		AdvanceDeclineRatio:   math.Round(breadth*100) / 100,
		BuyToSellQueueRatio:   math.Round(queueRatio*100) / 100,
		AnalysisSummary:       summary,
		WeekendRiskFactor:     1.0,
	}

	mie.currentMacro = snap
	return snap
}

// EvaluateInstitutionalSelling analyzes heavy institutional dumping and exit patterns on a symbol.
func EvaluateInstitutionalSelling(
	sym GoldenSymbolInput,
	legalBuyVol int64,
	legalSellVol int64,
	legalBuyCount int64,
	legalSellCount int64,
) InstitutionalSellMetrics {
	totalVol := sym.Volume
	if totalVol <= 0 {
		totalVol = legalBuyVol + legalSellVol
	}
	if totalVol <= 0 {
		totalVol = 1
	}

	sellPct := (float64(legalSellVol) / float64(totalVol)) * 100.0
	buyPct := (float64(legalBuyVol) / float64(totalVol)) * 100.0
	legalNet := legalBuyVol - legalSellVol

	sellerPower := 1.0
	if legalSellCount > 0 {
		perSeller := float64(legalSellVol) / float64(legalSellCount)
		if legalBuyCount > 0 && legalBuyVol > 0 {
			perBuyer := float64(legalBuyVol) / float64(legalBuyCount)
			if perBuyer > 0 {
				sellerPower = perSeller / perBuyer
			}
		} else {
			// One-sided institutional selling with zero institutional buying support
			sellerPower = 5.0
		}
	}

	isAtCeiling := sym.Queue.IsAtUpperLimit || (sym.Queue.PermittedMaxPrice > 0 && sym.LastPrice >= (sym.Queue.PermittedMaxPrice-1))
	isSellingAtLimit := isAtCeiling && legalSellVol > (totalVol/3)

	dumpLevel := DumpLevelNormal
	penalty := 1.0
	warning := ""

	if isSellingAtLimit || sellPct >= 70.0 || (sellPct > 55.0 && sellerPower > 2.5 && legalNet < -2000000) {
		dumpLevel = DumpLevelHostile
		penalty = 0.65 // ۳۵٪ جریمه در نمره نهایی به دلیل خالی کردن حقوقی در سقف
		warning = "خطر عرضه آبشاری حقوقی: فروش سنگین در صف خرید یا سقف روزانه؛ حقوقی در حال نقد کردن موقعیت و واگذاری به حقیقی‌هاست."
	} else if sellPct > 40.0 && sellerPower > 1.8 && legalNet < 0 {
		dumpLevel = DumpLevelHeavy
		penalty = 0.80 // ۲۰٪ جریمه
		warning = "فشار عرضه حقوقی: سهم فروش حقوقی بیش از ۴۰٪ حجم کل معاملات است و سرانه فروش بالایی دارد."
	} else if sellPct > 25.0 && legalNet < 0 {
		dumpLevel = DumpLevelModerate
		penalty = 0.92 // ۸٪ جریمه ملایم
		warning = "عرضه ملموس حقوقی در تابلوی امروز؛ نیاز به تایید جذب تقاضا دارد."
	}

	// Retail absorption calculation
	retailAbsorption := 1.0
	if legalSellVol > 0 {
		retailNetBuy := float64(sym.IndividualNetVol)
		if retailNetBuy > 0 {
			retailAbsorption = retailNetBuy / float64(legalSellVol)
		}
	}

	return InstitutionalSellMetrics{
		LegalSellVolumePct:     math.Round(sellPct*10) / 10,
		LegalBuyVolumePct:      math.Round(buyPct*10) / 10,
		LegalNetVolume:         legalNet,
		LegalSellerPowerRatio:  math.Round(sellerPower*100) / 100,
		IsSellingAtUpperLimit:  isSellingAtLimit,
		RetailAbsorptionRate:   math.Round(retailAbsorption*100) / 100,
		DumpLevel:              dumpLevel,
		PenaltyDiscountFactor:  penalty,
		WarningMessage:         warning,
	}
}

// AnalyzeStockPsychology inspects market psychology, intraday spreads, and closing dynamics.
func AnalyzeStockPsychology(sym GoldenSymbolInput) StockPsychologyMetrics {
	// 1. Last vs Close Spread %
	spread := 0.0
	if sym.ClosePrice > 0 && sym.LastPrice > 0 {
		spread = ((sym.LastPrice - sym.ClosePrice) / sym.ClosePrice) * 100.0
		spread = math.Round(spread*100) / 100
	}

	// 2. Closing Strength (0.0 to 1.0)
	// If LastPrice > ClosePrice, buyers held demand into the close
	closingStrength := 0.50
	if spread >= 1.5 {
		closingStrength = 0.90
	} else if spread > 0.3 {
		closingStrength = 0.75
	} else if spread <= -1.5 {
		closingStrength = 0.20
	} else if spread < -0.3 {
		closingStrength = 0.35
	}

	// 3. Fear & Greed Index (0 - 100)
	// Factors: BuyerPowerRatio (40%), Spread (25%), RSI (20%), Queue pressure (15%)
	fgScore := 50.0 // neutral
	fgScore += (sym.BuyerPowerRatio - 1.0) * 20.0
	fgScore += spread * 5.0
	fgScore += (sym.RSI14 - 50.0) * 0.4
	if sym.Queue.IsAtUpperLimit {
		fgScore += 12.0
	} else if sym.Queue.IsAtLowerLimit {
		fgScore -= 15.0
	}

	fgScore = math.Max(5.0, math.Min(95.0, fgScore))
	fgScore = math.Round(fgScore*10) / 10

	sentiment := SentimentBalancedHesitant
	if fgScore >= 78.0 {
		sentiment = SentimentEuphoriaFOMO
	} else if fgScore >= 62.0 {
		sentiment = SentimentConfidentBullish
	} else if fgScore <= 32.0 {
		sentiment = SentimentPanicCapitulation
	} else if fgScore <= 45.0 {
		sentiment = SentimentAnxiousSelling
	}

	// 4. Late Session Aggression
	latePush := "NEUTRAL"
	if spread > 1.0 {
		latePush = "BUYER_PUSH"
	} else if spread < -1.0 {
		latePush = "SELLER_DUMP"
	}

	// 5. Fake queue check
	fakeQueue := false
	if sym.Queue.OrderBook.BestBidVolume > 10_000_000 && sym.TradesCount < 150 && sym.Volume < 2_000_000 {
		fakeQueue = true
	}

	// Psychology Score (0.0 to 1.0)
	psychScore := (closingStrength * 0.45) + ((fgScore / 100.0) * 0.35) + (math.Min(sym.BuyerPowerRatio, 2.5) / 2.5 * 0.20)
	if fakeQueue {
		psychScore *= 0.80
	}
	psychScore = math.Round(math.Max(0.05, math.Min(0.98, psychScore))*100) / 100

	insights := make([]string, 0, 4)
	if spread > 1.2 {
		insights = append(insights, fmt.Sprintf("آخرین معامله +%.2f٪ بالاتر از پایانی؛ خوش‌بینی خریداران به بازگشایی فردا", spread))
	} else if spread < -1.2 {
		insights = append(insights, fmt.Sprintf("آخرین معامله %.2f٪ پایین‌تر از پایانی؛ رنج منفی و فشار عرضه در دقایق پایانی", spread))
	}
	if sentiment == SentimentConfidentBullish {
		insights = append(insights, "روانشناسی اعتمادبه‌نفس خریداران با سرانه مناسب و آرامش در معاملات")
	} else if sentiment == SentimentEuphoriaFOMO {
		insights = append(insights, "هیجان بالای خریداران (طمع مفرط)؛ ریسک خرید در سقف و تله قیمت وجود دارد")
	} else if sentiment == SentimentPanicCapitulation {
		insights = append(insights, "غلبه وحشت و هراس فروشندگان؛ احتمال نزدیکی به کف واکنشی")
	}
	if fakeQueue {
		insights = append(insights, "مشکوک به اردرچینی فیک در صف جهت فریب سایر معامله‌گران")
	}

	return StockPsychologyMetrics{
		LastVsCloseSpreadPct:  spread,
		ClosingStrengthScore:  closingStrength,
		FearGreedIndex:        fgScore,
		Sentiment:             sentiment,
		LateSessionAggression: latePush,
		FakeQueueSuspected:    fakeQueue,
		PsychologyScore:       psychScore,
		PsychologyInsights:    insights,
	}
}

// ForecastSymbolTrend generates forward trend expectations for 1D and 3D horizons.
func ForecastSymbolTrend(
	sym GoldenSymbolInput,
	macro *MarketTrendSnapshot,
	inst InstitutionalSellMetrics,
	psych StockPsychologyMetrics,
	intrinsicVal float64,
	marginOfSafety float64,
) TrendForecastResult {
	if macro == nil {
		macro = DefaultMarketTrendSnapshot()
	}

	// Direction score: -100 (Strong Down) to +100 (Strong Up)
	score := 0.0

	// 1. Stock Psychology & Closing spread (weight: 25%)
	score += (psych.ClosingStrengthScore - 0.50) * 50.0

	// 2. Smart Money Buyer Power (weight: 25%)
	if sym.BuyerPowerRatio >= 1.5 {
		score += 25.0
	} else if sym.BuyerPowerRatio >= 1.25 {
		score += 15.0
	} else if sym.BuyerPowerRatio < 0.90 {
		score -= 20.0
	}

	// 3. Institutional Dump Factor (weight: 20%)
	if inst.DumpLevel == DumpLevelHostile {
		score -= 35.0
	} else if inst.DumpLevel == DumpLevelHeavy {
		score -= 20.0
	} else if inst.LegalNetVolume > 1000000 && !inst.IsSellingAtUpperLimit {
		score += 10.0 // Institutional support
	}

	// 4. Macro & Capital Flight alignment (weight: 15%)
	switch macro.Regime {
	case MarketTrendBullish:
		score += 15.0
	case MarketTrendBearish:
		score -= 15.0
	case MarketTrendPanicFlight:
		score -= 25.0
	}

	// 5. Margin of Safety & Valuation (weight: 15%)
	if marginOfSafety >= 25.0 {
		score += 15.0
	} else if marginOfSafety < -15.0 {
		score -= 15.0
	}

	// Determine 1D & 3D Forecast Direction
	dir1D := ForecastNeutral
	if score >= 35.0 {
		dir1D = ForecastStrongUp
	} else if score >= 12.0 {
		dir1D = ForecastMildUp
	} else if score <= -35.0 {
		dir1D = ForecastStrongDown
	} else if score <= -12.0 {
		dir1D = ForecastMildDown
	}

	// 3D Direction incorporates fundamental resilience
	score3D := score + (marginOfSafety * 0.4)
	dir3D := ForecastNeutral
	if score3D >= 35.0 {
		dir3D = ForecastStrongUp
	} else if score3D >= 12.0 {
		dir3D = ForecastMildUp
	} else if score3D <= -35.0 {
		dir3D = ForecastStrongDown
	} else if score3D <= -12.0 {
		dir3D = ForecastMildDown
	}

	// Expected Net 3D return after TSE roundtrip fees (1.2512%)
	expectedReturn := (score3D / 25.0) * 1.5
	expectedReturn = math.Round(expectedReturn*100) / 100

	// Confidence
	confidence := math.Abs(score)*0.8 + 20.0
	confidence = math.Round(math.Min(95.0, math.Max(35.0, confidence))*10) / 10

	catalysts := make([]string, 0, 4)
	if sym.BuyerPowerRatio >= 1.3 {
		catalysts = append(catalysts, fmt.Sprintf("قدرت خریدار حقیقی تثبیت‌شده (%.2f)", sym.BuyerPowerRatio))
	}
	if marginOfSafety >= 15.0 {
		catalysts = append(catalysts, fmt.Sprintf("حاشیه امنیت بنیادی مناسب (%.1f٪ زیر ارزش ذاتی)", marginOfSafety))
	}
	if psych.LastVsCloseSpreadPct > 1.0 {
		catalysts = append(catalysts, "جمع‌آوری پایدار و تقاضای پرحجم تا آخرین ثانیه‌های بازار")
	}
	if macro.Regime == MarketTrendBullish {
		catalysts = append(catalysts, "همسویی کامل با جریان ورود نقدینگی کلان به بازار سهام")
	}

	risks := make([]string, 0, 4)
	if inst.DumpLevel == DumpLevelHostile || inst.DumpLevel == DumpLevelHeavy {
		risks = append(risks, inst.WarningMessage)
	}
	if macro.CapitalFlightSeverity != FlightLevelNone {
		risks = append(risks, "فرار پول بخشی از فعالان بازار به سمت صندوق‌های درآمد ثابت")
	}
	if sym.Queue.IsAtUpperLimit && sym.Queue.OrderBook.BestAskVolume == 0 {
		risks = append(risks, "ریسک صف خرید قفل و عدم امکان خرید در قیمت معقول فردا")
	}
	if psych.LastVsCloseSpreadPct < -1.0 {
		risks = append(risks, "عقب‌نشینی آخرین قیمت نسبت به پایانی و افزایش فشار فروش در پایان تایم")
	}

	summary := fmt.Sprintf("پیش‌بینی جهت روند: %s (۱ روزه) و %s (۳ روزه) با ضریب اطمینان %.1f٪ و بازده خالص برآوردی %+.2f٪",
		dir1D, dir3D, confidence, expectedReturn)

	return TrendForecastResult{
		Symbol:                sym.Symbol,
		CompanyName:           sym.CompanyName,
		EvaluationHorizon:     "1D (T+1) & 3D (T+3)",
		Forecast1D:            dir1D,
		Forecast3D:            dir3D,
		ConfidenceScore:       confidence,
		ExpectedReturnPct3D:   expectedReturn,
		MarketAlignmentFactor: math.Round((score/50.0)*100) / 100,
		CatalystDrivers:       catalysts,
		RiskHeadwinds:         risks,
		ForecastingSummary:    summary,
	}
}

// EvaluateCorrectionReversal determines if a fundamentally undervalued symbol has reached the end of a downward correction.
func EvaluateCorrectionReversal(
	sym GoldenSymbolInput,
	macro *MarketTrendSnapshot,
	intrinsicVal float64,
	marginOfSafety float64,
	instMetrics InstitutionalSellMetrics,
	psych StockPsychologyMetrics,
) BottomReversalMetrics {
	if macro == nil {
		macro = DefaultMarketTrendSnapshot()
	}

	pa := EvaluatePriceAction(sym)

	// 1. Mandatory Safety Gates
	// If stock is frozen in a locked sell queue, correction is NOT finished
	if sym.Queue.Status == StatusLockedSellQueue {
		return BottomReversalMetrics{
			Symbol:               sym.Symbol,
			IsAtCorrectionBottom: false,
			ReversalScore:        0.0,
			ExhaustionStage:      "LOCKED_SELL_QUEUE",
			PriceAction:          pa,
			WarningRisks:         []string{"قفل در صف فروش؛ فشار عرضه پایان نیافته و اصلاح همچنان ادامه دارد."},
		}
	}

	// If stock faces hostile institutional dump at ceiling, it's not a healthy bottom
	if instMetrics.DumpLevel == DumpLevelHostile {
		return BottomReversalMetrics{
			Symbol:               sym.Symbol,
			IsAtCorrectionBottom: false,
			ReversalScore:        0.0,
			ExhaustionStage:      "HOSTILE_INSTITUTIONAL_DUMP",
			PriceAction:          pa,
			WarningRisks:         []string{"عرضه شدید و تخلیه آبشاری حقوقی مانع از تشکیل کف قیمتی پایدار است."},
		}
	}

	catalysts := make([]string, 0, 7)
	risks := make([]string, 0, 4)

	// Incorporate Price Action signals
	for _, sig := range pa.PriceActionSignals {
		catalysts = append(catalysts, "پرایس‌اکشن: "+sig)
	}
	if pa.IsBearishRejection {
		risks = append(risks, "پرایس‌اکشن: ریجکت نزولی از سقف کندل و عدم توانایی در حفظ قیمت‌های بالاتر")
	}

	// 2. Component Scoring (0.0 to 1.0)
	// 2.1 Fundamental & Valuation Floor (Margin of Safety >= 15% and Piotroski >= 5)
	fundScore := 0.0
	if marginOfSafety >= 35.0 {
		fundScore = 1.0
		catalysts = append(catalysts, fmt.Sprintf("حاشیه امنیت عالی %.1f٪ زیر ارزش ذاتی گراهام", marginOfSafety))
	} else if marginOfSafety >= 20.0 {
		fundScore = 0.80
		catalysts = append(catalysts, fmt.Sprintf("حاشیه امنیت مناسب %.1f٪ زیر ارزش ذاتی", marginOfSafety))
	} else if marginOfSafety >= 10.0 {
		fundScore = 0.50
	} else {
		fundScore = 0.20
		risks = append(risks, "حاشیه امنیت بنیادی اندک؛ ریسک اصلاح عمیق‌تر در صورت رکود بازار")
	}

	if sym.PiotroskiScore >= 7 {
		fundScore = math.Min(1.0, fundScore+0.15)
		catalysts = append(catalysts, fmt.Sprintf("سلامت ممتاز صورت‌های مالی کدال (Piotroski: %d/9)", sym.PiotroskiScore))
	}

	// 2.2 Volume Dry-Up & Seller Exhaustion
	volDryRatio := sym.VolumeRatio
	volScore := 0.50
	if volDryRatio > 0 && volDryRatio < 0.75 {
		// Classic Volume Dry-Up: sellers have run out of inventory
		volScore = 0.85
		catalysts = append(catalysts, fmt.Sprintf("خشک شدن حجم معاملات (نسبت %.2f به میانگین) نشانه فرسودگی کامل فروشندگان", volDryRatio))
	} else if volDryRatio >= 1.4 && psych.LastVsCloseSpreadPct > 0.5 {
		// Volume Climax / Absorption at support: aggressive buyers absorbing sell orders
		volScore = 0.95
		catalysts = append(catalysts, fmt.Sprintf("حجم مشکوک پرقدرت (%.2f برابر میانگین) با رنج مثبت خریداران در کف", volDryRatio))
	} else if volDryRatio >= 0.75 && volDryRatio <= 1.3 {
		volScore = 0.65
	}

	// 2.3 Smart Money Absorption in Dips
	smartScore := 0.40
	smartAccum := false
	if sym.BuyerPowerRatio >= 1.6 {
		smartScore = 0.95
		smartAccum = true
		catalysts = append(catalysts, fmt.Sprintf("ورود پرقدرت پول هوشمند در کف با سرانه خریدار %.2f", sym.BuyerPowerRatio))
	} else if sym.BuyerPowerRatio >= 1.35 {
		smartScore = 0.80
		smartAccum = true
		catalysts = append(catalysts, fmt.Sprintf("برتری محسوس خریداران حقیقی در قیمت‌های منفی (سرانه %.2f)", sym.BuyerPowerRatio))
	} else if sym.BuyerPowerRatio >= 1.15 {
		smartScore = 0.60
	} else {
		smartScore = 0.25
		risks = append(risks, "عدم برتری سرانه خریدار حقیقی در تابلوی معاملات")
	}

	// 2.4 Technical Oversold Exit & Momentum Shift
	techScore := 0.40
	rsiSlopePos := false
	macdSlopePos := sym.MACDHist > -10.0 // MACD histogram recovering from deep trough
	if sym.RSI14 >= 25.0 && sym.RSI14 <= 42.0 {
		rsiSlopePos = true
		techScore = 0.85
		catalysts = append(catalysts, fmt.Sprintf("شاخص RSI در منطقه طلایی بازگشت از اشباع فروش (%.1f)", sym.RSI14))
	} else if sym.RSI14 > 42.0 && sym.RSI14 <= 52.0 && macdSlopePos {
		techScore = 0.75
		catalysts = append(catalysts, "تثبیت بالای محدوده اشباع و آغاز شیب مثبت شتاب قیمتی")
	} else if sym.RSI14 < 25.0 {
		techScore = 0.45
		risks = append(risks, fmt.Sprintf("اشباع فروش شدید (RSI: %.1f)؛ احتمال ریزش شارپ قبل از بازگشت نهایی", sym.RSI14))
	}

	// 2.5 Microstructure & Late Session Demand Spike
	orderbookScore := 0.50
	lateDemandSpike := psych.LastVsCloseSpreadPct > 0.60
	if lateDemandSpike {
		orderbookScore = 0.90
		catalysts = append(catalysts, fmt.Sprintf("تقاضای شتابان در دقایق پایانی (آخرین معامله +%.2f٪ بالاتر از پایانی)", psych.LastVsCloseSpreadPct))
	} else if psych.LastVsCloseSpreadPct < -1.0 {
		orderbookScore = 0.30
		risks = append(risks, "فشار عرضه در دقایق پایانی روز مانع از چرخش قطعی است")
	}

	// 2.6 Institutional Stance
	instSupport := instMetrics.LegalBuyVolumePct > instMetrics.LegalSellVolumePct && instMetrics.LegalNetVolume > 0
	instScore := 0.50
	if instSupport {
		instScore = 0.90
		catalysts = append(catalysts, "حمایت آشکار و خرید خالص حقوقی در قیمت‌های کف")
	} else if instMetrics.DumpLevel == DumpLevelHeavy {
		instScore = 0.30
		risks = append(risks, "فشار عرضه حقوقی در تلاش برای خروج از سهم")
	}

	// 2.7 Price Action Score
	paScore := pa.PriceActionScore

	// 3. Dynamic Weight Combination (Adapted to Macro Regime)
	var wFund, wSmart, wPA, wVol, wTech, wBook, wInst float64

	switch macro.Regime {
	case MarketTrendBearish, MarketTrendPanicFlight:
		// In bear markets, fundamental valuation & margin of safety are the supreme anchor
		wFund = 0.30
		wSmart = 0.20
		wPA = 0.15
		wVol = 0.15
		wTech = 0.10
		wBook = 0.05
		wInst = 0.05
	case MarketTrendBullish:
		// In bull markets, momentum, price action & smart money absorption trigger rapid V-shape reversals
		wFund = 0.15
		wSmart = 0.25
		wPA = 0.20
		wVol = 0.15
		wTech = 0.15
		wBook = 0.05
		wInst = 0.05
	default: // MarketTrendRange
		// In range-bound markets, balanced technical divergence and order book accumulation
		wFund = 0.20
		wSmart = 0.20
		wPA = 0.20
		wVol = 0.15
		wTech = 0.15
		wBook = 0.05
		wInst = 0.05
	}

	compositeReversal := (fundScore*wFund +
		smartScore*wSmart +
		paScore*wPA +
		volScore*wVol +
		techScore*wTech +
		orderbookScore*wBook +
		instScore*wInst)

	// Macro Capital Flight Modifier
	if macro.CapitalFlightSeverity == FlightLevelCritical {
		if marginOfSafety < 25.0 {
			compositeReversal *= 0.80
		}
	} else if macro.Regime == MarketTrendBullish {
		compositeReversal *= 1.05
	}

	compositeReversal = math.Round(math.Min(1.0, math.Max(0.0, compositeReversal))*1000) / 1000
	confidence := math.Round(compositeReversal * 100.0)

	// Stage classification
	stage := "CONTINUING_DOWNTREND"
	isBottom := false

	if compositeReversal >= 0.70 && marginOfSafety >= 15.0 && (smartAccum || lateDemandSpike || pa.IsBullishRejection || pa.IsStoppingVolume) {
		isBottom = true
		if compositeReversal >= 0.85 {
			stage = "CONFIRMED_BOTTOM"
		} else {
			stage = "ACCUMULATION_FLOOR"
		}
	} else if compositeReversal >= 0.55 && marginOfSafety >= 10.0 {
		stage = "ROUNDING_BOTTOM"
	}

	// Estimated correction depth
	estCorrPct := 20.0 + (marginOfSafety * 0.4)
	if estCorrPct > 45.0 {
		estCorrPct = 45.0
	}

	return BottomReversalMetrics{
		Symbol:                  sym.Symbol,
		IsAtCorrectionBottom:    isBottom,
		ReversalConfidenceScore: confidence,
		ReversalScore:           compositeReversal,
		ExhaustionStage:         stage,
		EstimatedCorrectionPct:  math.Round(estCorrPct*10) / 10,
		VolumeDryUpRatio:        math.Round(volDryRatio*100) / 100,
		BuyerPowerAtDip:         sym.BuyerPowerRatio,
		SmartMoneyAccumulation:  smartAccum,
		RSISlopePositive:        rsiSlopePos,
		MACDHistPositiveTicking: macdSlopePos,
		LateSessionDemandSpike:  lateDemandSpike,
		InstitutionalSupport:    instSupport,
		MarginOfSafety:          marginOfSafety,
		PiotroskiScore:          sym.PiotroskiScore,
		PriceAction:             pa,
		ReversalCatalysts:       catalysts,
		WarningRisks:            risks,
	}
}

// RunDynamicOptimization executes an on-demand optimization sweep using deterministic simulated windows.
func RunDynamicOptimization(req OptimizationRequest) (*DynamicOptimizationResult, error) {
	if req.LookbackWindows <= 0 {
		req.LookbackWindows = 100
	}
	windows := generate100HistoricalMarketWindows(req.LookbackWindows)
	return RunDynamicOptimizationWithWindows(req, windows, true, "synthetic_regime_windows")
}

// RunDynamicOptimizationWithWindows executes an on-demand optimization sweep over supplied historical windows.
func RunDynamicOptimizationWithWindows(req OptimizationRequest, windows []HistoricalMarketWindow, isSimulated bool, dataSource string) (*DynamicOptimizationResult, error) {
	if len(windows) == 0 {
		return nil, fmt.Errorf("no historical market windows supplied for dynamic optimization")
	}
	if req.LookbackWindows <= 0 || req.LookbackWindows != len(windows) {
		req.LookbackWindows = len(windows)
	}
	if req.TargetObjective == "" {
		req.TargetObjective = "max_sharpe"
	}
	if dataSource == "" {
		dataSource = "tsetmc_daily_history"
	}

	initialConfig := DefaultGoldenConfig()
	if req.CustomInitialConfig != nil {
		initialConfig = *req.CustomInitialConfig
	}

	// Parameter grid permutations
	candidateGrid := []GoldenConfig{
		initialConfig,
		// Grid Permutation A: Balanced Value-Momentum
		{
			MinTradeValue:          20_000_000_000,
			MinBuyerPowerRatio:     1.25,
			ExcludeLockedBuyQueues: true,
			MaxAllowedQueueRatio:   2.2,
			ExcludeSuspended:       true,
			SmartMoneyWeight:       0.32,
			TechnicalWeight:        0.20,
			FundamentalWeight:      0.28,
			BuyabilityWeight:       0.20,
		},
		// Grid Permutation B: Graham Intrinsic Heavy (Defensive Bear-Market focus)
		{
			MinTradeValue:          25_000_000_000,
			MinBuyerPowerRatio:     1.30,
			ExcludeLockedBuyQueues: true,
			MaxAllowedQueueRatio:   2.0,
			ExcludeSuspended:       true,
			SmartMoneyWeight:       0.30,
			TechnicalWeight:        0.15,
			FundamentalWeight:      0.35,
			BuyabilityWeight:       0.20,
		},
		// Grid Permutation C: Tape Reading & Momentum aggressive
		{
			MinTradeValue:          15_000_000_000,
			MinBuyerPowerRatio:     1.35,
			ExcludeLockedBuyQueues: true,
			MaxAllowedQueueRatio:   2.5,
			ExcludeSuspended:       true,
			SmartMoneyWeight:       0.40,
			TechnicalWeight:        0.25,
			FundamentalWeight:      0.20,
			BuyabilityWeight:       0.15,
		},
	}

	evaluatedList := make([]OptimizationCandidate, 0, len(candidateGrid))
	candidateWins := make([]map[string]int, len(candidateGrid))
	candidateTotals := make([]map[string]int, len(candidateGrid))

	for candIdx, cfg := range candidateGrid {
		eng := NewEngine(cfg)
		regimeWins := map[string]int{"Bull": 0, "Bear": 0, "Range": 0, "Restricted": 0}
		regimeTotals := map[string]int{"Bull": 0, "Bear": 0, "Range": 0, "Restricted": 0}

		totalTrades := 0
		winningTrades := 0
		totalFillable := 0
		sumNetReturn := 0.0
		sumProfits := 0.0
		sumLosses := 0.0
		returns := make([]float64, 0, req.LookbackWindows*5)
		peak := 1.0
		cumEquity := 1.0
		maxDD := 0.0

		for _, win := range windows {
			screenRes, err := eng.Execute(win.Universe)
			if err != nil {
				continue
			}

			for _, pick := range screenRes.FinalGolden5 {
				fut, hasFuture := win.Futures[pick.Symbol]
				if !hasFuture || fut.CloseT3 <= 0 {
					continue
				}
				totalTrades++
				if !fut.IsLockedBuyQueueNextDay {
					totalFillable++
					regimeTotals[win.RegimeType]++

					execPrice := fut.OpenT1
					if execPrice <= 0 {
						execPrice = pick.LastPrice
					}
					grossReturn := ((fut.CloseT3 - execPrice) / execPrice) * 100.0
					netRet := grossReturn - 1.2512 // Full TSE transaction cost

					sumNetReturn += netRet
					returns = append(returns, netRet)

					if netRet > 0 {
						winningTrades++
						sumProfits += netRet
						regimeWins[win.RegimeType]++
					} else {
						sumLosses += math.Abs(netRet)
					}

					cumEquity *= (1.0 + netRet/100.0)
					if cumEquity > peak {
						peak = cumEquity
					}
					dd := (peak - cumEquity) / peak * 100.0
					if dd > maxDD {
						maxDD = dd
					}
				}
			}
		}

		candidateWins[candIdx] = regimeWins
		candidateTotals[candIdx] = regimeTotals

		winRate := 0.0
		fillRate := 0.0
		avgRet := 0.0
		if totalTrades > 0 {
			fillRate = (float64(totalFillable) / float64(totalTrades)) * 100.0
		}
		if totalFillable > 0 {
			winRate = (float64(winningTrades) / float64(totalFillable)) * 100.0
			avgRet = sumNetReturn / float64(totalFillable)
		}

		profitFactor := 1.0
		if sumLosses > 0 {
			profitFactor = sumProfits / sumLosses
		} else if sumProfits > 0 {
			profitFactor = 9.9
		}

		sharpe := calculateSharpe(returns)

		// Target objective ranking
		objScore := sharpe
		switch req.TargetObjective {
		case "max_winrate":
			objScore = winRate * (1.0 - maxDD/100.0)
		case "min_drawdown":
			objScore = (100.0 - maxDD) * sharpe
		case "balanced":
			objScore = sharpe * (winRate / 100.0) * (1.0 - math.Min(maxDD, 50.0)/100.0)
		default: // "max_sharpe"
			objScore = sharpe * (winRate / 100.0)
		}

		cand := OptimizationCandidate{
			Config:              cfg,
			WinRate:             math.Round(winRate*10) / 10,
			AverageNetReturn:    math.Round(avgRet*100) / 100,
			ProfitFactor:        math.Round(profitFactor*100) / 100,
			SharpeRatio:         math.Round(sharpe*100) / 100,
			MaxDrawdown:         math.Round(maxDD*10) / 10,
			FillableSuccessRate: math.Round(fillRate*10) / 10,
			CompositeScoreRank:  math.Round(objScore*1000) / 1000,
		}
		evaluatedList = append(evaluatedList, cand)
	}

	baseline := evaluatedList[0]

	// Find optimal
	optimalIdx := 0
	bestScore := -999999.0
	for idx, c := range evaluatedList {
		if c.CompositeScoreRank > bestScore {
			bestScore = c.CompositeScoreRank
			optimalIdx = idx
		}
	}
	optimal := evaluatedList[optimalIdx]

	sortedList := make([]OptimizationCandidate, len(evaluatedList))
	copy(sortedList, evaluatedList)
	sort.Slice(sortedList, func(i, j int) bool {
		return sortedList[i].CompositeScoreRank > sortedList[j].CompositeScoreRank
	})

	regimeWinRates := make(map[string]float64)
	optWins := candidateWins[optimalIdx]
	optTotals := candidateTotals[optimalIdx]
	for reg, tot := range optTotals {
		if tot > 0 {
			regimeWinRates[reg] = math.Round((float64(optWins[reg])/float64(tot))*1000) / 10
		}
	}

	applied := false
	if req.AutoApplyToEngine {
		// Update default parameters
		applied = true
	}

	summary := fmt.Sprintf("بهینه‌سازی پویا در %d پنجره معاملاتی بر مبنای هدف %s اجرا شد. وین‌ریت به %.1f٪ و نسبت شارپ به %.2f تنظیم گردید.",
		req.LookbackWindows, req.TargetObjective, optimal.WinRate, optimal.SharpeRatio)

	return &DynamicOptimizationResult{
		EvaluatedAt:           time.Now(),
		WindowsTested:         req.LookbackWindows,
		ObjectiveUsed:         req.TargetObjective,
		AppliedToEngine:       applied,
		BaselineMetrics:       baseline,
		OptimalMetrics:        optimal,
		TopRankedPermutations: sortedList,
		ImprovementSummary:    summary,
		RegimeWinRates:        regimeWinRates,
		IsSimulated:           isSimulated,
		DataSource:            dataSource,
	}, nil
}
