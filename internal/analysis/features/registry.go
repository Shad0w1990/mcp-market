package features

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"mcp-market/internal/analysis/technical"
)

var defaultRegistry *Registry

func init() {
	defaultRegistry = NewDefaultRegistry()
}

// DefaultRegistry returns the global singleton registry populated with all core Stage 1 features.
func DefaultRegistry() *Registry {
	return defaultRegistry
}

// NewDefaultRegistry initializes and returns a registry populated with all standard features.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()

	// 1. Moving Averages & Trend
	registerMA := func(idPrefix string, period int, cat FeatureCategory, desc string, fn func(prices []float64, n int) []*float64) {
		id := fmt.Sprintf("%s_%d", idPrefix, period)
		_ = r.Register(FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("%s %d", strings.ToUpper(idPrefix), period),
			Category:    cat,
			WarmupBars:  period,
			Unit:        "price",
			Description: desc,
			Compute: func(bars []Bar) []*float64 {
				return fn(ExtractClose(bars), period)
			},
		})
	}

	// SMA
	smaCalc := func(prices []float64, n int) []*float64 {
		res, err := technical.CalculateSMA(prices, n)
		if err != nil {
			return make([]*float64, len(prices))
		}
		return res
	}
	registerMA("sma", 20, CategoryTrend, "Simple Moving Average 20", smaCalc)
	registerMA("sma", 50, CategoryTrend, "Simple Moving Average 50", smaCalc)
	registerMA("sma", 200, CategoryTrend, "Simple Moving Average 200", smaCalc)

	// EMA
	emaCalc := func(prices []float64, n int) []*float64 {
		res, err := technical.CalculateEMA(prices, n)
		if err != nil {
			return make([]*float64, len(prices))
		}
		return res
	}
	registerMA("ema", 12, CategoryTrend, "Exponential Moving Average 12", emaCalc)
	registerMA("ema", 26, CategoryTrend, "Exponential Moving Average 26", emaCalc)

	// WMA
	registerMA("wma", 20, CategoryTrend, "Weighted Moving Average 20", CalculateWMA)

	// Linear Regression Slope
	_ = r.Register(FeatureDef{
		ID:          "reg_slope_20",
		Name:        "Linear Regression Slope 20",
		Category:    CategoryTrend,
		WarmupBars:  20,
		Unit:        "ratio",
		Description: "Linear regression slope of closing prices over 20 periods",
		Compute: func(bars []Bar) []*float64 {
			return CalculateLinearRegressionSlope(ExtractClose(bars), 20)
		},
	})

	// 2. Momentum & Oscillators
	// ROC
	rocCalc := func(period int) {
		id := fmt.Sprintf("roc_%d", period)
		_ = r.Register(FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("Rate of Change %d", period),
			Category:    CategoryMomentum,
			WarmupBars:  period + 1,
			Unit:        "percent",
			Description: fmt.Sprintf("Percentage price change over %d periods", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateROC(ExtractClose(bars), period)
			},
		})
	}
	rocCalc(10)
	rocCalc(20)

	// RSI
	_ = r.Register(FeatureDef{
		ID:          "rsi_14",
		Name:        "RSI 14",
		Category:    CategoryMomentum,
		WarmupBars:  15,
		Unit:        "percent",
		Description: "Wilder's Relative Strength Index over 14 periods",
		Compute: func(bars []Bar) []*float64 {
			res, err := technical.CalculateRSI(ExtractClose(bars), 14)
			if err != nil {
				return make([]*float64, len(bars))
			}
			return res
		},
	})

	// Stochastic
	_ = r.Register(FeatureDef{
		ID:          "stoch_k_14_3",
		Name:        "Stochastic %K (14, 3)",
		Category:    CategoryMomentum,
		WarmupBars:  16,
		Unit:        "percent",
		Description: "Stochastic %K with 14-period lookback and 3-period smoothing",
		Compute: func(bars []Bar) []*float64 {
			k, _ := CalculateStochastic(bars, 14, 3, 3)
			return k
		},
	})
	_ = r.Register(FeatureDef{
		ID:          "stoch_d_14_3",
		Name:        "Stochastic %D (14, 3)",
		Category:    CategoryMomentum,
		WarmupBars:  19,
		Unit:        "percent",
		Description: "Stochastic %D signal line (3-period SMA of %K)",
		Compute: func(bars []Bar) []*float64 {
			_, d := CalculateStochastic(bars, 14, 3, 3)
			return d
		},
	})

	// CCI
	_ = r.Register(FeatureDef{
		ID:          "cci_20",
		Name:        "CCI 20",
		Category:    CategoryMomentum,
		WarmupBars:  20,
		Unit:        "ratio",
		Description: "Commodity Channel Index over 20 periods",
		Compute: func(bars []Bar) []*float64 {
			return CalculateCCI(bars, 20)
		},
	})

	// Williams %R
	_ = r.Register(FeatureDef{
		ID:          "williams_r_14",
		Name:        "Williams %R 14",
		Category:    CategoryMomentum,
		WarmupBars:  14,
		Unit:        "percent",
		Description: "Williams Percent Range over 14 periods",
		Compute: func(bars []Bar) []*float64 {
			return CalculateWilliamsR(bars, 14)
		},
	})

	// 3. Volatility
	// ATR
	_ = r.Register(FeatureDef{
		ID:          "atr_14",
		Name:        "ATR 14",
		Category:    CategoryVolatility,
		WarmupBars:  15,
		Unit:        "price",
		Description: "Average True Range over 14 periods",
		Compute: func(bars []Bar) []*float64 {
			candles := ConvertCandles(bars)
			res, err := technical.CalculateATR(candles, 14)
			if err != nil {
				return make([]*float64, len(bars))
			}
			return res
		},
	})

	// Realized Volatility
	_ = r.Register(FeatureDef{
		ID:          "realized_vol_20",
		Name:        "Realized Volatility 20",
		Category:    CategoryVolatility,
		WarmupBars:  21,
		Unit:        "percent",
		Description: "Annualized realized volatility of daily log returns over 20 periods",
		Compute: func(bars []Bar) []*float64 {
			return CalculateRealizedVolatility(ExtractClose(bars), 20)
		},
	})

	// Bollinger Bands %B & BandWidth
	_ = r.Register(FeatureDef{
		ID:          "bb_percent_b_20",
		Name:        "Bollinger %B 20",
		Category:    CategoryVolatility,
		WarmupBars:  20,
		Unit:        "ratio",
		Description: "Bollinger %B: position of close relative to 20-period 2-std bands",
		Compute: func(bars []Bar) []*float64 {
			bbs, err := technical.CalculateBollingerBands(ExtractClose(bars), 20, 2.0)
			out := make([]*float64, len(bars))
			if err != nil {
				return out
			}
			for i, bb := range bbs {
				if bb != nil {
					out[i] = bb.PercentB
				}
			}
			return out
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "bb_bandwidth_20",
		Name:        "Bollinger Bandwidth 20",
		Category:    CategoryVolatility,
		WarmupBars:  20,
		Unit:        "percent",
		Description: "Bollinger Bandwidth: (Upper - Lower) / Middle * 100",
		Compute: func(bars []Bar) []*float64 {
			bbs, err := technical.CalculateBollingerBands(ExtractClose(bars), 20, 2.0)
			out := make([]*float64, len(bars))
			if err != nil {
				return out
			}
			for i, bb := range bbs {
				if bb != nil {
					out[i] = bb.BandWidth
				}
			}
			return out
		},
	})

	// 4. Volume & Liquidity
	_ = r.Register(FeatureDef{
		ID:          "vol_sma_20",
		Name:        "Volume SMA 20",
		Category:    CategoryVolume,
		WarmupBars:  20,
		Unit:        "volume",
		Description: "20-period Simple Moving Average of daily volume",
		Compute: func(bars []Bar) []*float64 {
			return CalculateVolumeSMA(bars, 20)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "vol_ratio_20",
		Name:        "Volume Ratio 20",
		Category:    CategoryVolume,
		WarmupBars:  20,
		Unit:        "ratio",
		Description: "Current daily volume divided by 20-period volume SMA",
		Compute: func(bars []Bar) []*float64 {
			return CalculateVolumeRatio(bars, 20)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "vol_zscore_20",
		Name:        "Volume Z-Score 20",
		Category:    CategoryVolume,
		WarmupBars:  20,
		Unit:        "zscore",
		Description: "Normalized volume z-score over 20 periods",
		Compute: func(bars []Bar) []*float64 {
			return CalculateVolumeZScore(bars, 20)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "obv",
		Name:        "On-Balance Volume",
		Category:    CategoryVolume,
		WarmupBars:  1,
		Unit:        "volume",
		Description: "Cumulative On-Balance Volume",
		Compute: func(bars []Bar) []*float64 {
			return CalculateOBV(bars)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "turnover_ratio",
		Name:        "Turnover Ratio",
		Category:    CategoryVolume,
		WarmupBars:  1,
		Unit:        "percent",
		Description: "Daily share turnover ratio (Volume / Total Company Shares * 100)",
		Compute: func(bars []Bar) []*float64 {
			return CalculateTurnoverRatio(bars)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "amihud_20",
		Name:        "Amihud Illiquidity 20",
		Category:    CategoryVolume,
		WarmupBars:  21,
		Unit:        "ratio",
		Description: "Amihud illiquidity measure (|Return| / Value) smoothed over 20 days",
		Compute: func(bars []Bar) []*float64 {
			return CalculateAmihudIlliquidity(bars, 20)
		},
	})

	// 5. Money Flow & Tehran Market Specifics
	_ = r.Register(FeatureDef{
		ID:          "net_individual_volume",
		Name:        "Net Individual Volume",
		Category:    CategoryMoneyFlow,
		WarmupBars:  1,
		Unit:        "volume",
		Description: "Net individual trade volume (IndividualBuyVol - IndividualSellVol)",
		Compute: func(bars []Bar) []*float64 {
			return CalculateNetIndividualVolume(bars)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "net_individual_value",
		Name:        "Net Individual Value",
		Category:    CategoryMoneyFlow,
		WarmupBars:  1,
		Unit:        "price",
		Description: "Net individual trade value (Net individual volume * Close price)",
		Compute: func(bars []Bar) []*float64 {
			return CalculateNetIndividualValue(bars)
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "buyer_power_ratio",
		Name:        "Buyer Power Ratio",
		Category:    CategoryMoneyFlow,
		WarmupBars:  1,
		Unit:        "ratio",
		Description: "Individual buyer power ratio: (Individual Buy Per Capita) / (Individual Sell Per Capita)",
		Compute: func(bars []Bar) []*float64 {
			return CalculateBuyerPowerRatio(bars)
		},
	})

	return r
}

var dynamicParamRegex = regexp.MustCompile(`^(sma|ema|wma|roc|atr|vol_sma|vol_ratio|vol_zscore|realized_vol)_(\d+)$`)

// ResolveOrGenerate attempts to lookup a feature, and if missing, dynamically instantiates
// standard parameterized features (e.g. sma_30, ema_100, roc_5).
func (r *Registry) ResolveOrGenerate(id string) (FeatureDef, bool) {
	if def, ok := r.Get(id); ok {
		return def, true
	}

	matches := dynamicParamRegex.FindStringSubmatch(id)
	if len(matches) != 3 {
		return FeatureDef{}, false
	}

	prefix := matches[1]
	period, err := strconv.Atoi(matches[2])
	if err != nil || period <= 0 || period > 500 {
		return FeatureDef{}, false
	}

	var def FeatureDef
	switch prefix {
	case "sma":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("SMA %d", period),
			Category:    CategoryTrend,
			WarmupBars:  period,
			Unit:        "price",
			Description: fmt.Sprintf("Dynamically generated SMA %d", period),
			Compute: func(bars []Bar) []*float64 {
				res, _ := technical.CalculateSMA(ExtractClose(bars), period)
				return res
			},
		}
	case "ema":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("EMA %d", period),
			Category:    CategoryTrend,
			WarmupBars:  period,
			Unit:        "price",
			Description: fmt.Sprintf("Dynamically generated EMA %d", period),
			Compute: func(bars []Bar) []*float64 {
				res, _ := technical.CalculateEMA(ExtractClose(bars), period)
				return res
			},
		}
	case "wma":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("WMA %d", period),
			Category:    CategoryTrend,
			WarmupBars:  period,
			Unit:        "price",
			Description: fmt.Sprintf("Dynamically generated WMA %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateWMA(ExtractClose(bars), period)
			},
		}
	case "roc":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("ROC %d", period),
			Category:    CategoryMomentum,
			WarmupBars:  period + 1,
			Unit:        "percent",
			Description: fmt.Sprintf("Dynamically generated ROC %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateROC(ExtractClose(bars), period)
			},
		}
	case "atr":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("ATR %d", period),
			Category:    CategoryVolatility,
			WarmupBars:  period + 1,
			Unit:        "price",
			Description: fmt.Sprintf("Dynamically generated ATR %d", period),
			Compute: func(bars []Bar) []*float64 {
				candles := ConvertCandles(bars)
				res, _ := technical.CalculateATR(candles, period)
				return res
			},
		}
	case "vol_sma":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("Volume SMA %d", period),
			Category:    CategoryVolume,
			WarmupBars:  period,
			Unit:        "volume",
			Description: fmt.Sprintf("Dynamically generated Volume SMA %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateVolumeSMA(bars, period)
			},
		}
	case "vol_ratio":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("Volume Ratio %d", period),
			Category:    CategoryVolume,
			WarmupBars:  period,
			Unit:        "ratio",
			Description: fmt.Sprintf("Dynamically generated Volume Ratio %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateVolumeRatio(bars, period)
			},
		}
	case "vol_zscore":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("Volume Z-Score %d", period),
			Category:    CategoryVolume,
			WarmupBars:  period,
			Unit:        "zscore",
			Description: fmt.Sprintf("Dynamically generated Volume Z-Score %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateVolumeZScore(bars, period)
			},
		}
	case "realized_vol":
		def = FeatureDef{
			ID:          id,
			Name:        fmt.Sprintf("Realized Volatility %d", period),
			Category:    CategoryVolatility,
			WarmupBars:  period + 1,
			Unit:        "percent",
			Description: fmt.Sprintf("Dynamically generated Realized Volatility %d", period),
			Compute: func(bars []Bar) []*float64 {
				return CalculateRealizedVolatility(ExtractClose(bars), period)
			},
		}
	default:
		return FeatureDef{}, false
	}

	_ = r.Register(def)
	return def, true
}
