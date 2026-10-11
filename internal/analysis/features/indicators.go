package features

import (
	"math"

	"mcp-market/internal/analysis/technical"
)

// ExtractClose extracts close prices from bars.
func ExtractClose(bars []Bar) []float64 {
	prices := make([]float64, len(bars))
	for i, b := range bars {
		prices[i] = b.Close
	}
	return prices
}

// ConvertCandles converts internal features.Bar slice to technical.Candle slice.
func ConvertCandles(bars []Bar) []technical.Candle {
	candles := make([]technical.Candle, len(bars))
	for i, b := range bars {
		candles[i] = technical.Candle{
			Date:           b.Date,
			DateShamsi:     b.DateShamsi,
			Time:           b.Time,
			Open:           b.Open,
			High:           b.High,
			Low:            b.Low,
			Close:          b.Close,
			LastTrade:      b.LastTrade,
			YesterdayPrice: b.YesterdayPrice,
			Volume:         b.Volume,
			Value:          b.Value,
		}
	}
	return candles
}

// CalculateWMA computes Weighted Moving Average over period n.
// WMA = sum(i * P_i) / (n * (n + 1) / 2) for i from 1 to n.
func CalculateWMA(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) < n {
		return out
	}

	denom := float64(n * (n + 1) / 2)
	for i := n - 1; i < len(prices); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			weight := float64(j + 1)
			val := prices[i-n+1+j]
			sum += weight * val
		}
		wma := sum / denom
		out[i] = &wma
	}
	return out
}

// CalculateLinearRegressionSlope computes linear regression slope of price over period n.
// x = 1..n, y = prices.
func CalculateLinearRegressionSlope(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n < 2 || len(prices) < n {
		return out
	}

	// Precompute x stats
	// sum_x = n*(n+1)/2, mean_x = (n+1)/2
	fn := float64(n)
	meanX := (fn + 1.0) / 2.0
	var ssX float64
	for i := 1; i <= n; i++ {
		dx := float64(i) - meanX
		ssX += dx * dx
	}

	for i := n - 1; i < len(prices); i++ {
		var sumY float64
		for j := 0; j < n; j++ {
			sumY += prices[i-n+1+j]
		}
		meanY := sumY / fn

		var covXY float64
		for j := 0; j < n; j++ {
			dx := float64(j+1) - meanX
			dy := prices[i-n+1+j] - meanY
			covXY += dx * dy
		}

		if ssX > 0 {
			slope := covXY / ssX
			out[i] = &slope
		}
	}
	return out
}

// CalculateROC computes Rate of Change: ((Close_t - Close_{t-n}) / Close_{t-n}) * 100.
func CalculateROC(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) <= n {
		return out
	}

	for i := n; i < len(prices); i++ {
		past := prices[i-n]
		if past <= 0 || math.IsNaN(past) {
			continue
		}
		roc := ((prices[i] - past) / past) * 100.0
		out[i] = &roc
	}
	return out
}

// CalculateStochastic computes Stochastic %K (smoothed with smoothK) and %D (smoothed with smoothD).
func CalculateStochastic(bars []Bar, kPeriod, smoothK, smoothD int) (k []*float64, d []*float64) {
	n := len(bars)
	k = make([]*float64, n)
	d = make([]*float64, n)
	if kPeriod <= 0 || smoothK <= 0 || smoothD <= 0 || n < kPeriod {
		return k, d
	}

	rawK := make([]*float64, n)
	for i := kPeriod - 1; i < n; i++ {
		highestHigh := bars[i].High
		lowestLow := bars[i].Low
		for j := 0; j < kPeriod; j++ {
			b := bars[i-j]
			if b.High > highestHigh {
				highestHigh = b.High
			}
			if b.Low < lowestLow {
				lowestLow = b.Low
			}
		}

		spread := highestHigh - lowestLow
		if spread > 1e-12 {
			val := ((bars[i].Close - lowestLow) / spread) * 100.0
			rawK[i] = &val
		} else {
			half := 50.0
			rawK[i] = &half
		}
	}

	// Smooth rawK with smoothK SMA to get %K
	k = rollingMeanOfPointers(rawK, smoothK)
	// Smooth %K with smoothD SMA to get %D
	d = rollingMeanOfPointers(k, smoothD)
	return k, d
}

