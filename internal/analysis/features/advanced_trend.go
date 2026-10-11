package features

import (
	"math"

	"mcp-market/internal/analysis/technical"
)

// CalculateDEMA computes Double Exponential Moving Average: 2*EMA(n) - EMA(EMA(n)).
func CalculateDEMA(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) < n*2 {
		return out
	}

	ema1, err := technical.CalculateEMA(prices, n)
	if err != nil {
		return out
	}

	// Extract non-nil slice for ema2
	dense1 := make([]float64, 0, len(prices))
	startIdx := -1
	for i, v := range ema1 {
		if v != nil {
			if startIdx == -1 {
				startIdx = i
			}
			dense1 = append(dense1, *v)
		}
	}
	if len(dense1) < n {
		return out
	}

	ema2Dense, err := technical.CalculateEMA(dense1, n)
	if err != nil {
		return out
	}

	for i := range ema2Dense {
		origIdx := startIdx + i
		if ema2Dense[i] != nil && ema1[origIdx] != nil {
			val := 2.0**ema1[origIdx] - *ema2Dense[i]
			out[origIdx] = &val
		}
	}
	return out
}

// CalculateTEMA computes Triple Exponential Moving Average: 3*EMA1 - 3*EMA2 + EMA3.
func CalculateTEMA(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) < n*3 {
		return out
	}

	ema1, _ := technical.CalculateEMA(prices, n)
	dense1, start1 := extractDense(ema1)
	if len(dense1) < n {
		return out
	}

	ema2Dense, _ := technical.CalculateEMA(dense1, n)
	dense2, start2 := extractDense(ema2Dense)
	if len(dense2) < n {
		return out
	}

	ema3Dense, _ := technical.CalculateEMA(dense2, n)

	for i := range ema3Dense {
		origIdx := start1 + start2 + i
		if ema3Dense[i] != nil {
			e1 := ema1[origIdx]
			e2DenseIdx := start2 + i
			var e2 *float64
			if e2DenseIdx < len(ema2Dense) {
				e2 = ema2Dense[e2DenseIdx]
			}
			e3 := ema3Dense[i]
			if e1 != nil && e2 != nil && e3 != nil {
				val := 3.0**e1 - 3.0**e2 + *e3
				out[origIdx] = &val
			}
		}
	}
	return out
}

// CalculateHMA computes Hull Moving Average: WMA(2*WMA(n/2) - WMA(n), sqrt(n)).
func CalculateHMA(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n < 4 || len(prices) < n {
		return out
	}

	halfN := n / 2
	sqrtN := int(math.Round(math.Sqrt(float64(n))))
	if sqrtN < 1 {
		sqrtN = 1
	}

	wmaHalf := CalculateWMA(prices, halfN)
	wmaFull := CalculateWMA(prices, n)

	diffSeries := make([]float64, len(prices))
	validDiff := make([]bool, len(prices))

	for i := 0; i < len(prices); i++ {
		if wmaHalf[i] != nil && wmaFull[i] != nil {
			diffSeries[i] = 2.0**wmaHalf[i] - *wmaFull[i]
			validDiff[i] = true
		}
	}

	denom := float64(sqrtN * (sqrtN + 1) / 2)
	for i := n + sqrtN - 1; i < len(prices); i++ {
		allValid := true
		var sum float64
		for j := 0; j < sqrtN; j++ {
			idx := i - sqrtN + 1 + j
			if !validDiff[idx] {
				allValid = false
				break
			}
			sum += float64(j+1) * diffSeries[idx]
		}
		if allValid {
			val := sum / denom
			out[i] = &val
		}
	}
	return out
}

