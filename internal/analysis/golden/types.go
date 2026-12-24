package golden

import (
	"time"

	"mcp-market/internal/analysis/technical"
)

// MarketCategory defines primary market segment classification.
type MarketCategory string

const (
	MarketBourse     MarketCategory = "بورس"
	MarketFaraBourse MarketCategory = "فرابورس"
	MarketPaye       MarketCategory = "پایه"
	MarketOther      MarketCategory = "سایر"
)

// BuyabilityStatus classifies the execution feasibility of a symbol in the immediate trading days.
type BuyabilityStatus string

const (
	StatusBuyableReady       BuyabilityStatus = "READY_TO_BUY"       // Fluid order book, healthy liquidity, tradeable
	StatusBuyableModerate    BuyabilityStatus = "MODERATE_LIQUIDITY" // Tradable but lower volume or wider bid-ask spread
	StatusLockedBuyQueue     BuyabilityStatus = "LOCKED_BUY_QUEUE"   // Frozen at upper limit with heavy unfulfilled buy queue
	StatusLockedSellQueue    BuyabilityStatus = "LOCKED_SELL_QUEUE"  // Frozen at lower limit with heavy sell pressure
	StatusSuspendedOrHalted  BuyabilityStatus = "SUSPENDED_HALTED"   // Symbol is suspended or trading is halted
)

// OrderBookSummary captures critical depth metrics for queue analysis.
type OrderBookSummary struct {
	BestBidPrice      float64 `json:"best_bid_price"`
	BestBidVolume     int64   `json:"best_bid_volume"`
	BestBidOrderCount int64   `json:"best_bid_order_count"`
	BestAskPrice      float64 `json:"best_ask_price"`
	BestAskVolume     int64   `json:"best_ask_volume"`
	BestAskOrderCount int64   `json:"best_ask_order_count"`
	TotalBidVolume    int64   `json:"total_bid_volume"`
	TotalAskVolume    int64   `json:"total_ask_volume"`
}

// QueueMetrics holds execution parameters for buyability evaluation.
type QueueMetrics struct {
	IsAtUpperLimit       bool             `json:"is_at_upper_limit"`
	IsAtLowerLimit       bool             `json:"is_at_lower_limit"`
	PermittedMinPrice    float64          `json:"permitted_min_price"`
	PermittedMaxPrice    float64          `json:"permitted_max_price"`
	BaseVolume           int64            `json:"base_volume"`
	OrderBook            OrderBookSummary `json:"order_book"`
	QueueImbalanceRatio  float64          `json:"queue_imbalance_ratio"`   // BidVol / AskVol or BidVol / BaseVol
	ExecutionProbability float64          `json:"execution_probability"`   // 0.0 to 1.0 (likelihood of order fill next session)
	Status               BuyabilityStatus `json:"status"`
	RejectionReason      string           `json:"rejection_reason,omitempty"`
}

// GoldenSymbolInput represents enriched normalized point-in-time metrics for screening.
type GoldenSymbolInput struct {
	Symbol            string         `json:"symbol"`
	InsCode           string         `json:"ins_code"`
	CompanyName       string         `json:"company_name"`
	Market            MarketCategory `json:"market"`
	MarketBoard       string         `json:"market_board"`
	SectorName        string         `json:"sector_name"`
	Status            string         `json:"status"` // "A", "I", "مجاز", etc.
	IsSuspended       bool           `json:"is_suspended"`
	LastPrice         float64        `json:"last_price"`
	ClosePrice        float64        `json:"close_price"`
	YesterdayPrice    float64        `json:"yesterday_price"`
	PriceChangePct    float64        `json:"price_change_pct"`
	CloseChangePct    float64        `json:"close_change_pct"`
	Volume            int64          `json:"volume"`
	Value             float64        `json:"value"` // Rials
	TradesCount       int64          `json:"trades_count"`
	Queue             QueueMetrics   `json:"queue"`

	// Price Action & Candlestick Anatomy
	OpenPrice         float64            `json:"open_price"`
	HighPrice         float64            `json:"high_price"`
	LowPrice          float64            `json:"low_price"`
	RecentCandles     []technical.Candle `json:"recent_candles,omitempty"`

	// Algorithmic Indicators
	BuyerPowerRatio   float64 `json:"buyer_power_ratio"`   // سرانه خرید حقیقی / سرانه فروش حقیقی
	IndividualNetVol  int64   `json:"individual_net_vol"`  // ورود پول حقیقی
	VolumeRatio       float64 `json:"volume_ratio"`        // نسبت حجم معاملات به میانگین ماهانه
	RSI14             float64 `json:"rsi_14"`
	MACDHist          float64 `json:"macd_hist"`
	SMA20             float64 `json:"sma_20,omitempty"`
	SMA50             float64 `json:"sma_50,omitempty"`
	MACross20_50      float64 `json:"ma_cross_20_50,omitempty"` // (SMA20 - SMA50) / SMA50 * 100
	MFI14             float64 `json:"mfi_14,omitempty"`
	RollingVWAP20     float64 `json:"rolling_vwap_20,omitempty"`
	PERatio           float64 `json:"pe_ratio"`
	ROEPct            float64 `json:"roe_pct"`

	// Codal Financial Statements & Intrinsic Valuation Indicators
	EPS               float64 `json:"eps"`                  // سود هر سهم TTM (ریال)
	BookValuePerShare float64 `json:"book_value_per_share"` // ارزش دفتری هر سهم BVPS (ریال)
	PiotroskiScore    int     `json:"piotroski_score"`      // امتیاز سلامت مالی پیوتروسکی (۰ تا ۹)
	OperatingCashFlow float64 `json:"operating_cash_flow"`  // جریان نقد عملیاتی دوره (ریال)
	NetIncome         float64 `json:"net_income"`           // سود خالص دوره (ریال)
	PNavRatio         float64 `json:"p_nav_ratio"`          // نسبت P/NAV برای شرکتهای سرمایه‌گذاری

	// Institutional (Legal) Trading Microstructure
	LegalBuyVolume  int64 `json:"legal_buy_volume"`
	LegalSellVolume int64 `json:"legal_sell_volume"`
	LegalBuyCount   int64 `json:"legal_buy_count"`
	LegalSellCount  int64 `json:"legal_sell_count"`
}

