package features

import (
	"math"

	"mcp-market/internal/analysis/technical"
)

// CalculateParkinsonVolatility computes Parkinson high-low volatility over period n.
func CalculateParkinsonVolatility(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 1 || len(bars) < n {
		return out
	}

	fn := float64(n)
	annualFactor := math.Sqrt(252.0)
	factor := 1.0 / (4.0 * math.Ln2 * fn)

	for i := n - 1; i < len(bars); i++ {
		var sumSq float64
		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.High > 0 && b.Low > 0 {
				hlRatio := math.Log(b.High / b.Low)
				sumSq += hlRatio * hlRatio
			}
		}

		vol := math.Sqrt(factor*sumSq) * annualFactor * 100.0
		out[i] = &vol
	}
	return out
}

// CalculateGarmanKlassVolatility computes Garman-Klass OHLC volatility over period n.
func CalculateGarmanKlassVolatility(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 1 || len(bars) < n {
		return out
	}

	fn := float64(n)
	annualFactor := math.Sqrt(252.0)
	c := 2.0*math.Ln2 - 1.0

	for i := n - 1; i < len(bars); i++ {
		var sumTerm float64
		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.High > 0 && b.Low > 0 && b.Open > 0 && b.Close > 0 {
				logHL := math.Log(b.High / b.Low)
				logCO := math.Log(b.Close / b.Open)
				sumTerm += 0.5*logHL*logHL - c*logCO*logCO
			}
		}

		if sumTerm < 0 {
			sumTerm = 0
		}
		vol := math.Sqrt(sumTerm/fn) * annualFactor * 100.0
		out[i] = &vol
	}
	return out
}

// CalculateCMF computes Chaikin Money Flow over period n.
func CalculateCMF(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	mfv := make([]float64, len(bars))
	for i, b := range bars {
		spread := b.High - b.Low
		if spread > 1e-12 {
			mult := ((b.Close - b.Low) - (b.High - b.Close)) / spread
			mfv[i] = mult * float64(b.Volume)
		}
	}

	for i := n - 1; i < len(bars); i++ {
		var sumMFV, sumVol float64
		for j := 0; j < n; j++ {
			sumMFV += mfv[i-j]
			sumVol += float64(bars[i-j].Volume)
		}

		if sumVol > 0 {
			val := sumMFV / sumVol
			out[i] = &val
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateMFI computes Money Flow Index over period n.
func CalculateMFI(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) <= n {
		return out
	}

	typicalPrice := make([]float64, len(bars))
	rawMoneyFlow := make([]float64, len(bars))

	for i, b := range bars {
		typicalPrice[i] = (b.High + b.Low + b.Close) / 3.0
		rawMoneyFlow[i] = typicalPrice[i] * float64(b.Volume)
	}

	for i := n; i < len(bars); i++ {
		var posFlow, negFlow float64
		for j := 0; j < n; j++ {
			currIdx := i - j
			prevIdx := currIdx - 1
			if typicalPrice[currIdx] > typicalPrice[prevIdx] {
				posFlow += rawMoneyFlow[currIdx]
			} else if typicalPrice[currIdx] < typicalPrice[prevIdx] {
				negFlow += rawMoneyFlow[currIdx]
			}
		}

		if negFlow > 1e-12 {
			mr := posFlow / negFlow
			mfi := 100.0 - (100.0 / (1.0 + mr))
			out[i] = &mfi
		} else if posFlow > 1e-12 {
			hundred := 100.0
			out[i] = &hundred
		} else {
			fifty := 50.0
			out[i] = &fifty
		}
	}
	return out
}

// CalculateRollingVWAP computes rolling Volume-Weighted Average Price over period n.
// Uses traded Value directly when positive (exact exchange turnover / volume);
// otherwise falls back to typical price * volume.
func CalculateRollingVWAP(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	barVal := make([]float64, len(bars))
	for i, b := range bars {
		if b.Volume <= 0 {
			continue
		}
		if b.Value > 0 {
			barVal[i] = b.Value
		} else {
			tp := (b.High + b.Low + b.Close) / 3.0
			barVal[i] = tp * float64(b.Volume)
		}
	}

	for i := n - 1; i < len(bars); i++ {
		var sumVal float64
		var sumVol float64
		for j := 0; j < n; j++ {
			b := bars[i-j]
			if b.Volume <= 0 {
				continue
			}
			sumVal += barVal[i-j]
			sumVol += float64(b.Volume)
		}
		if sumVol > 0 {
			vwap := sumVal / sumVol
			out[i] = &vwap
		}
	}
	return out
}

// CalculateADLine computes cumulative Accumulation/Distribution Line.
func CalculateADLine(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	if len(bars) == 0 {
		return out
	}

	var currentAD float64
	for i, b := range bars {
		spread := b.High - b.Low
		if spread > 1e-12 {
			mult := ((b.Close - b.Low) - (b.High - b.Close)) / spread
			currentAD += mult * float64(b.Volume)
		}
		val := currentAD
		out[i] = &val
	}
	return out
}

// CalculateForceIndex computes Force Index smoothed with EMA over period n.
func CalculateForceIndex(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n+1 {
		return out
	}

	rawFI := make([]float64, len(bars))
	for i := 1; i < len(bars); i++ {
		rawFI[i] = float64(bars[i].Volume) * (bars[i].Close - bars[i-1].Close)
	}

	ema, err := technical.CalculateEMA(rawFI, n)
	if err != nil {
		return out
	}
	return ema
}