// CalculateKAMA computes Kaufman's Adaptive Moving Average.
func CalculateKAMA(prices []float64, n, fastP, slowP int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) <= n {
		return out
	}
	if fastP <= 0 {
		fastP = 2
	}
	if slowP <= 0 {
		slowP = 30
	}

	fastSC := 2.0 / float64(fastP+1)
	slowSC := 2.0 / float64(slowP+1)

	currentKAMA := prices[n-1]
	initKAMA := currentKAMA
	out[n-1] = &initKAMA

	for i := n; i < len(prices); i++ {
		change := math.Abs(prices[i] - prices[i-n])
		var volatility float64
		for j := 0; j < n; j++ {
			volatility += math.Abs(prices[i-j] - prices[i-j-1])
		}

		var er float64
		if volatility > 1e-12 {
			er = change / volatility
		}

		sc := er*(fastSC-slowSC) + slowSC
		sc = sc * sc // smooth constant squared

		currentKAMA = currentKAMA + sc*(prices[i]-currentKAMA)
		val := currentKAMA
		out[i] = &val
	}
	return out
}

// CalculateDonchian computes Donchian Channels (Upper, Lower, Middle) over period n.
func CalculateDonchian(bars []Bar, n int) (upper, lower, mid []*float64) {
	upper = make([]*float64, len(bars))
	lower = make([]*float64, len(bars))
	mid = make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return upper, lower, mid
	}

	for i := n - 1; i < len(bars); i++ {
		maxHigh := -math.MaxFloat64
		minLow := math.MaxFloat64
		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.High > maxHigh {
				maxHigh = b.High
			}
			if b.Low < minLow {
				minLow = b.Low
			}
		}

		m := (maxHigh + minLow) / 2.0
		upper[i] = &maxHigh
		lower[i] = &minLow
		mid[i] = &m
	}
	return upper, lower, mid
}

// CalculateKeltner computes Keltner Channels (Upper, Lower, Middle) using EMA(n) and ATR(n)*mult.
func CalculateKeltner(bars []Bar, n int, mult float64) (upper, lower, mid []*float64) {
	upper = make([]*float64, len(bars))
	lower = make([]*float64, len(bars))
	mid = make([]*float64, len(bars))
	if n <= 0 || len(bars) <= n {
		return upper, lower, mid
	}

	candles := ConvertCandles(bars)
	ema, err := technical.CalculateEMA(ExtractClose(bars), n)
	if err != nil {
		return upper, lower, mid
	}
	atr, err := technical.CalculateATR(candles, n)
	if err != nil {
		return upper, lower, mid
	}

	for i := 0; i < len(bars); i++ {
		if ema[i] != nil && atr[i] != nil {
			m := *ema[i]
			u := m + mult**atr[i]
			l := m - mult**atr[i]
			mid[i] = &m
			upper[i] = &u
			lower[i] = &l
		}
	}
	return upper, lower, mid
}

// CalculateIchimokuNoLeak computes Point-in-Time Ichimoku components without future displacement leakage.
func CalculateIchimokuNoLeak(bars []Bar) (tenkan, kijun, spanA, spanB []*float64) {
	tenkan = make([]*float64, len(bars))
	kijun = make([]*float64, len(bars))
	spanA = make([]*float64, len(bars))
	spanB = make([]*float64, len(bars))

	computeMidpoint := func(endIdx, period int) *float64 {
		if endIdx < period-1 {
			return nil
		}
		maxH := -math.MaxFloat64
		minL := math.MaxFloat64
		for j := 0; j < period; j++ {
			b := bars[endIdx-j]
			if b.High > maxH {
				maxH = b.High
			}
			if b.Low < minL {
				minL = b.Low
			}
		}
		val := (maxH + minL) / 2.0
		return &val
	}

	for i := 0; i < len(bars); i++ {
		tenkan[i] = computeMidpoint(i, 9)
		kijun[i] = computeMidpoint(i, 26)
		if tenkan[i] != nil && kijun[i] != nil {
			sa := (*tenkan[i] + *kijun[i]) / 2.0
			spanA[i] = &sa
		}
		spanB[i] = computeMidpoint(i, 52)
	}
	return tenkan, kijun, spanA, spanB
}

