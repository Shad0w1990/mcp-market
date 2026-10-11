package features

import (
	"math"
)

// CalculateLastToCloseSpread computes ((LastTrade - Close) / Close) * 100.
// In TSE, a positive spread indicates aggressive closing buying pressure or late-session queues.
func CalculateLastToCloseSpread(bars []Bar) []*float64 {
	out := make([]*float64, len(bars))
	for i, b := range bars {
		if b.Close > 0 && b.LastTrade > 0 {
			spread := ((b.LastTrade - b.Close) / b.Close) * 100.0
			out[i] = &spread
		}
	}
	return out
}

// CalculateReturnSkewness computes rolling sample skewness of daily returns over window n.
func CalculateReturnSkewness(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n < 3 || len(bars) <= n {
		return out
	}

	returns := make([]float64, len(bars))
	for i := 1; i < len(bars); i++ {
		if bars[i-1].Close > 0 {
			returns[i] = (bars[i].Close - bars[i-1].Close) / bars[i-1].Close
		}
	}

	fn := float64(n)
	for i := n; i < len(bars); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += returns[i-j]
		}
		mean := sum / fn

		var m2, m3 float64
		for j := 0; j < n; j++ {
			d := returns[i-j] - mean
			m2 += d * d
			m3 += d * d * d
		}

		s := math.Sqrt(m2 / (fn - 1.0))
		if s > 1e-8 {
			skew := (fn / ((fn - 1.0) * (fn - 2.0))) * (m3 / (s * s * s))
			out[i] = &skew
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateReturnKurtosis computes rolling sample excess kurtosis of daily returns over window n.
func CalculateReturnKurtosis(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n < 4 || len(bars) <= n {
		return out
	}

	returns := make([]float64, len(bars))
	for i := 1; i < len(bars); i++ {
		if bars[i-1].Close > 0 {
			returns[i] = (bars[i].Close - bars[i-1].Close) / bars[i-1].Close
		}
	}

	fn := float64(n)
	for i := n; i < len(bars); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += returns[i-j]
		}
		mean := sum / fn

		var m2, m4 float64
		for j := 0; j < n; j++ {
			d := returns[i-j] - mean
			m2 += d * d
			m4 += d * d * d * d
		}

		s2 := m2 / (fn - 1.0)
		if s2 > 1e-12 {
			kurt := ((fn*(fn+1.0))/((fn-1.0)*(fn-2.0)*(fn-3.0)))*(m4/(s2*s2)) -
				((3.0 * (fn - 1.0) * (fn - 1.0)) / ((fn - 2.0) * (fn - 3.0)))
			out[i] = &kurt
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateReturnAutocorr computes lag-1 autocorrelation of returns over rolling window n.
func CalculateReturnAutocorr(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n < 4 || len(bars) <= n+1 {
		return out
	}

	returns := make([]float64, len(bars))
	for i := 1; i < len(bars); i++ {
		if bars[i-1].Close > 0 {
			returns[i] = (bars[i].Close - bars[i-1].Close) / bars[i-1].Close
		}
	}

	fn := float64(n)
	for i := n + 1; i < len(bars); i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += returns[i-j]
		}
		mean := sum / fn

		var cov, varX float64
		for j := 0; j < n-1; j++ {
			x := returns[i-j] - mean
			xLag := returns[i-j-1] - mean
			cov += x * xLag
			varX += x * x
		}

		if varX > 1e-12 {
			ac := cov / varX
			out[i] = &ac
		} else {
			zero := 0.0
			out[i] = &zero
		}
	}
	return out
}

// CalculateLimitTouchCount counts how many times in the last n bars the stock hit the ±5% daily limit.
func CalculateLimitTouchCount(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	isLimitTouch := make([]bool, len(bars))
	for i := 0; i < len(bars); i++ {
		b := bars[i]
		if b.YesterdayPrice > 0 {
			maxPct := (b.High - b.YesterdayPrice) / b.YesterdayPrice
			minPct := (b.Low - b.YesterdayPrice) / b.YesterdayPrice
			// Hit upper limit (~ +5%) or lower limit (~ -5%)
			if maxPct >= 0.048 || minPct <= -0.048 {
				isLimitTouch[i] = true
			}
		}
	}

	for i := n - 1; i < len(bars); i++ {
		count := 0
		for j := 0; j < n; j++ {
			if isLimitTouch[i-j] {
				count++
			}
		}
		val := float64(count)
		out[i] = &val
	}
	return out
}
