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

	// 6. Advanced Trend (Stage 2 & 4)
	_ = r.Register(FeatureDef{
		ID: "dema_20", Name: "DEMA 20", Category: CategoryTrend, WarmupBars: 39, Unit: "price",
		Description: "Double Exponential Moving Average 20",
		Compute:     func(bars []Bar) []*float64 { return CalculateDEMA(ExtractClose(bars), 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "tema_20", Name: "TEMA 20", Category: CategoryTrend, WarmupBars: 58, Unit: "price",
		Description: "Triple Exponential Moving Average 20",
		Compute:     func(bars []Bar) []*float64 { return CalculateTEMA(ExtractClose(bars), 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "hma_20", Name: "HMA 20", Category: CategoryTrend, WarmupBars: 23, Unit: "price",
		Description: "Hull Moving Average 20",
		Compute:     func(bars []Bar) []*float64 { return CalculateHMA(ExtractClose(bars), 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "kama_20", Name: "KAMA 20", Category: CategoryTrend, WarmupBars: 20, Unit: "price",
		Description: "Kaufman's Adaptive Moving Average (20, 2, 30)",
		Compute:     func(bars []Bar) []*float64 { return CalculateKAMA(ExtractClose(bars), 20, 2, 30) },
	})
	_ = r.Register(FeatureDef{
		ID: "donchian_mid_20", Name: "Donchian Mid 20", Category: CategoryTrend, WarmupBars: 20, Unit: "price",
		Description: "Donchian Channel Middle Band 20",
		Compute:     func(bars []Bar) []*float64 { _, _, mid := CalculateDonchian(bars, 20); return mid },
	})
	_ = r.Register(FeatureDef{
		ID: "keltner_mid_20", Name: "Keltner Mid 20", Category: CategoryTrend, WarmupBars: 21, Unit: "price",
		Description: "Keltner Channel Middle Band 20",
		Compute:     func(bars []Bar) []*float64 { _, _, mid := CalculateKeltner(bars, 20, 2.0); return mid },
	})
	_ = r.Register(FeatureDef{
		ID: "ichimoku_tenkan", Name: "Ichimoku Tenkan", Category: CategoryCautionary, WarmupBars: 9, Unit: "price",
		Description: "Ichimoku Tenkan-sen (9 periods) without future shift",
		Compute:     func(bars []Bar) []*float64 { t, _, _, _ := CalculateIchimokuNoLeak(bars); return t },
	})
	_ = r.Register(FeatureDef{
		ID: "ichimoku_kijun", Name: "Ichimoku Kijun", Category: CategoryCautionary, WarmupBars: 26, Unit: "price",
		Description: "Ichimoku Kijun-sen (26 periods) without future shift",
		Compute:     func(bars []Bar) []*float64 { _, k, _, _ := CalculateIchimokuNoLeak(bars); return k },
	})
	_ = r.Register(FeatureDef{
		ID: "ichimoku_span_a", Name: "Ichimoku Span A (No Leak)", Category: CategoryCautionary, WarmupBars: 26, Unit: "price",
		Description: "Ichimoku Senkou Span A point-in-time without future shift",
		Compute:     func(bars []Bar) []*float64 { _, _, sa, _ := CalculateIchimokuNoLeak(bars); return sa },
	})
	_ = r.Register(FeatureDef{
		ID: "supertrend_10_3", Name: "Supertrend (10, 3)", Category: CategoryCautionary, WarmupBars: 11, Unit: "price",
		Description: "Supertrend stop line (10 period ATR, multiplier 3.0)",
		Compute:     func(bars []Bar) []*float64 { st, _ := CalculateSupertrend(bars, 10, 3.0); return st },
	})
	_ = r.Register(FeatureDef{
		ID: "supertrend_dir_10_3", Name: "Supertrend Direction (10, 3)", Category: CategoryCautionary, WarmupBars: 11, Unit: "ratio",
		Description: "Supertrend direction: +1 bullish, -1 bearish",
		Compute:     func(bars []Bar) []*float64 { _, dir := CalculateSupertrend(bars, 10, 3.0); return dir },
	})
	_ = r.Register(FeatureDef{
		ID: "parabolic_sar", Name: "Parabolic SAR", Category: CategoryCautionary, WarmupBars: 2, Unit: "price",
		Description: "Parabolic SAR (step 0.02, max 0.20)",
		Compute:     func(bars []Bar) []*float64 { return CalculateParabolicSAR(bars, 0.02, 0.20) },
	})

	// 7. Advanced Momentum & Risk (Stage 2)
	_ = r.Register(FeatureDef{
		ID: "adx_14", Name: "ADX 14", Category: CategoryMomentum, WarmupBars: 28, Unit: "ratio",
		Description: "Average Directional Index 14",
		Compute:     func(bars []Bar) []*float64 { adx, _, _ := CalculateADX(bars, 14); return adx },
	})
	_ = r.Register(FeatureDef{
		ID: "plus_di_14", Name: "Plus DI 14", Category: CategoryMomentum, WarmupBars: 14, Unit: "ratio",
		Description: "Positive Directional Indicator 14",
		Compute:     func(bars []Bar) []*float64 { _, pDI, _ := CalculateADX(bars, 14); return pDI },
	})
	_ = r.Register(FeatureDef{
		ID: "minus_di_14", Name: "Minus DI 14", Category: CategoryMomentum, WarmupBars: 14, Unit: "ratio",
		Description: "Negative Directional Indicator 14",
		Compute:     func(bars []Bar) []*float64 { _, _, mDI := CalculateADX(bars, 14); return mDI },
	})
	_ = r.Register(FeatureDef{
		ID: "aroon_osc_25", Name: "Aroon Oscillator 25", Category: CategoryMomentum, WarmupBars: 25, Unit: "ratio",
		Description: "Aroon Oscillator (Aroon Up - Aroon Down) over 25 periods",
		Compute:     func(bars []Bar) []*float64 { _, _, osc := CalculateAroon(bars, 25); return osc },
	})
	_ = r.Register(FeatureDef{
		ID: "trix_15", Name: "TRIX 15", Category: CategoryMomentum, WarmupBars: 46, Unit: "percent",
		Description: "1-period rate of change of triple smoothed EMA 15",
		Compute:     func(bars []Bar) []*float64 { return CalculateTRIX(ExtractClose(bars), 15) },
	})
	_ = r.Register(FeatureDef{
		ID: "ppo_12_26", Name: "PPO (12, 26)", Category: CategoryMomentum, WarmupBars: 26, Unit: "percent",
		Description: "Percentage Price Oscillator: (EMA 12 - EMA 26) / EMA 26 * 100",
		Compute:     func(bars []Bar) []*float64 { return CalculatePPO(ExtractClose(bars), 12, 26) },
	})
	_ = r.Register(FeatureDef{
		ID: "stoch_rsi_14", Name: "StochRSI 14", Category: CategoryMomentum, WarmupBars: 29, Unit: "percent",
		Description: "Stochastic of 14-period RSI over 14 lookback",
		Compute:     func(bars []Bar) []*float64 { return CalculateStochRSI(ExtractClose(bars), 14, 14) },
	})
	_ = r.Register(FeatureDef{
		ID: "ulcer_index_14", Name: "Ulcer Index 14", Category: CategoryVolatility, WarmupBars: 14, Unit: "percent",
		Description: "Downside volatility Ulcer Index over 14 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateUlcerIndex(ExtractClose(bars), 14) },
	})
	_ = r.Register(FeatureDef{
		ID: "rolling_mdd_20", Name: "Rolling MDD 20", Category: CategoryVolatility, WarmupBars: 20, Unit: "percent",
		Description: "Rolling maximum drawdown over 20 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateRollingMaxDrawdown(ExtractClose(bars), 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "momentum_12_1", Name: "Momentum 12-1", Category: CategoryMomentum, WarmupBars: 253, Unit: "percent",
		Description: "12-month momentum with 1-month lag",
		Compute:     func(bars []Bar) []*float64 { return CalculateMomentum12_1(ExtractClose(bars)) },
	})

	// 8. Advanced Volatility & Volume (Stage 2)
	_ = r.Register(FeatureDef{
		ID: "parkinson_vol_20", Name: "Parkinson Volatility 20", Category: CategoryVolatility, WarmupBars: 20, Unit: "percent",
		Description: "High-Low Parkinson realized volatility 20",
		Compute:     func(bars []Bar) []*float64 { return CalculateParkinsonVolatility(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "garman_klass_vol_20", Name: "Garman-Klass Volatility 20", Category: CategoryVolatility, WarmupBars: 20, Unit: "percent",
		Description: "OHLC Garman-Klass realized volatility 20",
		Compute:     func(bars []Bar) []*float64 { return CalculateGarmanKlassVolatility(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "censored_vol_60", Name: "Censored Volatility 60", Category: CategoryVolatility, WarmupBars: 61, Unit: "percent",
		Description: "Annualized 60-bar daily volatility (%) from a Tobit MLE that treats closes locked at the dynamic daily band (3% until 2026-12-21, 5% from 2026-12-22 for stocks) as censored returns",
		Compute:     func(bars []Bar) []*float64 { return CalculateCensoredVolatility(bars, 60) },
	})
	_ = r.Register(FeatureDef{
		ID: "cmf_20", Name: "Chaikin Money Flow 20", Category: CategoryVolume, WarmupBars: 20, Unit: "ratio",
		Description: "Chaikin Money Flow over 20 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateCMF(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "mfi_14", Name: "MFI 14", Category: CategoryVolume, WarmupBars: 15, Unit: "percent",
		Description: "Money Flow Index over 14 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateMFI(bars, 14) },
	})
	_ = r.Register(FeatureDef{
		ID: "rolling_vwap_20", Name: "Rolling VWAP 20", Category: CategoryVolume, WarmupBars: 20, Unit: "price",
		Description: "20-session rolling Volume-Weighted Average Price (Value/Volume, falling back to Typical Price * Volume)",
		Compute:     func(bars []Bar) []*float64 { return CalculateRollingVWAP(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "ad_line", Name: "A/D Line", Category: CategoryVolume, WarmupBars: 1, Unit: "volume",
		Description: "Accumulation/Distribution Line",
		Compute:     func(bars []Bar) []*float64 { return CalculateADLine(bars) },
	})
	_ = r.Register(FeatureDef{
		ID: "force_index_13", Name: "Force Index 13", Category: CategoryVolume, WarmupBars: 13, Unit: "volume",
		Description: "Force Index smoothed with 13-period EMA",
		Compute:     func(bars []Bar) []*float64 { return CalculateForceIndex(bars, 13) },
	})

	// 9. Statistical & Iran Market (Stage 3 & 5)
	_ = r.Register(FeatureDef{
		ID: "last_to_close_spread", Name: "Last to Close Spread", Category: CategoryStatistical, WarmupBars: 1, Unit: "percent",
		Description: "Percentage spread between last trade price and closing price ((Last - Close) / Close * 100)",
		Compute:     func(bars []Bar) []*float64 { return CalculateLastToCloseSpread(bars) },
	})
	_ = r.Register(FeatureDef{
		ID: "return_skewness_20", Name: "Return Skewness 20", Category: CategoryStatistical, WarmupBars: 21, Unit: "ratio",
		Description: "Rolling sample skewness of returns over 20 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateReturnSkewness(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "return_kurtosis_20", Name: "Return Kurtosis 20", Category: CategoryStatistical, WarmupBars: 21, Unit: "ratio",
		Description: "Rolling sample excess kurtosis of returns over 20 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateReturnKurtosis(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "return_autocorr_20", Name: "Return Autocorrelation 20", Category: CategoryStatistical, WarmupBars: 22, Unit: "ratio",
		Description: "Rolling lag-1 return autocorrelation over 20 periods",
		Compute:     func(bars []Bar) []*float64 { return CalculateReturnAutocorr(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "limit_touch_count_20", Name: "Limit Touch Count 20", Category: CategoryStatistical, WarmupBars: 20, Unit: "count",
		Description: "Number of times stock touched its daily price band in past 20 periods (dynamic band: ±3% until 2026-12-21, ±5% from 2026-12-22 for stocks)",
		Compute:     func(bars []Bar) []*float64 { return CalculateLimitTouchCount(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "limit_lock_count_20", Name: "Limit Lock Count 20", Category: CategoryStatistical, WarmupBars: 20, Unit: "count",
		Description: "Number of sessions in past 20 periods that closed locked at the dynamic daily price band (±3% until 2026-12-21, ±5% from 2026-12-22 for stocks)",
		Compute:     func(bars []Bar) []*float64 { return CalculateLimitLockCount(bars, 20) },
	})
	_ = r.Register(FeatureDef{
		ID: "orderbook_spread_eod", Name: "OrderBook Spread (EOD)", Category: CategoryOrderBook, WarmupBars: 1, Unit: "percent",
		Description: "End-of-day orderbook best bid-ask spread (marked forward-only)",
		ForwardOnly: true,
		Compute: func(bars []Bar) []*float64 {
			// Forward-only placeholder: when real-time orderbook snapshots are collected
			out := make([]*float64, len(bars))
			return out
		},
	})

	// 10. Fundamental Features (Point-in-Time)
	RegisterFundamentalFeatures(r)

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
