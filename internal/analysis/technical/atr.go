package technical

import (
	"errors"
	"math"
)

// CalculateATR computes Average True Range using Wilder's smoothing method.
// Requires at least n + 1 candles to compute the initial ATR over n True Range spans.
// For index i < n, returns nil (warm-up phase).
func CalculateATR(candles []Candle, n int) ([]*float64, error) {
	if n <= 0 {
		return nil, errors.New("ATR period must be greater than 0")
	}

	result := make([]*float64, len(candles))
	if len(candles) <= n {
		return result, nil // Insufficient data
	}

	// Calculate True Ranges for all candles starting from index 1
	tr := make([]float64, len(candles))
	tr[0] = candles[0].High - candles[0].Low
	if tr[0] < 0 {
		tr[0] = 0
	}

	for i := 1; i < len(candles); i++ {
		hl := candles[i].High - candles[i].Low
		hc := math.Abs(candles[i].High - candles[i-1].Close)
		lc := math.Abs(candles[i].Low - candles[i-1].Close)

		maxRange := hl
		if hc > maxRange {
			maxRange = hc
		}
		if lc > maxRange {
			maxRange = lc
		}
		tr[i] = maxRange
	}

	// Seed ATR at index n using simple average of the first n TR values (from index 1 to n)
	var sumTR float64
	for i := 1; i <= n; i++ {
		sumTR += tr[i]
	}
	seed := sumTR / float64(n)
	result[n] = &seed
	prevATR := seed

	// Wilder's smoothing for subsequent candles
	fn := float64(n)
	for i := n + 1; i < len(candles); i++ {
		currentATR := (prevATR*(fn-1.0) + tr[i]) / fn
		val := currentATR
		result[i] = &val
		prevATR = currentATR
	}

	return result, nil
}