// CalculateCCI computes Commodity Channel Index over period n.
// TP = (High + Low + Close) / 3
// CCI = (TP - SMA(TP, n)) / (0.015 * MeanDeviation)
func CalculateCCI(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	tp := make([]float64, len(bars))
	for i, b := range bars {
		tp[i] = (b.High + b.Low + b.Close) / 3.0
	}

	fn := float64(n)
	for i := n - 1; i < len(bars); i++ {
		var sumTP float64
		for j := 0; j < n; j++ {
			sumTP += tp[i-j]
		}
		smaTP := sumTP / fn

		var sumDev float64
		for j := 0; j < n; j++ {
			sumDev += math.Abs(tp[i-j] - smaTP)
		}
		meanDev := sumDev / fn

		if meanDev > 1e-12 {
			cci := (tp[i] - smaTP) / (0.015 * meanDev)
			out[i] = &cci
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateWilliamsR computes Williams %R over period n: ((HighestHigh - Close) / (HighestHigh - LowestLow)) * -100.
func CalculateWilliamsR(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	for i := n - 1; i < len(bars); i++ {
		highestHigh := bars[i].High
		lowestLow := bars[i].Low
		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.High > highestHigh {
				highestHigh = b.High
			}
			if b.Low < lowestLow {
				lowestLow = b.Low
			}
		}

		spread := highestHigh - lowestLow
		if spread > 1e-12 {
			wr := ((highestHigh - bars[i].Close) / spread) * -100.0
			out[i] = &wr
		} else {
			neg50 := -50.0
			out[i] = &neg50
		}
	}
	return out
}

// CalculateRealizedVolatility computes rolling annualized standard deviation of log returns over period n.
// Annualized with sqrt(252).
func CalculateRealizedVolatility(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n < 2 || len(prices) <= n {
		return out
	}

	logReturns := make([]float64, len(prices))
	for i := 1; i < len(prices); i++ {
		if prices[i] > 0 && prices[i-1] > 0 {
			logReturns[i] = math.Log(prices[i] / prices[i-1])
		}
	}

	fn := float64(n)
	annualFactor := math.Sqrt(252.0)

	for i := n; i < len(prices); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += logReturns[i-j]
		}
		mean := sum / fn

		var sumSq float64
		for j := 0; j < n; j++ {
			d := logReturns[i-j] - mean
			sumSq += d * d
		}

		std := math.Sqrt(sumSq / (fn - 1.0))
		vol := std * annualFactor * 100.0 // Percentage
		out[i] = &vol
	}
	return out
}

// CalculateVolumeSMA computes simple moving average of trading volume.
func CalculateVolumeSMA(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	var sum float64
	for i := 0; i < n; i++ {
		sum += float64(bars[i].Volume)
	}
	first := sum / float64(n)
	out[n-1] = &first

	for i := n; i < len(bars); i++ {
		sum += float64(bars[i].Volume) - float64(bars[i-n].Volume)
		val := sum / float64(n)
		out[i] = &val
	}
	return out
}

// CalculateVolumeRatio computes Volume / VolumeSMA(n).
func CalculateVolumeRatio(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	sma := CalculateVolumeSMA(bars, n)
	for i := range bars {
		if sma[i] != nil && *sma[i] > 0 {
			ratio := float64(bars[i].Volume) / *sma[i]
			out[i] = &ratio
		}
	}
	return out
}

