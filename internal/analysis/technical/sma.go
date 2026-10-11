package technical

import (
	"errors"
)

// CalculateSMA computes Simple Moving Average for a series of values with period n.
// For index i < n-1, the value is nil (warm-up phase).
// Returns an error if n <= 0.
func CalculateSMA(values []float64, n int) ([]*float64, error) {
	if n <= 0 {
		return nil, errors.New("SMA period must be greater than 0")
	}

	result := make([]*float64, len(values))
	if len(values) < n {
		return result, nil // all nil, insufficient data
	}

	var sum float64
	for i := 0; i < n; i++ {
		sum += values[i]
	}

	firstVal := sum / float64(n)
	result[n-1] = &firstVal

	for i := n; i < len(values); i++ {
		sum += values[i] - values[i-n]
		val := sum / float64(n)
		result[i] = &val
	}

	return result, nil
}
