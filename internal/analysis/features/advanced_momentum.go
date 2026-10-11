package features

import (
	"math"

	"mcp-market/internal/analysis/technical"
)

// CalculateADX computes Average Directional Index (ADX) along with +DI and -DI.
func CalculateADX(bars []Bar, n int) (adx, plusDI, minusDI []*float64) {
	adx = make([]*float64, len(bars))
	plusDI = make([]*float64, len(bars))
	minusDI = make([]*float64, len(bars))
	if n <= 1 || len(bars) <= n*2 {
		return adx, plusDI, minusDI
	}

	tr := make([]float64, len(bars))
	plusDM := make([]float64, len(bars))
	minusDM := make([]float64, len(bars))

	for i := 1; i < len(bars); i++ {
		hDiff := bars[i].High - bars[i-1].High
		lDiff := bars[i-1].Low - bars[i].Low

		if hDiff > lDiff && hDiff > 0 {
			plusDM[i] = hDiff
		}
		if lDiff > hDiff && lDiff > 0 {
			minusDM[i] = lDiff
		}

		hl := bars[i].High - bars[i].Low
		hc := math.Abs(bars[i].High - bars[i-1].Close)
		lc := math.Abs(bars[i].Low - bars[i-1].Close)
		maxR := hl
		if hc > maxR {
			maxR = hc
		}
		if lc > maxR {
			maxR = lc
		}
		tr[i] = maxR
	}

	// Wilder's initial sum for TR, +DM, -DM
	var sumTR, sumPlusDM, sumMinusDM float64
	for i := 1; i <= n; i++ {
		sumTR += tr[i]
		sumPlusDM += plusDM[i]
		sumMinusDM += minusDM[i]
	}

	smoothTR := sumTR
	smoothPlusDM := sumPlusDM
	smoothMinusDM := sumMinusDM

	fn := float64(n)
	dxSeries := make([]*float64, len(bars))

	computeDI := func(idx int) {
		if smoothTR > 1e-12 {
			pDI := (smoothPlusDM / smoothTR) * 100.0
			mDI := (smoothMinusDM / smoothTR) * 100.0
			plusDI[idx] = &pDI
			minusDI[idx] = &mDI

			diSum := pDI + mDI
			if diSum > 1e-12 {
				dx := (math.Abs(pDI-mDI) / diSum) * 100.0
				dxSeries[idx] = &dx
			}
		}
	}

	computeDI(n)

	for i := n + 1; i < len(bars); i++ {
		smoothTR = smoothTR - (smoothTR / fn) + tr[i]
		smoothPlusDM = smoothPlusDM - (smoothPlusDM / fn) + plusDM[i]
		smoothMinusDM = smoothMinusDM - (smoothMinusDM / fn) + minusDM[i]
		computeDI(i)
	}

	// Smooth DX with period n to get ADX
	var sumDX float64
	var dxCount int
	firstADXIdx := -1
	for i := n; i < len(bars); i++ {
		if dxSeries[i] != nil {
			sumDX += *dxSeries[i]
			dxCount++
			if dxCount == n {
				firstADX := sumDX / fn
				adx[i] = &firstADX
				firstADXIdx = i
				break
			}
		}
	}

	if firstADXIdx != -1 && adx[firstADXIdx] != nil {
		prevADX := *adx[firstADXIdx]
		for i := firstADXIdx + 1; i < len(bars); i++ {
			if dxSeries[i] != nil {
				curADX := (prevADX*(fn-1.0) + *dxSeries[i]) / fn
				val := curADX
				adx[i] = &val
				prevADX = curADX
			}
		}
	}

	return adx, plusDI, minusDI
}

// CalculateAroon computes Aroon Up, Aroon Down, and Aroon Oscillator over period n.
func CalculateAroon(bars []Bar, n int) (up, down, osc []*float64) {
	up = make([]*float64, len(bars))
	down = make([]*float64, len(bars))
	osc = make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return up, down, osc
	}

	fn := float64(n)
	for i := n - 1; i < len(bars); i++ {
		maxHigh := -math.MaxFloat64
		minLow := math.MaxFloat64
		highDaysAgo := 0
		lowDaysAgo := 0

		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.High > maxHigh {
				maxHigh = b.High
				highDaysAgo = j
			}
			if b.Low < minLow {
				minLow = b.Low
				lowDaysAgo = j
			}
		}

		aroonUp := ((fn - float64(highDaysAgo)) / fn) * 100.0
		aroonDown := ((fn - float64(lowDaysAgo)) / fn) * 100.0
		aroonOsc := aroonUp - aroonDown

		up[i] = &aroonUp
		down[i] = &aroonDown
		osc[i] = &aroonOsc
	}
	return up, down, osc
}

