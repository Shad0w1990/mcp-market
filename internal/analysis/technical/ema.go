package technical

import (
	"errors"
)

// CalculateEMA computes Exponential Moving Average for a series of values with period n.
// Multiplier is alpha = 2 / (n + 1).
// The first EMA value at index n-1 is initialized with the Simple Moving Average (SMA) of the first n elements.
// For index i < n-1, the value is nil (warm-up phase).
// Returns an error if n <= 0.
func CalculateEMA(values []float64, n int) ([]*float64, error) {
	if n <= 0 {
		return nil, errors.New("EMA period must be greater than 0")
	}

	result := make([]*float64, len(values))
	if len(values) < n {
		return result, nil // all nil, insufficient data
	}

	// Seed with SMA of the first n values
	var sum float64
	for i := 0; i < n; i++ {
		sum += values[i]
	}
	seed := sum / float64(n)
	result[n-1] = &seed
	prevEMA := seed

	alpha := 2.0 / float64(n+1)

	// Calculate subsequent EMA values
	for i := n; i < len(values); i++ {
		currentEMA := (values[i] * alpha) + (prevEMA * (1.0 - alpha))
		val := currentEMA
		result[i] = &val
		prevEMA = currentEMA
	}

	return result, nil
}
