package technical

import (
	"errors"
	"math"
)

// CalculateRSI computes Wilder's Relative Strength Index for a price series.
// Minimum required candles is n + 1 (needs n price change intervals).
// Initial average gain/loss at index n is seeded with the simple mean of the first n changes.
// Subsequent averages use Wilder's smoothing: (prevAvg * (n - 1) + current) / n.
//
// Explicit boundary behavior:
// - If both AvgGain == 0 and AvgLoss == 0 (completely flat market with 0 price change): RSI = 50.0.
// - If AvgLoss == 0 and AvgGain > 0 (strictly positive gains with zero decline): RSI = 100.0.
// - If AvgGain == 0 and AvgLoss > 0 (strictly negative price changes with zero increase): RSI = 0.0.
// - Normal case: RS = AvgGain / AvgLoss, RSI = 100 - (100 / (1 + RS)).
func CalculateRSI(prices []float64, n int) ([]*float64, error) {
	if n <= 0 {
		return nil, errors.New("RSI period must be greater than 0")
	}

	result := make([]*float64, len(prices))
	if len(prices) <= n {
		return result, nil // insufficient data to produce even the first RSI point
	}

	var sumGain, sumLoss float64
	for i := 1; i <= n; i++ {
		change := prices[i] - prices[i-1]
		if change > 0 {
			sumGain += change
		} else if change < 0 {
			sumLoss += -change
		}
	}

	avgGain := sumGain / float64(n)
	avgLoss := sumLoss / float64(n)

	computeRSI := func(g, l float64) float64 {
		if math.Abs(l) < 1e-12 {
			if math.Abs(g) < 1e-12 {
				return 50.0 // Flat market
			}
			return 100.0 // Pure uptrend with zero pullbacks
		}
		if math.Abs(g) < 1e-12 {
			return 0.0 // Pure downtrend with zero bounces
		}
		rs := g / l
		return 100.0 - (100.0 / (1.0 + rs))
	}

	firstRSI := computeRSI(avgGain, avgLoss)
	result[n] = &firstRSI

	// Wilder's smoothed values
	fn := float64(n)
	for i := n + 1; i < len(prices); i++ {
		change := prices[i] - prices[i-1]
		gain := 0.0
		loss := 0.0
		if change > 0 {
			gain = change
		} else if change < 0 {
			loss = -change
		}

		avgGain = (avgGain*(fn-1.0) + gain) / fn
		avgLoss = (avgLoss*(fn-1.0) + loss) / fn

		rsi := computeRSI(avgGain, avgLoss)
		result[i] = &rsi
	}

	return result, nil
}