// FactorBreakdown details scores per strategy dimension.
type FactorBreakdown struct {
	SmartMoneyScore          float64 `json:"smart_money_score"`          // 0.0 - 1.0 (Buyer power, net volume)
	TechnicalScore           float64 `json:"technical_score"`            // 0.0 - 1.0 (RSI sweet-spot, MACD positive momentum)
	FundamentalScore         float64 `json:"fundamental_score"`          // 0.0 - 1.0 (Intrinsic value, PE, ROE, Piotroski, Cash Flow)
	BuyabilityScore          float64 `json:"buyability_score"`           // 0.0 - 1.0 (Execution liquidity & queue clearance)
	PsychologyScore          float64 `json:"psychology_score"`           // 0.0 - 1.0 (Closing spread, fear/greed, 30m aggression)
	ForecastScore            float64 `json:"forecast_score"`             // 0.0 - 1.0 (1D/3D forward expectation & confidence)
	InstitutionalSafetyScore float64 `json:"institutional_safety_score"` // 0.0 - 1.0 (Immunity against institutional dumps)
	PriceActionScore         float64 `json:"price_action_score"`         // 0.0 - 1.0 (Candlestick anatomy, VSA stopping volume, SMC CHoCH/BOS)
}

// ScoredGoldenSymbol represents an instrument ranked by the Golden Engine.
type ScoredGoldenSymbol struct {
	Rank             int                 `json:"rank"`
	Symbol           string              `json:"symbol"`
	InsCode          string              `json:"ins_code"`
	CompanyName      string              `json:"company_name"`
	Market           MarketCategory      `json:"market"`
	MarketBoard      string              `json:"market_board"`
	SectorName       string              `json:"sector_name"`
	LastPrice        float64             `json:"last_price"`
	PriceChangePct   float64             `json:"price_change_pct"`
	Value            float64             `json:"value"`
	BuyerPowerRatio  float64             `json:"buyer_power_ratio"`
	CompositeScore   float64             `json:"composite_score"`
	Factors          FactorBreakdown     `json:"factors"`
	BuyabilityStatus BuyabilityStatus    `json:"buyability_status"`
	ExecutionProb    float64             `json:"execution_prob"`
	Regime           DynamicMarketRegime `json:"regime"`

	// Codal & Intrinsic Value Insights
	IntrinsicValue float64  `json:"intrinsic_value"`  // ارزش ذاتی محاسبه‌شده (گراهام / NAV / DDM)
	MarginOfSafety float64  `json:"margin_of_safety"` // درصد حاشیه امنیت نسبت به قیمت جاری
	PiotroskiScore int      `json:"piotroski_score"`  // امتیاز سلامت بنیادی کدال
	WhySelected    []string `json:"why_selected"`
	RiskNotes      []string `json:"risk_notes,omitempty"`

	// Market Intelligence, Institutional Dumping, Psychology & Trend Forecast
	Institutional  InstitutionalSellMetrics `json:"institutional"`
	Psychology     StockPsychologyMetrics   `json:"psychology"`
	Forecast       TrendForecastResult      `json:"forecast"`
	BottomReversal BottomReversalMetrics    `json:"bottom_reversal"`
	PriceAction    PriceActionMetrics       `json:"price_action"`
}

// MarketGroupPicks contains candidate selections for a specific market category.
type MarketGroupPicks struct {
	Market         MarketCategory       `json:"market"`
	TotalEvaluated int                  `json:"total_evaluated"`
	EligibleCount  int                  `json:"eligible_count"`
	Top5           []ScoredGoldenSymbol `json:"top_5"`
}

