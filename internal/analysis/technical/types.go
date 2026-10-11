package technical

import (
	"time"
)

// Candle represents an individual OHLCV historical trading bar.
type Candle struct {
	Date           string    `json:"date"`            // YYYY-MM-DD
	DateShamsi     string    `json:"date_shamsi"`     // YYYY/MM/DD
	DateRaw        int       `json:"date_raw"`        // YYYYMMDD
	Time           time.Time `json:"-"`               // parsed internal time for sorting & ordering checks
	Open           float64   `json:"open"`            // First price
	High           float64   `json:"high"`            // Daily max
	Low            float64   `json:"low"`             // Daily min
	Close          float64   `json:"close"`           // Closing price (PClosing in TSETMC)
	LastTrade      float64   `json:"last_trade"`      // Last trade price (PDrCotVal)
	YesterdayPrice float64   `json:"yesterday_price"` // Previous day closing
	Volume         int64     `json:"volume"`          // Trade volume in shares
	Value          float64   `json:"value"`           // Trade value in Rials
}

// IndicatorConfig holds customizable parameters for technical indicator calculations.
type IndicatorConfig struct {
	SMAPeriods      []int   `json:"sma_periods"`       // e.g. [20, 50]
	EMAPeriods      []int   `json:"ema_periods"`       // e.g. [12, 26]
	RSIPeriod       int     `json:"rsi_period"`        // default 14
	MACDFast        int     `json:"macd_fast"`         // default 12
	MACDSlow        int     `json:"macd_slow"`         // default 26
	MACDSignal      int     `json:"macd_signal"`       // default 9
	BBPeriod        int     `json:"bb_period"`         // default 20
	BBStdDevMult    float64 `json:"bb_std_dev_mult"`   // default 2.0
	ATRPeriod       int     `json:"atr_period"`        // default 14
	VolumeSMAPeriod int     `json:"volume_sma_period"` // default 20
	PriceSource     string  `json:"price_source"`      // "closing" (default) or "last_trade"
}

// DefaultConfig returns industry-standard technical indicator parameters.
func DefaultConfig() IndicatorConfig {
	return IndicatorConfig{
		SMAPeriods:      []int{20, 50},
		EMAPeriods:      []int{12, 26},
		RSIPeriod:       14,
		MACDFast:        12,
		MACDSlow:        26,
		MACDSignal:      9,
		BBPeriod:        20,
		BBStdDevMult:    2.0,
		ATRPeriod:       14,
		VolumeSMAPeriod: 20,
		PriceSource:     "closing",
	}
}

// BollingerValue represents Upper, Middle, Lower bands and derived metrics.
type BollingerValue struct {
	Upper     *float64 `json:"upper"`
	Middle    *float64 `json:"middle"`
	Lower     *float64 `json:"lower"`
	BandWidth *float64 `json:"bandwidth"` // (Upper - Lower) / Middle * 100
	PercentB  *float64 `json:"percent_b"` // (Price - Lower) / (Upper - Lower)
}

// MACDValue represents MACD line, Signal line and Histogram.
type MACDValue struct {
	MACD      *float64 `json:"macd"`
	Signal    *float64 `json:"signal"`
	Histogram *float64 `json:"histogram"` // MACD - Signal
}

// VolumeAnalysis represents trade volume metrics and moving averages.
type VolumeAnalysis struct {
	CurrentVolume int64    `json:"current_volume"`
	AverageVolume *float64 `json:"average_volume"` // SMA of volume
	VolumeRatio   *float64 `json:"volume_ratio"`   // CurrentVolume / AverageVolume
}

// LatestSummary contains the most recent indicator values computed on the last available candle.
type LatestSummary struct {
	Date               string              `json:"date"`
	DateShamsi         string              `json:"date_shamsi"`
	Close              float64             `json:"close"`
	PriceChangePercent *float64            `json:"price_change_percent"`
	SMA                map[string]*float64 `json:"sma"` // key: "sma_20", "sma_50"
	EMA                map[string]*float64 `json:"ema"` // key: "ema_12", "ema_26"
	RSI                *float64            `json:"rsi"`
	MACD               *MACDValue          `json:"macd"`
	BollingerBands     *BollingerValue     `json:"bollinger_bands"`
	ATR                *float64            `json:"atr"`
	Volume             *VolumeAnalysis     `json:"volume"`
}

// BarAnalysis contains calculated indicator points for a single point in time.
type BarAnalysis struct {
	Date               string              `json:"date"`
	DateShamsi         string              `json:"date_shamsi"`
	Close              float64             `json:"close"`
	PriceChangePercent *float64            `json:"price_change_percent"`
	SMA                map[string]*float64 `json:"sma,omitempty"`
	EMA                map[string]*float64 `json:"ema,omitempty"`
	RSI                *float64            `json:"rsi,omitempty"`
	MACD               *MACDValue          `json:"macd,omitempty"`
	BollingerBands     *BollingerValue     `json:"bollinger_bands,omitempty"`
	ATR                *float64            `json:"atr,omitempty"`
	Volume             *VolumeAnalysis     `json:"volume,omitempty"`
}

// AnalysisResult is the comprehensive result of technical analysis.
type AnalysisResult struct {
	Symbol          string          `json:"symbol"`
	InsCode         string          `json:"ins_code"`
	CandleCount     int             `json:"candle_count"`
	IsAdjusted      bool            `json:"is_adjusted"` // Always false for raw exchange data
	PriceSourceUsed string          `json:"price_source_used"`
	ConfigUsed      IndicatorConfig `json:"config_used"`
	Latest          LatestSummary   `json:"latest"`
	RecentSeries    []BarAnalysis   `json:"recent_series"` // Last 15 bars for trend/momentum context
	WarmupNotes     []string        `json:"warmup_notes,omitempty"`
	Disclaimer      string          `json:"disclaimer"`
}
