package backtest

// TradeSide represents buy or sell side of an execution.
type TradeSide string

const (
	TradeSideBuy  TradeSide = "BUY"
	TradeSideSell TradeSide = "SELL"
)

// ExitReason describes why a position was liquidated.
type ExitReason string

const (
	ExitReasonSignal     ExitReason = "SIGNAL_EXIT"
	ExitReasonStopLoss   ExitReason = "STOP_LOSS"
	ExitReasonTakeProfit ExitReason = "TAKE_PROFIT"
	ExitReasonEndOfData  ExitReason = "END_OF_DATA"
)

// FeeModel defines TSE transaction fees and slippage parameters.
type FeeModel struct {
	// BuyFeeRate is the standard TSE buy transaction fee (default: ~0.003712 = 0.3712%).
	BuyFeeRate float64 `json:"buy_fee_rate"`
	// SellFeeRate is the standard TSE sell transaction fee + capital tax (default: ~0.0088 = 0.88%).
	SellFeeRate float64 `json:"sell_fee_rate"`
	// SlippageRate is execution price penalty (default: 0.001 = 0.1%).
	SlippageRate float64 `json:"slippage_rate"`
	// DailyPriceLimitPct is an optional explicit daily band override (e.g. 0.05
	// for ±5%). Zero (the default) uses the date-dependent schedule from the
	// limits package: ±3% until 2026-12-21, then ±5% for stocks and ±8% for
	// leveraged funds from 2026-12-22 (1 Dey 1405).
	DailyPriceLimitPct float64 `json:"daily_price_limit_pct"`
}

// DefaultFeeModel returns standard TSE fees, taxes, and liquidity slippage.
func DefaultFeeModel() FeeModel {
	return FeeModel{
		BuyFeeRate:         0.003712, // 0.3712%
		SellFeeRate:        0.008800, // 0.8800% (includes 0.5% transaction tax)
		SlippageRate:       0.001000, // 0.1% baseline slippage
		DailyPriceLimitPct: 0.000000, // dynamic schedule by date/instrument
	}
}

// DailyBar represents a single trading day's price, volume, and metadata for a symbol.
type DailyBar struct {
	Date          string             `json:"date"`
	Open          float64            `json:"open"`
	High          float64            `json:"high"`
	Low           float64            `json:"low"`
	Close         float64            `json:"close"`
	PrevClose     float64            `json:"prev_close"`
	Volume        int64              `json:"volume"`
	Value         float64            `json:"value"`
	TradesCount   int64              `json:"trades_count"`
	IsSuspended   bool               `json:"is_suspended"`
	UpperLimit    float64            `json:"upper_limit"`
	LowerLimit    float64            `json:"lower_limit"`
	Sector        string             `json:"sector"`
	LiquidityTier int                `json:"liquidity_tier"` // 1 (lowest) to 10 (highest)
	CustomMetrics map[string]float64 `json:"custom_metrics,omitempty"`
}

// TradeExecution records an executed order in the backtest.
type TradeExecution struct {
	ID          string    `json:"id"`
	Symbol      string    `json:"symbol"`
	Sector      string    `json:"sector"`
	Side        TradeSide `json:"side"`
	Date        string    `json:"date"`
	Price       float64   `json:"price"`
	Shares      int64     `json:"shares"`
	GrossAmount float64   `json:"gross_amount"`
	Fee         float64   `json:"fee"`
	NetAmount   float64   `json:"net_amount"`
	Reason      string    `json:"reason"`
	PnL         float64   `json:"pnl,omitempty"`
	PnLPct      float64   `json:"pnl_pct,omitempty"`
}

// Position tracks an open position held by the portfolio.
type Position struct {
	Symbol            string  `json:"symbol"`
	Sector            string  `json:"sector"`
	Shares            int64   `json:"shares"`
	AverageEntryPrice float64 `json:"average_entry_price"`
	EntryFee          float64 `json:"entry_fee,omitempty"`
	CurrentPrice      float64 `json:"current_price"`
	MarketValue       float64 `json:"market_value"`
	UnrealizedPnL     float64 `json:"unrealized_pnl"`
	UnrealizedPnLPct  float64 `json:"unrealized_pnl_pct"`
	EntryDate         string  `json:"entry_date"`
	HoldingDays       int     `json:"holding_days"`
}

// DailyEquity records portfolio value, cash, and benchmark on a given trading day.
type DailyEquity struct {
	Date                 string  `json:"date"`
	Cash                 float64 `json:"cash"`
	HoldingsValue        float64 `json:"holdings_value"`
	TotalEquity          float64 `json:"total_equity"`
	DailyReturnPct       float64 `json:"daily_return_pct"`
	DrawdownPct          float64 `json:"drawdown_pct"`
	BenchmarkValue       float64 `json:"benchmark_value"`
	BenchmarkDailyReturn float64 `json:"benchmark_daily_return"`
	ActivePositionsCount int     `json:"active_positions_count"`
}