// SectorGroupPicks contains candidate selections for an industry/sector.
type SectorGroupPicks struct {
	Sector         string               `json:"sector"`
	TotalEvaluated int                  `json:"total_evaluated"`
	EligibleCount  int                  `json:"eligible_count"`
	Top5           []ScoredGoldenSymbol `json:"top_5"`
}

// GoldenConfig controls weights, thresholds, and execution filters.
type GoldenConfig struct {
	MinTradeValue                    float64 `json:"min_trade_value"`                      // Minimum daily trade value in Rials
	MinBuyerPowerRatio               float64 `json:"min_buyer_power_ratio"`                // Minimum buyer power threshold
	ExcludeLockedBuyQueues           bool    `json:"exclude_locked_buy_queues"`            // Reject heavy upper-limit locked queues
	MaxAllowedQueueRatio             float64 `json:"max_allowed_queue_ratio"`              // Maximum allowed queue-to-trade/base ratio
	ExcludeSuspended                 bool    `json:"exclude_suspended"`
	ExcludeHostileInstitutionalDumps bool    `json:"exclude_hostile_institutional_dumps"`  // رد خودکار نمادهایی با عرضه آبشاری حقوقی در سقف

	// Strategy Component Weights (must sum up to 1.0 or normalized)
	SmartMoneyWeight  float64 `json:"smart_money_weight"`  // ورود پول هوشمند و سرانه حقیقی
	FundamentalWeight float64 `json:"fundamental_weight"` // ارزش ذاتی گراهام و سلامت کدال
	PsychologyWeight  float64 `json:"psychology_weight"`   // روانشناسی، اسپرد آخرین به پایانی و ترس/طمع
	ForecastWeight    float64 `json:"forecast_weight"`     // جهت انتظاری روند و ضریب اطمینان
	PriceActionWeight float64 `json:"price_action_weight"` // الگوهای کندلی، پرایس‌اکشن و ساختار بازار
	TechnicalWeight   float64 `json:"technical_weight"`    // منطقه بهینه نوسان‌گرها
	BuyabilityWeight  float64 `json:"buyability_weight"`   // نقدشوندگی و گارانتی اجرای اردر
}

// DefaultGoldenConfig returns standardized production parameters optimized over 100 historical walk-forward windows.
func DefaultGoldenConfig() GoldenConfig {
	return GoldenConfig{
		MinTradeValue:                    20000000000, // 20 Billion Rials (۲۰ میلیارد ریال)
		MinBuyerPowerRatio:               1.25,        // Optimized threshold for verified smart money concentration
		ExcludeLockedBuyQueues:           true,
		MaxAllowedQueueRatio:             2.2,         // Strict limit queue clearance (excludes locked unfillable queues)
		ExcludeSuspended:                 true,
		ExcludeHostileInstitutionalDumps: true,        // فیلتر محافظتی در برابر تله عرضه حقوقی
		SmartMoneyWeight:                 0.20,        // ۲۰٪ بعد پول هوشمند و تابلوی معاملات
		FundamentalWeight:                0.20,        // ۲۰٪ بعد فاندامنتال، ارزش ذاتی و سلامت کدال
		PsychologyWeight:                 0.15,        // ۱۵٪ بعد روانشناسی معامله‌گران و اسپرد پایانی
		ForecastWeight:                   0.15,        // ۱۵٪ بعد پیش‌بینی روند ۱ روزه و ۳ روزه
		PriceActionWeight:                0.10,        // ۱۰٪ بعد پرایس‌اکشن، ساختار بازار و الگوهای بازگشتی
		TechnicalWeight:                  0.10,        // ۱۰٪ بعد تکنیکال و اسیلاتورها
		BuyabilityWeight:                 0.10,        // ۱۰٪ بعد عمق نقدشوندگی و سهولت پر شدن اردر
	}
}

// GoldenScreenResult provides complete, auditable output for the two-stage golden selection.
type GoldenScreenResult struct {
	EvaluatedAt              time.Time                           `json:"evaluated_at"`
	TotalUniverseCount       int                                 `json:"total_universe_count"`
	ExcludedSuspended        int                                 `json:"excluded_suspended"`
	ExcludedLockedQueue      int                                 `json:"excluded_locked_queue"`
	ExcludedLowLiquidity     int                                 `json:"excluded_low_liquidity"`
	ExcludedInstitutionalDump int                                `json:"excluded_institutional_dump"`
	MarketCategories          map[MarketCategory]MarketGroupPicks `json:"market_categories"`
	SectorCategories          map[string]SectorGroupPicks         `json:"sector_categories"`
	FinalGolden5              []ScoredGoldenSymbol                `json:"final_golden_5"`
	BottomReversalPicks       []ScoredGoldenSymbol                `json:"bottom_reversal_picks"`
	MarketTrend               MarketTrendSnapshot                 `json:"market_trend"`
	StatutoryDisclaimer       string                              `json:"statutory_disclaimer"`
}
