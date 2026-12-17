package backtest

import (
	"math"
	"sort"
)

// SMACrossoverStrategy generates signals on moving average crosses.
type SMACrossoverStrategy struct{}

func (s *SMACrossoverStrategy) ID() string   { return "sma_crossover" }
func (s *SMACrossoverStrategy) Name() string { return "تقاطع میانگین‌های متحرک (SMA Crossover)" }

func (s *SMACrossoverStrategy) GenerateSignals(
	currentDate string,
	history map[string][]DailyBar,
	positions map[string]Position,
	params map[string]float64,
) []Signal {
	fastPeriod := 10
	slowPeriod := 30
	if p, ok := params["fast_period"]; ok && p > 1 {
		fastPeriod = int(p)
	}
	if p, ok := params["slow_period"]; ok && p > float64(fastPeriod) {
		slowPeriod = int(p)
	}

	var signals []Signal

	for _, sym := range sortedHistorySymbols(history) {
		barList := history[sym]
		if len(barList) < slowPeriod+1 {
			continue
		}

		// Calculate SMA today (barList[n-1]) and yesterday (barList[n-2])
		n := len(barList)
		fastToday := calculateSMA(barList[n-fastPeriod:n])
		slowToday := calculateSMA(barList[n-slowPeriod:n])
		fastYest := calculateSMA(barList[n-fastPeriod-1 : n-1])
		slowYest := calculateSMA(barList[n-slowPeriod-1 : n-1])

		_, isHeld := positions[sym]

		// Bullish cross: Fast crossed above Slow
		if fastYest <= slowYest && fastToday > slowToday && !isHeld {
			signals = append(signals, Signal{
				Symbol: sym,
				Side:   TradeSideBuy,
				Reason: "تقاطع صعودی میانگین متحرک سریع از روی کند",
			})
		} else if fastYest >= slowYest && fastToday < slowToday && isHeld {
			// Bearish cross: Fast crossed below Slow
			signals = append(signals, Signal{
				Symbol: sym,
				Side:   TradeSideSell,
				Reason: "تقاطع نزولی میانگین متحرک سریع به زیر کند",
			})
		}
	}

	return signals
}

// RSIReversalStrategy generates signals on RSI oversold/overbought reversals.
type RSIReversalStrategy struct{}

func (s *RSIReversalStrategy) ID() string   { return "rsi_reversal" }
func (s *RSIReversalStrategy) Name() string { return "استراتژی بازگشتی RSI (Oversold/Overbought)" }

func (s *RSIReversalStrategy) GenerateSignals(
	currentDate string,
	history map[string][]DailyBar,
	positions map[string]Position,
	params map[string]float64,
) []Signal {
	period := 14
	oversold := 30.0
	overbought := 70.0

	if p, ok := params["rsi_period"]; ok && p > 2 {
		period = int(p)
	}
	if p, ok := params["oversold"]; ok {
		oversold = p
	}
	if p, ok := params["overbought"]; ok {
		overbought = p
	}

	var signals []Signal

	for _, sym := range sortedHistorySymbols(history) {
		barList := history[sym]
		if len(barList) < period+2 {
			continue
		}

		rsiToday := calculateRSI(barList, period)
		rsiYest := calculateRSI(barList[:len(barList)-1], period)

		_, isHeld := positions[sym]

		// Cross above oversold threshold (Buy)
		if rsiYest <= oversold && rsiToday > oversold && !isHeld {
			signals = append(signals, Signal{
				Symbol: sym,
				Side:   TradeSideBuy,
				Reason: "خروج شاخص RSI از ناحیه اشباع فروش به سمت بالا",
			})
		} else if rsiToday >= overbought && isHeld {
			// In overbought zone (Sell)
			signals = append(signals, Signal{
				Symbol: sym,
				Side:   TradeSideSell,
				Reason: "ورود شاخص RSI به محدوده اشباع خرید",
			})
		}
	}

	return signals
}

// BuyerPowerMomentumStrategy generates signals based on institutional/individual buyer power.
type BuyerPowerMomentumStrategy struct{}

func (s *BuyerPowerMomentumStrategy) ID() string   { return "buyer_power_momentum" }
func (s *BuyerPowerMomentumStrategy) Name() string { return "سرانه قدرت خریدار حقیقی و مومنتوم حجم" }

