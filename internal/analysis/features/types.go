package features

import (
	"errors"
	"sync"
	"time"

	"mcp-market/internal/analysis/technical"
)

// FeatureCategory classifies features by analytical domain.
type FeatureCategory string

const (
	CategoryTrend       FeatureCategory = "trend"
	CategoryMomentum    FeatureCategory = "momentum"
	CategoryVolatility  FeatureCategory = "volatility"
	CategoryVolume      FeatureCategory = "volume"
	CategoryMoneyFlow   FeatureCategory = "money_flow"
	CategoryStatistical FeatureCategory = "statistical"
	CategoryCautionary  FeatureCategory = "cautionary"
	CategoryOrderBook   FeatureCategory = "orderbook"
	CategoryFundamental FeatureCategory = "fundamental"
)

// Bar represents a normalized daily trading record for a single symbol.
type Bar struct {
	Date                string    `json:"date"`        // YYYY-MM-DD
	DateShamsi          string    `json:"date_shamsi"` // YYYY/MM/DD
	Time                time.Time `json:"-"`
	Open                float64   `json:"open"`
	High                float64   `json:"high"`
	Low                 float64   `json:"low"`
	Close               float64   `json:"close"`
	LastTrade           float64   `json:"last_trade"`
	YesterdayPrice      float64   `json:"yesterday_price"`
	Volume              int64     `json:"volume"`
	Value               float64   `json:"value"`
	TradesCount         int64     `json:"trades_count"`
	SharesCount         int64     `json:"shares_count,omitempty"`      // Total company shares (e.g. for turnover)
	FloatSharesRatio    *float64  `json:"float_shares_ratio,omitempty"` // Free float ratio
	SectorCode          string    `json:"sector_code,omitempty"`       // Sector/industry code for cross-sectional neutralization

	// Individual vs Institutional client trade flows (حقیقی / حقوقی)
	IndividualBuyVol    int64 `json:"individual_buy_vol"`
	IndividualBuyCount  int64 `json:"individual_buy_count"`
	IndividualSellVol   int64 `json:"individual_sell_vol"`
	IndividualSellCount int64 `json:"individual_sell_count"`
	InstitBuyVol        int64 `json:"instit_buy_vol"`
	InstitBuyCount      int64 `json:"instit_buy_count"`
	InstitSellVol       int64 `json:"instit_sell_vol"`
	InstitSellCount     int64 `json:"instit_sell_count"`
}

// BarFromCandle converts an existing technical.Candle to a Bar.
func BarFromCandle(c technical.Candle) Bar {
	return Bar{
		Date:           c.Date,
		DateShamsi:     c.DateShamsi,
		Time:           c.Time,
		Open:           c.Open,
		High:           c.High,
		Low:            c.Low,
		Close:          c.Close,
		LastTrade:      c.LastTrade,
		YesterdayPrice: c.YesterdayPrice,
		Volume:         c.Volume,
		Value:          c.Value,
	}
}

// BarsFromCandles converts a slice of technical.Candles to Bars.
func BarsFromCandles(candles []technical.Candle) []Bar {
	bars := make([]Bar, len(candles))
	for i, c := range candles {
		bars[i] = BarFromCandle(c)
	}
	return bars
}

// ComputeFunc computes a series of feature values over chronologically sorted bars.
// Returns a slice of exact same length len(bars).
// If a bar has insufficient warmup or invalid inputs, the corresponding element is nil.
type ComputeFunc func(bars []Bar) []*float64

// FeatureDef encapsulates a feature definition, its metadata, and computation logic.
type FeatureDef struct {
	ID          string          `json:"id"`          // Canonical unique identifier (e.g. "sma_20", "rsi_14")
	Name        string          `json:"name"`        // Human-readable title
	Category    FeatureCategory `json:"category"`    // Domain category
	WarmupBars  int             `json:"warmup_bars"` // Minimum number of bars before producing a valid value
	Unit        string          `json:"unit"`        // Unit/scale: "ratio", "percent", "price", "volume", "zscore"
	Description string          `json:"description"` // Technical description
	ForwardOnly bool            `json:"forward_only,omitempty"` // true if feature can only be evaluated forward (e.g. order book)
	Tags        []string        `json:"tags,omitempty"`
	Compute     ComputeFunc     `json:"-"`
}

// Registry manages the set of available features.
type Registry struct {
	mu       sync.RWMutex
	features map[string]FeatureDef
}

// NewRegistry creates an empty feature registry.
func NewRegistry() *Registry {
	return &Registry{
		features: make(map[string]FeatureDef),
	}
}

// Register registers a new feature definition.
func (r *Registry) Register(def FeatureDef) error {
	if def.ID == "" {
		return errors.New("feature ID cannot be empty")
	}
	if def.Compute == nil {
		return errors.New("feature Compute function cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.features[def.ID] = def
	return nil
}

// Get returns the feature definition for the given ID.
func (r *Registry) Get(id string) (FeatureDef, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	def, ok := r.features[id]
	return def, ok
}

// List returns all registered features sorted by category and ID.
func (r *Registry) List() []FeatureDef {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]FeatureDef, 0, len(r.features))
	for _, f := range r.features {
		list = append(list, f)
	}
	return list
}

// Compute executes the feature calculation for the given ID over the provided bars.
func (r *Registry) Compute(id string, bars []Bar) ([]*float64, error) {
	r.mu.RLock()
	def, ok := r.features[id]
	r.mu.RUnlock()

	if !ok {
		return nil, errors.New("unknown feature: " + id)
	}
	return def.Compute(bars), nil
}
