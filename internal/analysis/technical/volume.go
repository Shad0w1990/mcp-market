package technical

import (
	"errors"
)

// CalculateVolumeAnalysis computes Volume SMA and Volume Ratio for each candle bar.
// If n <= 0, returns an error.
func CalculateVolumeAnalysis(candles []Candle, n int) ([]*VolumeAnalysis, error) {
	if n <= 0 {
		return nil, errors.New("volume SMA period must be greater than 0")
	}

	result := make([]*VolumeAnalysis, len(candles))
	for i := range result {
		result[i] = &VolumeAnalysis{
			CurrentVolume: candles[i].Volume,
			AverageVolume: nil,
			VolumeRatio:   nil,
		}
	}

	if len(candles) < n {
		return result, nil // Insufficient data for moving average
	}

	var sumVol int64
	for i := 0; i < n; i++ {
		sumVol += candles[i].Volume
	}

	fn := float64(n)
	firstAvg := float64(sumVol) / fn
	result[n-1].AverageVolume = &firstAvg
	if firstAvg > 0 {
		ratio := float64(result[n-1].CurrentVolume) / firstAvg
		result[n-1].VolumeRatio = &ratio
	}

	for i := n; i < len(candles); i++ {
		sumVol += candles[i].Volume - candles[i-n].Volume
		avg := float64(sumVol) / fn
		result[i].AverageVolume = &avg
		if avg > 0 {
			ratio := float64(result[i].CurrentVolume) / avg
			result[i].VolumeRatio = &ratio
		}
	}

	return result, nil
}

// CalculatePriceChangePercent computes period-over-period percentage return.
func CalculatePriceChangePercent(prices []float64) []*float64 {
	result := make([]*float64, len(prices))
	if len(prices) == 0 {
		return result
	}

	result[0] = nil

	for i := 1; i < len(prices); i++ {
		prev := prices[i-1]
		if prev > 0 {
			chg := ((prices[i] - prev) / prev) * 100.0
			result[i] = &chg
		} else {
			result[i] = nil
		}
	}

	return result
}