// CalculateTRIX computes TRIX indicator: 1-period percentage change of triple smoothed EMA.
func CalculateTRIX(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 0 || len(prices) < n*3+1 {
		return out
	}

	ema1, _ := technical.CalculateEMA(prices, n)
	dense1, start1 := extractDense(ema1)
	if len(dense1) < n {
		return out
	}

	ema2, _ := technical.CalculateEMA(dense1, n)
	dense2, start2 := extractDense(ema2)
	if len(dense2) < n {
		return out
	}

	ema3, _ := technical.CalculateEMA(dense2, n)

	for i := 1; i < len(ema3); i++ {
		if ema3[i] != nil && ema3[i-1] != nil && *ema3[i-1] > 0 {
			origIdx := start1 + start2 + i
			trix := ((*ema3[i] - *ema3[i-1]) / *ema3[i-1]) * 100.0
			out[origIdx] = &trix
		}
	}
	return out
}

// CalculatePPO computes Percentage Price Oscillator: ((FastEMA - SlowEMA) / SlowEMA) * 100.
func CalculatePPO(prices []float64, fastP, slowP int) []*float64 {
	out := make([]*float64, len(prices))
	if fastP <= 0 || slowP <= 0 || fastP >= slowP || len(prices) < slowP {
		return out
	}

	fastEMA, err1 := technical.CalculateEMA(prices, fastP)
	slowEMA, err2 := technical.CalculateEMA(prices, slowP)
	if err1 != nil || err2 != nil {
		return out
	}

	for i := slowP - 1; i < len(prices); i++ {
		if fastEMA[i] != nil && slowEMA[i] != nil && *slowEMA[i] > 0 {
			ppo := ((*fastEMA[i] - *slowEMA[i]) / *slowEMA[i]) * 100.0
			out[i] = &ppo
		}
	}
	return out
}

// CalculateStochRSI computes Stochastic RSI: (RSI - Min(RSI, n)) / (Max(RSI, n) - Min(RSI, n)) * 100.
func CalculateStochRSI(prices []float64, rsiPeriod, stochPeriod int) []*float64 {
	out := make([]*float64, len(prices))
	if rsiPeriod <= 0 || stochPeriod <= 0 || len(prices) <= rsiPeriod+stochPeriod {
		return out
	}

	rsiSeries, err := technical.CalculateRSI(prices, rsiPeriod)
	if err != nil {
		return out
	}

	for i := rsiPeriod + stochPeriod; i < len(prices); i++ {
		minRSI := math.MaxFloat64
		maxRSI := -math.MaxFloat64
		hasNil := false

		for j := 0; j < stochPeriod; j++ {
			ptr := rsiSeries[i-j]
			if ptr == nil {
				hasNil = true
				break
			}
			if *ptr < minRSI {
				minRSI = *ptr
			}
			if *ptr > maxRSI {
				maxRSI = *ptr
			}
		}

		if !hasNil && rsiSeries[i] != nil {
			spread := maxRSI - minRSI
			if spread > 1e-12 {
				stoch := ((*rsiSeries[i] - minRSI) / spread) * 100.0
				out[i] = &stoch
			} else {
				half := 50.0
				out[i] = &half
			}
		}
	}
	return out
}

// CalculateUlcerIndex computes Ulcer Index measuring downside risk over period n.
func CalculateUlcerIndex(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 1 || len(prices) < n {
		return out
	}

	fn := float64(n)
	for i := n - 1; i < len(prices); i++ {
		maxP := prices[i-n+1]
		for j := 0; j < n; j++ {
			if prices[i-n+1+j] > maxP {
				maxP = prices[i-n+1+j]
			}
		}

		var sumSqDD float64
		for j := 0; j < n; j++ {
			p := prices[i-n+1+j]
			if maxP > 0 {
				pctDD := ((p - maxP) / maxP) * 100.0
				sumSqDD += pctDD * pctDD
			}
		}

		ui := math.Sqrt(sumSqDD / fn)
		out[i] = &ui
	}
	return out
}

// CalculateRollingMaxDrawdown computes rolling Maximum Drawdown percentage over window n.
func CalculateRollingMaxDrawdown(prices []float64, n int) []*float64 {
	out := make([]*float64, len(prices))
	if n <= 1 || len(prices) < n {
		return out
	}

	for i := n - 1; i < len(prices); i++ {
		peak := prices[i-n+1]
		maxDD := 0.0

		for j := 0; j < n; j++ {
			p := prices[i-n+1+j]
			if p > peak {
				peak = p
			}
			if peak > 0 {
				dd := ((p - peak) / peak) * 100.0 // negative number or 0
				if dd < maxDD {
					maxDD = dd
				}
			}
		}

		val := maxDD
		out[i] = &val
	}
	return out
}

// CalculateMomentum12_1 computes 12-1 momentum: return over past 12 months (~252 bars)
// minus the most recent 1 month (~21 bars) to avoid short-term reversal distortion.
func CalculateMomentum12_1(prices []float64) []*float64 {
	out := make([]*float64, len(prices))
	lookback := 252
	lag := 21
	if len(prices) <= lookback {
		return out
	}

	for i := lookback; i < len(prices); i++ {
		basePrice := prices[i-lookback]
		lagPrice := prices[i-lag]
		if basePrice > 0 {
			mom := ((lagPrice - basePrice) / basePrice) * 100.0
			out[i] = &mom
		}
	}
	return out
}