// CalculateSupertrend computes Point-in-Time Supertrend bands and direction (+1 bullish, -1 bearish).
func CalculateSupertrend(bars []Bar, period int, multiplier float64) (trend []*float64, dir []*float64) {
	trend = make([]*float64, len(bars))
	dir = make([]*float64, len(bars))
	if period <= 0 || len(bars) <= period {
		return trend, dir
	}

	candles := ConvertCandles(bars)
	atr, err := technical.CalculateATR(candles, period)
	if err != nil {
		return trend, dir
	}

	upperBands := make([]float64, len(bars))
	lowerBands := make([]float64, len(bars))

	var currentDir float64 = 1.0 // 1: bullish, -1: bearish
	var currentSupertrend float64

	for i := period; i < len(bars); i++ {
		if atr[i] == nil {
			continue
		}

		hl2 := (bars[i].High + bars[i].Low) / 2.0
		basicUpper := hl2 + (multiplier * *atr[i])
		basicLower := hl2 - (multiplier * *atr[i])

		if i == period {
			upperBands[i] = basicUpper
			lowerBands[i] = basicLower
			currentSupertrend = basicLower
			tVal := currentSupertrend
			dVal := currentDir
			trend[i] = &tVal
			dir[i] = &dVal
			continue
		}

		// Adjust upper band
		if basicUpper < upperBands[i-1] || bars[i-1].Close > upperBands[i-1] {
			upperBands[i] = basicUpper
		} else {
			upperBands[i] = upperBands[i-1]
		}

		// Adjust lower band
		if basicLower > lowerBands[i-1] || bars[i-1].Close < lowerBands[i-1] {
			lowerBands[i] = basicLower
		} else {
			lowerBands[i] = lowerBands[i-1]
		}

		// Determine direction
		if currentDir == 1.0 && bars[i].Close < lowerBands[i] {
			currentDir = -1.0
			currentSupertrend = upperBands[i]
		} else if currentDir == -1.0 && bars[i].Close > upperBands[i] {
			currentDir = 1.0
			currentSupertrend = lowerBands[i]
		} else if currentDir == 1.0 {
			currentSupertrend = lowerBands[i]
		} else {
			currentSupertrend = upperBands[i]
		}

		val := currentSupertrend
		d := currentDir
		trend[i] = &val
		dir[i] = &d
	}
	return trend, dir
}

// CalculateParabolicSAR computes Point-in-Time Parabolic SAR.
func CalculateParabolicSAR(bars []Bar, step, maxStep float64) []*float64 {
	out := make([]*float64, len(bars))
	if len(bars) < 3 {
		return out
	}

	isLong := bars[1].Close > bars[0].Close
	af := step
	ep := bars[0].High
	if !isLong {
		ep = bars[0].Low
	}
	sar := bars[0].Low
	if !isLong {
		sar = bars[0].High
	}

	initSAR := sar
	out[1] = &initSAR

	for i := 2; i < len(bars); i++ {
		prevSAR := sar
		sar = prevSAR + af*(ep-prevSAR)

		if isLong {
			if i >= 2 && sar > bars[i-1].Low {
				sar = bars[i-1].Low
			}
			if i >= 2 && sar > bars[i-2].Low {
				sar = bars[i-2].Low
			}

			if bars[i].Low < sar {
				isLong = false
				sar = ep
				af = step
				ep = bars[i].Low
			} else {
				if bars[i].High > ep {
					ep = bars[i].High
					af = math.Min(af+step, maxStep)
				}
			}
		} else {
			if i >= 2 && sar < bars[i-1].High {
				sar = bars[i-1].High
			}
			if i >= 2 && sar < bars[i-2].High {
				sar = bars[i-2].High
			}

			if bars[i].High > sar {
				isLong = true
				sar = ep
				af = step
				ep = bars[i].High
			} else {
				if bars[i].Low < ep {
					ep = bars[i].Low
					af = math.Min(af+step, maxStep)
				}
			}
		}

		val := sar
		out[i] = &val
	}
	return out
}

func extractDense(input []*float64) ([]float64, int) {
	start := -1
	var dense []float64
	for i, v := range input {
		if v != nil {
			if start == -1 {
				start = i
			}
			dense = append(dense, *v)
		}
	}
	return dense, start
}
