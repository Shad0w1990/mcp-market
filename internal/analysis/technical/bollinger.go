package technical

import (
	"errors"
	"math"
)

// CalculateBollingerBands computes Middle Band (SMA), Upper Band, Lower Band, BandWidth, and %B.
// Default period is 20, default multiplier is 2.0.
// Standard deviation uses the standard population divisor (n).
func CalculateBollingerBands(prices []float64, n int, mult float64) ([]*BollingerValue, error) {
	if n <= 0 {
		return nil, errors.New("Bollinger Bands period must be greater than 0")
	}
	if mult <= 0 {
		return nil, errors.New("Bollinger Bands standard deviation multiplier must be greater than 0")
	}

	result := make([]*BollingerValue, len(prices))
	for i := range result {
		result[i] = &BollingerValue{
			Upper:     nil,
			Middle:    nil,
			Lower:     nil,
			BandWidth: nil,
			PercentB:  nil,
		}
	}

	if len(prices) < n {
		return result, nil // Insufficient data
	}

	smaValues, err := CalculateSMA(prices, n)
	if err != nil {
		return nil, err
	}

	fn := float64(n)

	for i := n - 1; i < len(prices); i++ {
		if smaValues[i] == nil {
			continue
		}
		mid := *smaValues[i]

		var sumSqDiff float64
		for j := 0; j < n; j++ {
			diff := prices[i-j] - mid
			sumSqDiff += diff * diff
		}
		stdDev := math.Sqrt(sumSqDiff / fn)

		upper := mid + (mult * stdDev)
		lower := mid - (mult * stdDev)

		var bandwidth *float64
		if math.Abs(mid) > 1e-12 {
			bw := ((upper - lower) / mid) * 100.0
			bandwidth = &bw
		}

		var percentB *float64
		bandSpread := upper - lower
		if bandSpread > 1e-12 {
			pb := (prices[i] - lower) / bandSpread
			percentB = &pb
		} else {
			half := 0.5
			percentB = &half
		}

		result[i] = &BollingerValue{
			Upper:     &upper,
			Middle:    &mid,
			Lower:     &lower,
			BandWidth: bandwidth,
			PercentB:  percentB,
		}
	}

	return result, nil
}
