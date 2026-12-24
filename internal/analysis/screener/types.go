package screener

import (
	"time"
)

// FilterOperator represents comparison operators for screener criteria.
type FilterOperator string

const (
	OpGT      FilterOperator = "gt"      // Greater than (>)
	OpGTE     FilterOperator = "gte"     // Greater than or equal (>=)
	OpLT      FilterOperator = "lt"      // Less than (<)
	OpLTE     FilterOperator = "lte"     // Less than or equal (<=)
	OpEQ      FilterOperator = "eq"      // Equal (==)
	OpNEQ     FilterOperator = "neq"     // Not equal (!=)
	OpBetween FilterOperator = "between" // Between [Value, Value2] inclusive
)

// FilterCriterion defines a single deterministic condition on a numerical or categorical metric.
type FilterCriterion struct {
	Field       string         `json:"field"`                  // Metric identifier (e.g. "pe_ratio", "buyer_power_ratio", "rsi_14")
	Operator    FilterOperator `json:"operator"`               // Comparison operator
	Value       float64        `json:"value"`                  // Comparison target value
	Value2      float64        `json:"value2,omitempty"`       // Second value for "between" operator
	StringValue string         `json:"string_value,omitempty"` // Target value for string-based comparisons (e.g. status)
}

// RankingFactor defines a metric and its weight for composite multi-factor ranking.
type RankingFactor struct {
	Field          string  `json:"field"`            // Metric identifier to rank by
	Weight         float64 `json:"weight"`           // Relative importance weight (positive float)
	HigherIsBetter bool    `json:"higher_is_better"` // true: highest value gets top score, false: lowest value gets top score (e.g. P/E)
}

// ScreenerConfig holds all filter criteria, ranking factors, and universe exclusion rules.
type ScreenerConfig struct {
	Name                string            `json:"name"`
	Description         string            `json:"description,omitempty"`
	Filters             []FilterCriterion `json:"filters"`
	Ranking             []RankingFactor   `json:"ranking"`
	ExcludeSuspended    bool              `json:"exclude_suspended"`     // Drop symbols with status not active/permitted
	ExcludeLockedQueues bool              `json:"exclude_locked_queues"` // Drop symbols locked in buy/sell queues with no trades
	MinTradeValue       float64           `json:"min_trade_value"`       // Minimum liquidity threshold in Rials
	Normalization       string            `json:"normalization,omitempty"` // "minmax" (default), "winsorized" (5th-95th clipped), or "percentile"
	TopN                int               `json:"top_n,omitempty"`         // Optional cap on returned ranked rows after sorting
}

// Preset represents a saved screener configuration.
type Preset struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Config      ScreenerConfig `json:"config"`
	IsBuiltin   bool           `json:"is_builtin"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// SymbolData holds normalized point-in-time metrics for a single symbol evaluated by the screener.
type SymbolData struct {
	Symbol          string             `json:"symbol"`
	InsCode         string             `json:"ins_code"`
	CompanyName     string             `json:"company_name"`
	Status          string             `json:"status"` // "A", "I", "مجاز", "ممنوع-متوقف", etc.
	IsSuspended     bool               `json:"is_suspended"`
	IsLockedQueue   bool               `json:"is_locked_queue"`
	LastPrice       float64            `json:"last_price"`
	ClosePrice      float64            `json:"close_price"`
	YesterdayPrice  float64            `json:"yesterday_price"`
	PriceChangePct  float64            `json:"price_change_pct"`
	CloseChangePct  float64            `json:"close_change_pct"`
	Volume          int64              `json:"volume"`
	Value           float64            `json:"value"` // Trade value in Rials
	TradesCount     int64              `json:"trades_count"`
	Metrics         map[string]float64 `json:"metrics"`          // Arbitrary named metrics (rsi_14, pe_ratio, buyer_power_ratio, etc.)
	StringMetrics   map[string]string  `json:"string_metrics"`   // Categorical properties (sector, market, etc.)
	MissingOrWarmup []string           `json:"missing_or_warmup"`// Metrics that could not be computed (warmup period or missing source)
}

// FactorScoreDetail shows the individual factor calculation for transparency.
type FactorScoreDetail struct {
	Field          string  `json:"field"`
	RawValue       float64 `json:"raw_value"`
	Normalized     float64 `json:"normalized"` // Scaled between 0.0 and 1.0
	Weight         float64 `json:"weight"`
	WeightedScore  float64 `json:"weighted_score"`
	HigherIsBetter bool    `json:"higher_is_better"`
}

// RankedSymbol represents a symbol that passed all filters, with its rank and score decomposition.
type RankedSymbol struct {
	Rank           int                          `json:"rank"`
	Symbol         string                       `json:"symbol"`
	InsCode        string                       `json:"ins_code"`
	CompanyName    string                       `json:"company_name"`
	Status         string                       `json:"status"`
	LastPrice      float64                      `json:"last_price"`
	PriceChangePct float64                      `json:"price_change_pct"`
	TradeValue     float64                      `json:"trade_value"`
	CompositeScore float64                      `json:"composite_score"` // Final combined score (0.0 to 1.0 or weighted)
	FactorCoverage float64                      `json:"factor_coverage"` // Share of configured factor weight actually present (0.0 to 1.0)
	MissingFactors []string                     `json:"missing_factors,omitempty"`
	FactorScores   map[string]FactorScoreDetail `json:"factor_scores"`   // Transparent breakdown per ranking factor
	RawMetrics     map[string]float64           `json:"raw_metrics"`     // Snapshot of metrics used in filtering & ranking
}

// ExcludedSymbol documents why a specific symbol was dropped from the screening results.
type ExcludedSymbol struct {
	Symbol      string   `json:"symbol"`
	CompanyName string   `json:"company_name,omitempty"`
	Reasons     []string `json:"reasons"` // Explicit list of failed criteria or exclusion triggers
}

// ScreeningResult represents the complete, deterministic output of a screener run.
type ScreeningResult struct {
	Timestamp           time.Time        `json:"timestamp"`
	TotalUniverseCount  int              `json:"total_universe_count"`
	PassedCount         int              `json:"passed_count"`
	ExcludedCount       int              `json:"excluded_count"`
	Results             []RankedSymbol   `json:"results"` // Sorted by Rank ascending (CompositeScore descending)
	Excluded            []ExcludedSymbol `json:"excluded"`
	ConfigUsed          ScreenerConfig   `json:"config_used"`
	StatutoryDisclaimer string           `json:"statutory_disclaimer"`
}

// ScreenRequest is the parameter payload for running the screener via IPC or server API.
type ScreenRequest struct {
	Config   ScreenerConfig `json:"config"`
	Universe []SymbolData   `json:"universe,omitempty"` // Optional custom universe; if empty, uses active market universe
}