func (s *BuyerPowerMomentumStrategy) GenerateSignals(
	currentDate string,
	history map[string][]DailyBar,
	positions map[string]Position,
	params map[string]float64,
) []Signal {
	minRatio := 1.25
	exitRatio := 0.85
	if p, ok := params["min_buyer_power"]; ok {
		minRatio = p
	}
	if p, ok := params["exit_buyer_power"]; ok {
		exitRatio = p
	}

	var signals []Signal

	for _, sym := range sortedHistorySymbols(history) {
		barList := history[sym]
		if len(barList) < 5 {
			continue
		}
		latestBar := barList[len(barList)-1]
		ratio := 1.0
		if val, exists := latestBar.CustomMetrics["buyer_power_ratio"]; exists {
			ratio = val
		}

		pos, isHeld := positions[sym]

		if !isHeld {
			// Buy signal if buyer power > threshold and close > prevClose
			if ratio >= minRatio && latestBar.Close > latestBar.PrevClose {
				signals = append(signals, Signal{
					Symbol: sym,
					Side:   TradeSideBuy,
					Reason: "قدرت سرانه خریدار حقیقی همراه با رشد قیمت",
				})
			}
		} else {
			// Sell signal if buyer power drops below exit threshold or stop loss triggered (-5%)
			stopLossPct := 5.0
			if p, ok := params["stop_loss_pct"]; ok {
				stopLossPct = p
			}
			lossPct := ((latestBar.Close - pos.AverageEntryPrice) / pos.AverageEntryPrice) * 100.0

			if ratio < exitRatio {
				signals = append(signals, Signal{
					Symbol: sym,
					Side:   TradeSideSell,
					Reason: "افت شدید سرانه قدرت خریدار حقیقی و تضعیف تقاضا",
				})
			} else if lossPct <= -stopLossPct {
				signals = append(signals, Signal{
					Symbol: sym,
					Side:   TradeSideSell,
					Reason: "فعال‌سازی حد ضرر سیستماتیک",
				})
			}
		}
	}

	return signals
}

// Helper calculation functions
func sortedHistorySymbols(history map[string][]DailyBar) []string {
	syms := make([]string, 0, len(history))
	for sym := range history {
		syms = append(syms, sym)
	}
	sort.Strings(syms)
	return syms
}

func calculateSMA(bars []DailyBar) float64 {
	if len(bars) == 0 {
		return 0
	}
	sum := 0.0
	for _, b := range bars {
		sum += b.Close
	}
	return sum / float64(len(bars))
}

func calculateRSI(bars []DailyBar, period int) float64 {
	if len(bars) < period+1 {
		return 50.0
	}

	var gains, losses float64
	for i := len(bars) - period; i < len(bars); i++ {
		change := bars[i].Close - bars[i-1].Close
		if change > 0 {
			gains += change
		} else {
			losses += math.Abs(change)
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	if avgLoss == 0 {
		return 100.0
	}
	rs := avgGain / avgLoss
	return 100.0 - (100.0 / (1.0 + rs))
}

// GetAvailableStrategies returns metadata on all deterministic built-in strategies.
func GetAvailableStrategies() []struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	DefaultParams map[string]float64  `json:"default_params"`
} {
	return []struct {
		ID          string                 `json:"id"`
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		DefaultParams map[string]float64  `json:"default_params"`
	}{
		{
			ID:          "sma_crossover",
			Name:        "تقاطع میانگین‌های متحرک (SMA Crossover)",
			Description: "تولید سیگنال ورود با تقاطع صعودی SMA سریع (۱۰ روزه) از روی کند (۳۰ روزه) و خروج با تقاطع معکوس",
			DefaultParams: map[string]float64{
				"fast_period": 10,
				"slow_period": 30,
			},
		},
		{
			ID:          "rsi_reversal",
			Name:        "استراتژی بازگشتی RSI (Oversold/Overbought)",
			Description: "ورود در بازگشت از اشباع فروش (RSI < 30) و خروج در اشباع خرید (RSI > 70)",
			DefaultParams: map[string]float64{
				"rsi_period": 14,
				"oversold":   30,
				"overbought": 70,
			},
		},
		{
			ID:          "buyer_power_momentum",
			Name:        "سرانه قدرت خریدار حقیقی و مومنتوم حجم",
			Description: "ورود با سرانه خرید حقیقی بالای ۱.۲۵ و بازده مثبت، خروج با تضعیف سرانه به زیر ۰.۸۵ یا حد ضرر ۵٪",
			DefaultParams: map[string]float64{
				"min_buyer_power":  1.25,
				"exit_buyer_power": 0.85,
				"stop_loss_pct":    5.0,
			},
		},
	}
}

// ResolveStrategy instantiates a strategy instance by ID.
func ResolveStrategy(id string) Strategy {
	switch id {
	case "rsi_reversal":
		return &RSIReversalStrategy{}
	case "buyer_power_momentum":
		return &BuyerPowerMomentumStrategy{}
	case "sma_crossover":
		fallthrough
	default:
		return &SMACrossoverStrategy{}
	}
}
