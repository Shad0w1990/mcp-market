package formulalab

import (
	"errors"
	"fmt"
	"sort"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
)

// Dataset encapsulates market data split into discovery (train) and hold-out periods.
type Dataset struct {
	Universe     map[string][]features.Bar // symbol -> bars (chronologically sorted)
	Dates        []string                  // all unique chronological dates
	DateIndices  map[string]int            // date string -> index
	Sectors      map[string]string         // symbol -> sector code
	TrainDates   []string                  // training/discovery dates (e.g. first 70%)
	HoldoutDates []string                  // hold-out dates (e.g. remaining 30%)
	HoldoutSealed bool                     // true if hold-out evaluation has already been consumed
}

// NewDataset creates and validates a Dataset from universe data and train ratio.
func NewDataset(universe map[string][]features.Bar, sectors map[string]string, trainRatio float64) (*Dataset, error) {
	if len(universe) == 0 {
		return nil, errors.New("universe is empty")
	}
	if trainRatio <= 0.1 || trainRatio >= 0.95 {
		trainRatio = 0.70 // Default 70% train, 30% holdout
	}

	seenDates := make(map[string]bool)
	for _, bars := range universe {
		for _, b := range bars {
			if b.Date != "" {
				seenDates[b.Date] = true
			}
		}
	}

	dates := make([]string, 0, len(seenDates))
	for d := range seenDates {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	if len(dates) < 20 {
		return nil, fmt.Errorf("insufficient trading dates for validation: need at least 20, got %d", len(dates))
	}

	dateIndices := make(map[string]int, len(dates))
	for i, d := range dates {
		dateIndices[d] = i
	}

	splitIdx := int(float64(len(dates)) * trainRatio)
	if splitIdx < 10 || len(dates)-splitIdx < 5 {
		return nil, errors.New("dataset too small for train/holdout split")
	}

	trainDates := dates[:splitIdx]
	holdoutDates := dates[splitIdx:]

	return &Dataset{
		Universe:     universe,
		Dates:        dates,
		DateIndices:  dateIndices,
		Sectors:      sectors,
		TrainDates:   trainDates,
		HoldoutDates: holdoutDates,
	}, nil
}

// SimulationConfig specifies financial frictions and evaluation parameters.
type SimulationConfig struct {
	Horizons          []int   `json:"horizons"`           // Forward return horizons in trading days, e.g. [1, 3, 5]
	CommissionRate    float64 `json:"commission_rate"`    // Round-trip transaction friction, e.g. 0.0125 (1.25%)
	MaxVolumeRatio    float64 `json:"max_volume_ratio"`   // Max volume participation limit, e.g. 0.10 (10%)
	PriceLimitPct     float64 `json:"price_limit_pct"`    // Daily price fluctuation limit, e.g. 0.05 (+-5%)
	ComplexityLambda  float64 `json:"complexity_lambda"`  // Complexity penalty coefficient, e.g. 0.05
	MinSymbolCoverage int     `json:"min_symbol_coverage"`// Min symbols with valid scores required per cross-section
}

// DefaultSimulationConfig returns industry standard configurations for the Tehran Stock Exchange.
func DefaultSimulationConfig() SimulationConfig {
	return SimulationConfig{
		Horizons:          []int{1, 3, 5},
		CommissionRate:    0.0125, // 1.25% TSE round-trip commission & tax
		MaxVolumeRatio:    0.10,   // Max 10% daily volume
		PriceLimitPct:     0.05,   // 5% standard daily band limit
		ComplexityLambda:  0.05,
		MinSymbolCoverage: 2,
	}
}

// HorizonStats holds statistical performance metrics for a specific forward horizon.
type HorizonStats struct {
	Horizon           int       `json:"horizon"`
	MeanIC            float64   `json:"mean_ic"`             // Mean Spearman Information Coefficient
	StdIC             float64   `json:"std_ic"`              // Standard deviation of daily IC
	ICIR              float64   `json:"icir"`                // IC Information Ratio (MeanIC / StdIC)
	TStat             float64   `json:"t_stat"`              // t-statistic for MeanIC != 0
	PValue            float64   `json:"p_value"`             // Two-sided p-value
	PositiveICRatio   float64   `json:"positive_ic_ratio"`   // Percentage of days with positive IC
	TopQuantileReturn float64   `json:"top_quantile_return"` // Average return of top decile (with friction)
	BotQuantileReturn float64   `json:"bot_quantile_return"` // Average return of bottom decile (with friction)
	QuantileSpread    float64   `json:"quantile_spread"`     // Top - Bottom quantile return spread
	ValidDaysCount    int       `json:"valid_days_count"`    // Number of days evaluated
	DailyICs          []float64 `json:"-"`                   // Raw series of daily cross-sectional ICs
}

// EvaluationResult aggregates multi-horizon metrics and statistical controls.
type EvaluationResult struct {
	FormulaID         string               `json:"formula_id"`
	FormulaName       string               `json:"formula_name"`
	NodeCount         int                  `json:"node_count"`
	Horizons          map[int]HorizonStats `json:"horizons"`
	PrimaryHorizon    int                  `json:"primary_horizon"` // Default 3 days
	PrimaryICIR       float64              `json:"primary_icir"`
	PenalizedScore    float64              `json:"penalized_score"` // ICIR * (1 - lambda * (nodeCount / maxNodes))
	DeflatedSharpe    float64              `json:"deflated_sharpe"` // DSR accounting for multiple testing
	BootstrapPValue   float64              `json:"bootstrap_p_value"`
	NegativeControlPass bool               `json:"negative_control_pass"` // Pass if random walk has insignificant IC
	PositiveControlPass bool               `json:"positive_control_pass"` // Pass if injected signal is detected
	HoldoutStats      *HorizonStats        `json:"holdout_stats,omitempty"`
	HoldoutPassed     bool                 `json:"holdout_passed"`
}

// Candidate represents a candidate formula evaluated during search.
type Candidate struct {
	Formula *formula.Formula  `json:"formula"`
	Result  *EvaluationResult `json:"result"`
}
