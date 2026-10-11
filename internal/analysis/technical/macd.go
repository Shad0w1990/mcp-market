package technical

import (
	"errors"
)

// CalculateMACD computes Moving Average Convergence Divergence (MACD line, Signal line, Histogram).
// Fast EMA default is 12, Slow EMA default is 26, Signal EMA default is 9.
// Requires at least Slow + Signal - 1 candles for full MACD + Signal calculations.
func CalculateMACD(prices []float64, fast, slow, signal int) ([]*MACDValue, error) {
	if fast <= 0 || slow <= 0 || signal <= 0 {
		return nil, errors.New("MACD periods must be greater than 0")
	}
	if fast >= slow {
		return nil, errors.New("MACD fast period must be strictly less than slow period")
	}

	result := make([]*MACDValue, len(prices))
	for i := range result {
		result[i] = &MACDValue{
			MACD:      nil,
			Signal:    nil,
			Histogram: nil,
		}
	}

	if len(prices) < slow {
		return result, nil // Insufficient data for MACD line
	}

	fastEMA, err := CalculateEMA(prices, fast)
	if err != nil {
		return nil, err
	}
	slowEMA, err := CalculateEMA(prices, slow)
	if err != nil {
		return nil, err
	}

	// Compute MACD Line = FastEMA - SlowEMA (available starting at index slow-1)
	macdSeries := make([]float64, 0, len(prices)-(slow-1))
	macdIndices := make([]int, 0, len(prices)-(slow-1))

	for i := slow - 1; i < len(prices); i++ {
		if fastEMA[i] != nil && slowEMA[i] != nil {
			mVal := *fastEMA[i] - *slowEMA[i]
			result[i].MACD = &mVal
			macdSeries = append(macdSeries, mVal)
			macdIndices = append(macdIndices, i)
		}
	}

	// Compute Signal Line = EMA of MACD Line with period 'signal'
	if len(macdSeries) >= signal {
		sigEMA, err := CalculateEMA(macdSeries, signal)
		if err == nil {
			for k := 0; k < len(sigEMA); k++ {
				if sigEMA[k] != nil {
					origIdx := macdIndices[k]
					sVal := *sigEMA[k]
					result[origIdx].Signal = &sVal

					if result[origIdx].MACD != nil {
						hVal := *result[origIdx].MACD - sVal
						result[origIdx].Histogram = &hVal
					}
				}
			}
		}
	}

	return result, nil
}