// CalculateVolumeZScore computes (Volume - Mean(Volume, n)) / StdDev(Volume, n).
func CalculateVolumeZScore(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n < 2 || len(bars) < n {
		return out
	}

	fn := float64(n)
	for i := n - 1; i < len(bars); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += float64(bars[i-j].Volume)
		}
		mean := sum / fn

		var sumSq float64
		for j := 0; j < n; j++ {
			diff := float64(bars[i-j].Volume) - mean
			sumSq += diff * diff
		}
		stdDev := math.Sqrt(sumSq / fn)
		if stdDev > 1e-6 {
			z := (float64(bars[i].Volume) - mean) / stdDev
			out[i] = &z
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateOBV computes cumulative On-Balance Volume.
func CalculateOBV(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	if len(bars) == 0 {
		return out
	}

	current := 0.0
	out[0] = &current

	for i := 1; i < len(bars); i++ {
		vol := float64(bars[i].Volume)
		if bars[i].Close > bars[i-1].Close {
			current += vol
		} else if bars[i].Close < bars[i-1].Close {
			current -= vol
		}
		val := current
		out[i] = &val
	}
	return out
}

// CalculateTurnoverRatio computes Volume / SharesCount (or Value / (SharesCount * Close)).
func CalculateTurnoverRatio(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	for i, b := range bars {
		if b.SharesCount > 0 {
			ratio := (float64(b.Volume) / float64(b.SharesCount)) * 100.0 // in percent
			out[i] = &ratio
		}
	}
	return out
}

// CalculateAmihudIlliquidity computes rolling average of (|Return| / Value) * 1e6 over period n.
func CalculateAmihudIlliquidity(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	dailyAmihud := make([]*float64, len(bars))
	for i := 1; i < len(bars); i++ {
		if bars[i].Value > 0 && bars[i-1].Close > 0 {
			ret := math.Abs((bars[i].Close - bars[i-1].Close) / bars[i-1].Close)
			am := (ret / bars[i].Value) * 1e9 // scale to readable factor
			dailyAmihud[i] = &am
		}
	}

	return rollingMeanOfPointers(dailyAmihud, n)
}

// CalculateNetIndividualVolume computes IndividualBuyVol - IndividualSellVol.
func CalculateNetIndividualVolume(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	for i, b := range bars {
		if b.IndividualBuyVol > 0 || b.IndividualSellVol > 0 {
			val := float64(b.IndividualBuyVol - b.IndividualSellVol)
			out[i] = &val
		}
	}
	return out
}

// CalculateNetIndividualValue computes (IndividualBuyVol - IndividualSellVol) * Close.
func CalculateNetIndividualValue(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	for i, b := range bars {
		if b.IndividualBuyVol > 0 || b.IndividualSellVol > 0 {
			netVol := float64(b.IndividualBuyVol - b.IndividualSellVol)
			val := netVol * b.Close
			out[i] = &val
		}
	}
	return out
}

// CalculateBuyerPowerRatio computes individual buyer power ratio:
// (IndividualBuyVol / IndividualBuyCount) / (IndividualSellVol / IndividualSellCount).
func CalculateBuyerPowerRatio(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	for i, b := range bars {
		if b.IndividualBuyCount > 0 && b.IndividualSellCount > 0 && b.IndividualSellVol > 0 {
			perCapitaBuy := float64(b.IndividualBuyVol) / float64(b.IndividualBuyCount)
			perCapitaSell := float64(b.IndividualSellVol) / float64(b.IndividualSellCount)
			if perCapitaSell > 1e-6 {
				power := perCapitaBuy / perCapitaSell
				out[i] = &power
			}
		}
	}
	return out
}

func rollingMeanOfPointers(input []*float64, window int) []*float64 {
	out := make([]*float64, len(input))
	if window <= 0 || len(input) < window {
		return out
	}

	for i := window - 1; i < len(input); i++ {
		var sum float64
		hasNil := false
		for j := 0; j < window; j++ {
			ptr := input[i-j]
			if ptr == nil {
				hasNil = true
				break
			}
			sum += *ptr
		}
		if !hasNil {
			mean := sum / float64(window)
			out[i] = &mean
		}
	}
	return out
}
