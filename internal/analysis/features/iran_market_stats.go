package features

import (
	"math"

	"mcp-market/internal/analysis/limits"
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

// CalculateLimitTouchCount counts how many sessions in the last n bars the
// stock touched its daily price band, using the band in force on each bar's
// date (3% until 2026-12-21, 5% from 2026-12-22 for stocks on the standard
// schedule). A touch means High or Low came within 0.2 percentage points of
// the band relative to the previous close.
func CalculateLimitTouchCount(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	isLimitTouch := make([]bool, len(bars))
	for i, b := range bars {
		prev := b.YesterdayPrice
		if prev <= 0 && i > 0 {
			prev = bars[i-1].Close
		}
		if prev <= 0 || b.High <= 0 || b.Low <= 0 {
			continue
		}
		threshold := limits.BandPct(b.Date, limits.ProfileStandard)*100 - limits.DefaultTolerancePct
		if threshold < 0 {
			threshold = 0
		}
		maxPct := (b.High - prev) / prev * 100
		minPct := (b.Low - prev) / prev * 100
		if maxPct >= threshold || minPct <= -threshold {
			isLimitTouch[i] = true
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

// CalculateLimitLockCount counts how many sessions in the last n bars closed
// locked at the daily price band (upper or lower), using the date-dependent
// band and the same 0.2 percentage-point tolerance as touch detection.
func CalculateLimitLockCount(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n <= 0 || len(bars) < n {
		return out
	}

	locked := make([]bool, len(bars))
	for i, b := range bars {
		prev := b.YesterdayPrice
		if prev <= 0 && i > 0 {
			prev = bars[i-1].Close
		}
		if prev <= 0 || b.Close <= 0 {
			continue
		}
		obs := limits.ClassifyReturn(b.Date, prev, b.Close, limits.ProfileStandard, limits.DefaultTolerancePct)
		if obs.Status == limits.StatusUpperCensored || obs.Status == limits.StatusLowerCensored {
			locked[i] = true
		}
	}

	for i := n - 1; i < len(bars); i++ {
		count := 0
		for j := 0; j < n; j++ {
			if locked[i-j] {
				count++
			}
		}
		val := float64(count)
		out[i] = &val
	}
	return out
}

// CalculateCensoredVolatility computes annualized daily volatility (percent)
// over a rolling window of n returns using a Tobit MLE that treats closes
// locked at the dynamic daily band as censored observations. Ordinary stdev
// understates risk when limit locks are frequent; this corrects that bias.
// Values start at index n (the first window with n close-to-close returns).
func CalculateCensoredVolatility(bars []Bar, n int) []*float64 {
	out := make([]*float64, len(bars))
	if n < 3 || len(bars) <= n {
		return out
	}
	obs := make([]limits.Observation, 0, n)
	for i := n; i < len(bars); i++ {
		obs = obs[:0]
		for j := i - n + 1; j <= i; j++ {
			prev := bars[j-1].Close
			if prev <= 0 || bars[j].Close <= 0 {
				continue
			}
			obs = append(obs, limits.ClassifyReturn(bars[j].Date, prev, bars[j].Close, limits.ProfileStandard, limits.DefaultTolerancePct))
		}
		if len(obs) < 3 {
			continue
		}
		st := limits.TobitFit(obs)
		if st.Observations == 0 {
			continue
		}
		vol := st.TobitStdDevPct * math.Sqrt(252.0)
		out[i] = &vol
	}
	return out
}