// PerformanceMetrics provides comprehensive statistical risk/return metrics.
type PerformanceMetrics struct {
	InitialCapital     float64 `json:"initial_capital"`
	FinalEquity        float64 `json:"final_equity"`
	TotalReturnPct     float64 `json:"total_return_pct"`
	CAGR               float64 `json:"cagr"`
	BenchmarkReturnPct float64 `json:"benchmark_return_pct"`
	Alpha              float64 `json:"alpha"`
	Beta               float64 `json:"beta"`
	SharpeRatio        float64 `json:"sharpe_ratio"`
	SortinoRatio       float64 `json:"sortino_ratio"`
	MaxDrawdownPct     float64 `json:"max_drawdown_pct"`
	MaxDrawdownDays    int     `json:"max_drawdown_days"`
	CalmarRatio        float64 `json:"calmar_ratio"`
	TotalTrades        int     `json:"total_trades"`
	WinningTrades      int     `json:"winning_trades"`
	LosingTrades       int     `json:"losing_trades"`
	WinRatePct         float64 `json:"win_rate_pct"`
	ProfitFactor       float64 `json:"profit_factor"`
	AverageWin         float64 `json:"average_win"`
	AverageLoss        float64 `json:"average_loss"`
	TotalFeesPaid      float64 `json:"total_fees_paid"`
}

// SectorPerformance breaks down backtest results by market sector.
type SectorPerformance struct {
	Sector       string  `json:"sector"`
	TotalTrades  int     `json:"total_trades"`
	WinningCount int     `json:"winning_count"`
	WinRatePct   float64 `json:"win_rate_pct"`
	RealizedPnL  float64 `json:"realized_pnl"`
	ReturnPct    float64 `json:"return_pct"`
}

// LiquidityDecilePerformance breaks down backtest results across 10 liquidity tiers.
type LiquidityDecilePerformance struct {
	Decile       int     `json:"decile"` // 1 (lowest volume) to 10 (highest volume)
	TotalTrades  int     `json:"total_trades"`
	WinningCount int     `json:"winning_count"`
	WinRatePct   float64 `json:"win_rate_pct"`
	RealizedPnL  float64 `json:"realized_pnl"`
}

// BacktestRequest specifies strategy parameters and execution constraints.
type BacktestRequest struct {
	StrategyID        string   `json:"strategy_id"`
	InitialCapital    float64  `json:"initial_capital"`
	StartDate         string   `json:"start_date,omitempty"`
	EndDate           string   `json:"end_date,omitempty"`
	Symbols           []string `json:"symbols,omitempty"`
	FeeModel          FeeModel `json:"fee_model"`
	MaxPositions      int      `json:"max_positions"`
	AllocationPct     float64  `json:"allocation_pct"`
	EnforceLimitLocks bool     `json:"enforce_limit_locks"`
	EnforceSuspension bool     `json:"enforce_suspension"`
	// InstrumentProfile selects the daily band schedule: "standard" (stocks,
	// default) or "leveraged" (leveraged funds). Ignored when FeeModel sets an
	// explicit DailyPriceLimitPct override.
	InstrumentProfile string             `json:"instrument_profile,omitempty"`
	// BlockedEntryDates suppresses new BUY entries on flagged high-stress dates
	// while still permitting SELL exits and stop/lock checks.
	BlockedEntryDates map[string]bool    `json:"blocked_entry_dates,omitempty"`
	Parameters        map[string]float64 `json:"parameters,omitempty"`
}

// ExecutionAudit counts orders rejected by market micro-structure guards and
// records which price-band basis the simulation used.
type ExecutionAudit struct {
	OrdersBlockedByUpperLock  int    `json:"orders_blocked_by_upper_lock"`
	OrdersBlockedByLowerLock  int    `json:"orders_blocked_by_lower_lock"`
	OrdersBlockedBySuspension int    `json:"orders_blocked_by_suspension"`
	OrdersBlockedByRegime     int    `json:"orders_blocked_by_regime"`
	PriceBandMode             string `json:"price_band_mode"` // dynamic_schedule | fee_model_override
	InstrumentProfile         string `json:"instrument_profile"`
}

// BacktestResult contains the complete results of a deterministic backtest run.
type BacktestResult struct {
	StrategyID          string                       `json:"strategy_id"`
	StrategyName        string                       `json:"strategy_name"`
	Config              BacktestRequest              `json:"config"`
	Metrics             PerformanceMetrics           `json:"metrics"`
	EquityCurve         []DailyEquity                `json:"equity_curve"`
	Trades              []TradeExecution             `json:"trades"`
	SectorBreakdown     []SectorPerformance          `json:"sector_breakdown"`
	LiquidityBreakdown  []LiquidityDecilePerformance `json:"liquidity_breakdown"`
	ExecutionAudit      ExecutionAudit               `json:"execution_audit"`
	StatutoryDisclaimer string                       `json:"statutory_disclaimer"`
}

const StatutoryDisclaimer = "کلیه نتایج، معیارهای آماری و شبیه‌سازی‌های معاملات در موتور بک‌تست کاملاً گذشته‌نگر و فرضی بوده و عملکرد گذشته به هیچ عنوان تضمین‌کننده بازدهی آینده نیست. این محاسبات صرفاً جهت پژوهش کمی و سنجش ریسک طراحی شده و هرگز سیگنال خرید/فروش، هدف قیمتی یا مشاوره سرمایه‌گذاری محسوب نمی‌شوند."
