package tsetmc

// MetaInfo contains metadata regarding data freshness, timestamps, and units.
type MetaInfo struct {
	Source      string  `json:"source"`                 // e.g. "cdn.tsetmc.com"
	FetchedAt   string  `json:"fetched_at"`             // ISO-8601 UTC timestamp of retrieval
	MarketDate  *string `json:"market_date"`            // Source date (YYYY-MM-DD), null if unknown
	MarketTime  *string `json:"market_time"`            // Source time (HH:MM:SS), null if unknown
	IsCached    bool    `json:"is_cached"`              // Whether data was served from cache
	CacheAgeSec float64 `json:"cache_age_seconds"`      // Age of cached data in seconds (0 if fresh)
	PriceUnit   string  `json:"price_unit"`             // "IRR" (Rials)
	VolumeUnit  string  `json:"volume_unit"`            // "SHARES" (برگ سهم)
	ValueUnit   string  `json:"value_unit"`             // "IRR" (Rials)
	DataWarning *string `json:"data_warning,omitempty"` // Warning if market was halted, incomplete, etc.
}

// SymbolSearchResult represents a matched instrument from symbol search.
type SymbolSearchResult struct {
	InsCode        string  `json:"ins_code"`        // 17-digit stable technical identifier
	Symbol         string  `json:"symbol"`          // Normalized ticker symbol (e.g. "فولاد")
	SymbolOriginal string  `json:"symbol_original"` // Upstream stored ticker (e.g. "فولاد" or "كگل")
	CompanyName    string  `json:"company_name"`    // Full company legal name
	MarketFlow     string  `json:"market_flow"`     // Market segment (e.g. "بورس", "فرابورس", "پایه")
	MarketBoard    string  `json:"market_board"`    // Board (e.g. "تابلوی اصلی", "تابلوی فرعی")
	ISIN           *string `json:"isin"`            // 12-char ISIN code, null if unavailable
	IsActive       bool    `json:"is_active"`       // true if instrument is tradable
}

// SearchSymbolsOutput is the container returned for symbol searches.
type SearchSymbolsOutput struct {
	Query      string               `json:"query"`
	TotalFound int                  `json:"total_found"`
	Results    []SymbolSearchResult `json:"results"` // always [] if empty, never null
	Meta       MetaInfo             `json:"meta"`
}

// Well-known TSETMC benchmark index InsCodes.
const (
	IndexInsCodeOverall       = "32097828799138957" // شاخص کل (TEDPIX)
	IndexInsCodeEqualWeighted = "67130298613737946" // شاخص کل (هم‌وزن)
)

// IndexHistoryRecord represents one daily historical bar of a market index.
type IndexHistoryRecord struct {
	DateShamsi    string  `json:"date_shamsi"`    // YYYY/MM/DD
	DateGregorian string  `json:"date_gregorian"` // YYYY-MM-DD
	DateRaw       int     `json:"date_raw"`       // YYYYMMDD
	Close         float64 `json:"close"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
}

// IndexHistoryOutput represents historical daily levels for a TSETMC index.
type IndexHistoryOutput struct {
	InsCode         string               `json:"ins_code"`
	RequestedLimit  int                  `json:"requested_limit"`
	ReturnedRecords int                  `json:"returned_records"`
	SortOrder       string               `json:"sort_order"` // "ascending_by_date"
	Records         []IndexHistoryRecord `json:"records"`    // always [] if empty
	Meta            MetaInfo             `json:"meta"`
}

// IndexItem represents an individual market index (e.g. Overall Index, Equal-Weighted).
type IndexItem struct {
	InsCode       string  `json:"ins_code"`
	Name          string  `json:"name"`
	Value         float64 `json:"value"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"change_percent"`
	AsOf          *string `json:"as_of"`
}

// MarketOverviewOutput represents the macro market indices and trade metrics.
type MarketOverviewOutput struct {
	MarketID                        int         `json:"market_id"`            // 1: Bourse, 2: FaraBourse
	MarketName                      string      `json:"market_name"`          // "Tehran Stock Exchange (بورس تهران)"
	SessionState                    *string     `json:"session_state"`        // e.g. "OPEN", "CLOSED", null if unavailable
	OverallIndex                    *float64    `json:"overall_index"`        // شاخص کل
	OverallIndexChange              *float64    `json:"overall_index_change"` // تغییر ریالی شاخص کل
	OverallIndexChangePercent       *float64    `json:"overall_index_change_percent"`
	EqualWeightedIndex              *float64    `json:"equal_weighted_index"` // شاخص هم‌وزن
	EqualWeightedIndexChange        *float64    `json:"equal_weighted_index_change"`
	EqualWeightedIndexChangePercent *float64    `json:"equal_weighted_index_change_percent"`
	Indices                         []IndexItem `json:"indices"`              // always [] if empty, never null
	CoverageDescription             string      `json:"coverage_description"` // Scope notice
	Meta                            MetaInfo    `json:"meta"`
}

// InstrumentIdentity isolates instrument identification and classification from live prices.
type InstrumentIdentity struct {
	InsCode     string  `json:"ins_code"`
	Symbol      string  `json:"symbol"`
	CompanyName string  `json:"company_name"`
	EnglishName *string `json:"english_name"`
	ISIN        *string `json:"isin"`
	SectorCode  *string `json:"sector_code"`
	SectorName  *string `json:"sector_name"`
	MarketFlow  string  `json:"market_flow"`
	MarketBoard string  `json:"market_board"`
}

// MarketParameters represents regulatory and exchange trading constraints.
type MarketParameters struct {
	BaseVolume        int64    `json:"base_volume"`         // حجم مبنا
	TotalShares       *float64 `json:"total_shares"`        // تعداد کل سهام
	PermittedMinPrice *float64 `json:"permitted_min_price"` // کف دامنه مجاز روز
	PermittedMaxPrice *float64 `json:"permitted_max_price"` // سقف دامنه مجاز روز
}

// FundamentalIndicators represents company fundamentals provided by exchange.
type FundamentalIndicators struct {
	EPS      *float64 `json:"eps"`
	EPSRaw   *string  `json:"eps_raw"`
	SectorPE *float64 `json:"sector_pe"`
	PSR      *float64 `json:"psr"`
}

// PriceLimitsHistory represents weekly and annual price boundaries.
type PriceLimitsHistory struct {
	WeekMinPrice *float64 `json:"week_min_price"`
	WeekMaxPrice *float64 `json:"week_max_price"`
	YearMinPrice *float64 `json:"year_min_price"`
	YearMaxPrice *float64 `json:"year_max_price"`
}

// SymbolInfoOutput represents instrument master profile data with clear separation of concerns.
type SymbolInfoOutput struct {
	Identity              InstrumentIdentity    `json:"identity"`
	MarketParameters      MarketParameters      `json:"market_parameters"`
	FundamentalIndicators FundamentalIndicators `json:"fundamental_indicators"`
	PriceLimitsHistory    PriceLimitsHistory    `json:"price_limits_history"`
	Meta                  MetaInfo              `json:"meta"`
}

// SymbolPriceOutput represents the latest live price and trade summary.
type SymbolPriceOutput struct {
	InsCode                   string   `json:"ins_code"`
	Symbol                    string   `json:"symbol"`
	IsAdjusted                bool     `json:"is_adjusted"`                  // ALWAYS false (raw trading price)
	ClosingPrice              float64  `json:"closing_price"`                // قیمت پایانی
	LastTradePrice            float64  `json:"last_trade_price"`             // آخرین معامله
	YesterdayPrice            float64  `json:"yesterday_price"`              // قیمت دیروز
	FirstPrice                *float64 `json:"first_price"`                  // اولین قیمت روز (null if no trade)
	PriceChange               float64  `json:"price_change"`                 // تغییر آخرین معامله
	PriceChangePercent        float64  `json:"price_change_percent"`         // درصد تغییر آخرین معامله
	ClosingPriceChange        float64  `json:"closing_price_change"`         // تغییر قیمت پایانی نسبت به دیروز
	ClosingPriceChangePercent float64  `json:"closing_price_change_percent"` // درصد تغییر قیمت پایانی
	DayMinPrice               *float64 `json:"day_min_price"`                // کمترین قیمت روز
	DayMaxPrice               *float64 `json:"day_max_price"`                // بیشترین قیمت روز
	TradeVolume               int64    `json:"trade_volume"`                 // حجم کل معاملات (برگ سهم)
	TradeValue                float64  `json:"trade_value"`                  // ارزش کل معاملات (ریال)
	TradeCount                int64    `json:"trade_count"`                  // تعداد کل معاملات
	SymbolState               string   `json:"symbol_state"`                 // مجاز / متوقف / ممنوع
	SymbolStateCode           string   `json:"symbol_state_code"`            // کد وضعیت (A, IS, ...)
	IsHalted                  bool     `json:"is_halted"`                    // true if suspended
	LastTradeTime             *string  `json:"last_trade_time"`              // HH:MM:SS
	Meta                      MetaInfo `json:"meta"`
}

// OrderBookLevel represents one depth level in the orderbook.
type OrderBookLevel struct {
	Level      int     `json:"level"`       // 1 (top of book) to 5
	OrderCount int64   `json:"order_count"` // تعداد سفارش‌ها
	Volume     int64   `json:"volume"`      // حجم سفارش
	Price      float64 `json:"price"`       // قیمت در سطح مظنه
}

// OrderBookOutput represents best 5 bid/ask limits with explicit buy/sell separation.
type OrderBookOutput struct {
	InsCode   string           `json:"ins_code"`
	Symbol    string           `json:"symbol"`
	Depth     int              `json:"depth"`      // Depth count (1 to 5)
	HasOrders bool             `json:"has_orders"` // true if book has active quotes
	Bids      []OrderBookLevel `json:"bids"`       // Buy orders, sorted descending by price (best bid first)
	Asks      []OrderBookLevel `json:"asks"`       // Sell orders, sorted ascending by price (best ask first)
	Meta      MetaInfo         `json:"meta"`
}

// ClientTypeBreakdown represents individual or institutional money flow statistics.
type ClientTypeBreakdown struct {
	BuyVolume     int64    `json:"buy_volume"`      // حجم خرید
	BuyCount      int64    `json:"buy_count"`       // تعداد خریدار
	SellVolume    int64    `json:"sell_volume"`     // حجم فروش
	SellCount     int64    `json:"sell_count"`      // تعداد فروشنده
	NetVolume     int64    `json:"net_volume"`      // BuyVolume - SellVolume
	PerCapitaBuy  *float64 `json:"per_capita_buy"`  // سرانه خرید (حجم بر تعداد خریدار)
	PerCapitaSell *float64 `json:"per_capita_sell"` // سرانه فروش (حجم بر تعداد فروشنده)
}

// ClientTypeOutput represents individual vs institutional money flow and participant statistics.
type ClientTypeOutput struct {
	InsCode         string              `json:"ins_code"`
	Symbol          string              `json:"symbol"`
	Individual      ClientTypeBreakdown `json:"individual"`        // حقیقی
	Institutional   ClientTypeBreakdown `json:"institutional"`     // حقوقی
	BuyerPowerRatio *float64            `json:"buyer_power_ratio"` // سرانه خرید حقیقی به سرانه فروش حقیقی
	OwnershipFlow   *string             `json:"ownership_flow"`    // "real_to_legal", "legal_to_real", "balanced"
	Meta            MetaInfo            `json:"meta"`
}

// HistoryDailyRecord represents one historical trading day bar.
type HistoryDailyRecord struct {
	DateShamsi         string  `json:"date_shamsi"`      // YYYY/MM/DD
	DateGregorian      string  `json:"date_gregorian"`   // YYYY-MM-DD
	DateRaw            int     `json:"date_raw"`         // YYYYMMDD as delivered by TSETMC
	ClosingPrice       float64 `json:"closing_price"`    // قیمت پایانی
	LastTradePrice     float64 `json:"last_trade_price"` // آخرین معامله
	FirstPrice         float64 `json:"first_price"`      // اولین قیمت
	YesterdayPrice     float64 `json:"yesterday_price"`  // قیمت دیروز
	MinPrice           float64 `json:"min_price"`        // کمترین قیمت
	MaxPrice           float64 `json:"max_price"`        // بیشترین قیمت
	PriceChange        float64 `json:"price_change"`     // LastTradePrice - YesterdayPrice
	PriceChangePercent float64 `json:"price_change_percent"`
	TradeVolume        int64   `json:"trade_volume"` // برگ سهم
	TradeValue         float64 `json:"trade_value"`  // ریال
	TradeCount         int64   `json:"trade_count"`  // تعداد معاملات
}

// SymbolHistoryOutput represents daily historical prices and trade volume array.
type SymbolHistoryOutput struct {
	InsCode         string               `json:"ins_code"`
	Symbol          string               `json:"symbol"`
	RequestedLimit  int                  `json:"requested_limit"`
	ReturnedRecords int                  `json:"returned_records"`
	IsAdjusted      bool                 `json:"is_adjusted"` // ALWAYS false (raw trading prices)
	SortOrder       string               `json:"sort_order"`  // "descending_by_date"
	Records         []HistoryDailyRecord `json:"records"`     // always [] if empty, never null
	Meta            MetaInfo             `json:"meta"`
}

// MarketWatchItem represents a normalized snapshot row for one instrument in the full market watch.
type MarketWatchItem struct {
	InsCode           string           `json:"ins_code"`
	ISIN              string           `json:"isin"`
	Symbol            string           `json:"symbol"`
	CompanyName       string           `json:"company_name"`
	HEven             int              `json:"h_even"`
	FirstPrice        float64          `json:"first_price"`
	ClosePrice        float64          `json:"close_price"`
	LastPrice         float64          `json:"last_price"`
	TradesCount       int64            `json:"trades_count"`
	Volume            int64            `json:"volume"`
	Value             float64          `json:"value"`
	MinPrice          float64          `json:"min_price"`
	MaxPrice          float64          `json:"max_price"`
	YesterdayPrice    float64          `json:"yesterday_price"`
	EPS               float64          `json:"eps"`
	PE                float64          `json:"pe"`
	BaseVolume        int64            `json:"base_volume"`
	Flow              int              `json:"flow"`
	SectorCode        string           `json:"sector_code"`
	SectorName        string           `json:"sector_name"`
	PermittedMaxPrice float64          `json:"permitted_max_price"`
	PermittedMinPrice float64          `json:"permitted_min_price"`
	TotalShares       float64          `json:"total_shares"`
	YVal              string           `json:"y_val"`
	NAV               float64          `json:"nav"`
	MarketBoardCode   string           `json:"market_board_code"`
	MarketFlow        string           `json:"market_flow"`
	MarketBoard       string           `json:"market_board"`
	Bids              []OrderBookLevel `json:"bids"`
	Asks              []OrderBookLevel `json:"asks"`
}

// MarketWatchOutput contains the market-wide snapshot for all instruments.
type MarketWatchOutput struct {
	Items []MarketWatchItem `json:"items"`
	Meta  MetaInfo          `json:"meta"`
}

// ClientTypeAllItem holds individual and institutional trading volumes/counts for one instrument.
type ClientTypeAllItem struct {
	InsCode     string `json:"ins_code"`
	BuyCountI   int64  `json:"buy_count_i"`
	BuyCountN   int64  `json:"buy_count_n"`
	BuyIVolume  int64  `json:"buy_i_volume"`
	BuyNVolume  int64  `json:"buy_n_volume"`
	SellCountI  int64  `json:"sell_count_i"`
	SellCountN  int64  `json:"sell_count_n"`
	SellIVolume int64  `json:"sell_i_volume"`
	SellNVolume int64  `json:"sell_n_volume"`
}
