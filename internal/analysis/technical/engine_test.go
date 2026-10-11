package technical_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"mcp-market/internal/analysis/technical"
)

// Helper to compare float pointers with tolerance
func floatPtrClose(a, b *float64, tol float64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return math.Abs(*a-*b) <= tol
}

func TestCalculateSMA(t *testing.T) {
	prices := []float64{10, 20, 30, 40, 50}
	sma, err := technical.CalculateSMA(prices, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(sma) != 5 {
		t.Fatalf("expected len 5, got %d", len(sma))
	}

	// Warmup indices: 0 and 1 must be nil
	if sma[0] != nil || sma[1] != nil {
		t.Errorf("expected indices 0, 1 to be nil, got %v, %v", sma[0], sma[1])
	}

	// Index 2: (10 + 20 + 30) / 3 = 20.0
	if sma[2] == nil || math.Abs(*sma[2]-20.0) > 1e-6 {
		t.Errorf("expected sma[2] = 20.0, got %v", sma[2])
	}
	// Index 3: (20 + 30 + 40) / 3 = 30.0
	if sma[3] == nil || math.Abs(*sma[3]-30.0) > 1e-6 {
		t.Errorf("expected sma[3] = 30.0, got %v", sma[3])
	}
	// Index 4: (30 + 40 + 50) / 3 = 40.0
	if sma[4] == nil || math.Abs(*sma[4]-40.0) > 1e-6 {
		t.Errorf("expected sma[4] = 40.0, got %v", sma[4])
	}

	// Insufficient data
	shortSMA, err := technical.CalculateSMA([]float64{10, 20}, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range shortSMA {
		if v != nil {
			t.Errorf("expected nil for insufficient data, got %v at index %d", v, i)
		}
	}

	// Invalid period
	_, err = technical.CalculateSMA(prices, 0)
	if err == nil {
		t.Errorf("expected error for period 0")
	}
}

func TestCalculateEMA(t *testing.T) {
	prices := []float64{2.0, 4.0, 6.0, 8.0, 10.0}
	// n = 3:
	// seed at index 2 (SMA of first 3): (2 + 4 + 6) / 3 = 4.0
	// multiplier k = 2 / (3 + 1) = 0.5
	// index 3: (8 - 4) * 0.5 + 4 = 6.0
	// index 4: (10 - 6) * 0.5 + 6 = 8.0
	ema, err := technical.CalculateEMA(prices, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ema[0] != nil || ema[1] != nil {
		t.Errorf("expected indices 0, 1 to be nil")
	}
	if ema[2] == nil || math.Abs(*ema[2]-4.0) > 1e-6 {
		t.Errorf("expected ema[2] = 4.0, got %v", ema[2])
	}
	if ema[3] == nil || math.Abs(*ema[3]-6.0) > 1e-6 {
		t.Errorf("expected ema[3] = 6.0, got %v", ema[3])
	}
	if ema[4] == nil || math.Abs(*ema[4]-8.0) > 1e-6 {
		t.Errorf("expected ema[4] = 8.0, got %v", ema[4])
	}
}

func TestCalculateRSI_EdgeCases(t *testing.T) {
	// 1. Flat market: prices remain unchanged
	flatPrices := make([]float64, 20)
	for i := range flatPrices {
		flatPrices[i] = 1000.0
	}
	rsiFlat, err := technical.CalculateRSI(flatPrices, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rsiFlat[14] == nil || math.Abs(*rsiFlat[14]-50.0) > 1e-6 {
		t.Errorf("expected RSI for flat market to be exactly 50.0, got %v", rsiFlat[14])
	}

	// 2. Pure uptrend: prices strictly increase
	upPrices := make([]float64, 20)
	for i := range upPrices {
		upPrices[i] = float64(1000 + i*10)
	}
	rsiUp, err := technical.CalculateRSI(upPrices, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rsiUp[14] == nil || math.Abs(*rsiUp[14]-100.0) > 1e-6 {
		t.Errorf("expected RSI for pure uptrend to be exactly 100.0, got %v", rsiUp[14])
	}

	// 3. Pure downtrend: prices strictly decrease
	downPrices := make([]float64, 20)
	for i := range downPrices {
		downPrices[i] = float64(2000 - i*10)
	}
	rsiDown, err := technical.CalculateRSI(downPrices, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rsiDown[14] == nil || math.Abs(*rsiDown[14]-0.0) > 1e-6 {
		t.Errorf("expected RSI for pure downtrend to be exactly 0.0, got %v", rsiDown[14])
	}

	// 4. Insufficient data
	shortRSI, err := technical.CalculateRSI([]float64{10, 20, 30}, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range shortRSI {
		if v != nil {
			t.Errorf("expected nil for warm-up index %d, got %v", i, v)
		}
	}
}

func TestCalculateRSI_KnownValues(t *testing.T) {
	// 15 prices (14 changes)
	prices := []float64{
		44.34, 44.09, 44.15, 43.61, 44.33, 44.83, 45.10, 45.42,
		45.84, 46.08, 45.89, 46.03, 45.61, 46.28, 46.28,
	}

	rsi, err := technical.CalculateRSI(prices, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// At index 14, RSI should be around 70.46
	if rsi[14] == nil {
		t.Fatalf("expected rsi[14] to be calculated")
	}
	if *rsi[14] < 68.0 || *rsi[14] > 72.0 {
		t.Errorf("expected RSI around 70.5, got %f", *rsi[14])
	}
}

func TestCalculateBollingerBands(t *testing.T) {
	prices := []float64{
		10, 11, 12, 11, 10, 11, 12, 11, 10, 11,
		12, 11, 10, 11, 12, 11, 10, 11, 12, 11,
	}
	bb, err := technical.CalculateBollingerBands(prices, 20, 2.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bb[0].Upper != nil || bb[18].Upper != nil {
		t.Errorf("expected nil for warmup bars")
	}

	last := bb[19]
	if last.Middle == nil || last.Upper == nil || last.Lower == nil {
		t.Fatalf("expected calculated bollinger bands at index 19")
	}

	if *last.Upper < *last.Middle || *last.Lower > *last.Middle {
		t.Errorf("invalid band structure: Upper=%v, Middle=%v, Lower=%v", *last.Upper, *last.Middle, *last.Lower)
	}

	if last.PercentB == nil {
		t.Errorf("expected non-nil percent_b")
	}
}

func TestCalculateATR(t *testing.T) {
	candles := make([]technical.Candle, 20)
	for i := range candles {
		candles[i] = technical.Candle{
			High:  105,
			Low:   95,
			Close: 100,
		}
	}

	atr, err := technical.CalculateATR(candles, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if atr[13] != nil {
		t.Errorf("expected atr[13] to be nil")
	}
	if atr[14] == nil {
		t.Fatalf("expected atr[14] to be calculated")
	}
	// Constant True Range is 10.0 (High 105 - Low 95)
	if math.Abs(*atr[14]-10.0) > 1e-6 {
		t.Errorf("expected ATR = 10.0, got %v", *atr[14])
	}
}

func TestCalculateMACD(t *testing.T) {
	// Generate 40 prices
	prices := make([]float64, 40)
	for i := range prices {
		prices[i] = 100.0 + float64(i)*2.0
	}

	macd, err := technical.CalculateMACD(prices, 12, 26, 9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// slow - 1 = 25: MACD line should appear at index 25
	if macd[24].MACD != nil {
		t.Errorf("expected macd[24].MACD to be nil")
	}
	if macd[25].MACD == nil {
		t.Errorf("expected macd[25].MACD to be calculated")
	}

	// Signal line requires 9 MACD points: index 25 + 9 - 1 = 33
	if macd[32].Signal != nil {
		t.Errorf("expected macd[32].Signal to be nil")
	}
	if macd[33].Signal == nil {
		t.Errorf("expected macd[33].Signal to be calculated")
	}
	if macd[33].Histogram == nil {
		t.Errorf("expected macd[33].Histogram to be calculated")
	}
}

func TestValidateAndSortCandles(t *testing.T) {
	// Raw candles delivered descending (newest first)
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)

	descending := []technical.Candle{
		{Date: "2026-01-03", DateRaw: 20260103, Time: t3, Close: 130},
		{Date: "2026-01-02", DateRaw: 20260102, Time: t2, Close: 120},
		{Date: "2026-01-01", DateRaw: 20260101, Time: t1, Close: 110},
	}

	sorted, err := technical.ValidateAndSortCandles(descending)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sorted[0].Date != "2026-01-01" || sorted[2].Date != "2026-01-03" {
		t.Errorf("expected ascending order, got %s -> %s", sorted[0].Date, sorted[2].Date)
	}

	// Test duplicate dates
	duplicates := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Time: t1, Close: 110},
		{Date: "2026-01-01", DateRaw: 20260101, Time: t1, Close: 115},
	}
	_, err = technical.ValidateAndSortCandles(duplicates)
	if err == nil {
		t.Errorf("expected error for duplicate dates")
	}

	// Test zero or negative price
	invalidPrice := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Time: t1, Close: 0},
	}
	_, err = technical.ValidateAndSortCandles(invalidPrice)
	if err == nil {
		t.Errorf("expected error for non-positive close price")
	}
}

func TestNoFutureLeakage(t *testing.T) {
	// Create 50 candles
	candles := make([]technical.Candle, 50)
	for i := range candles {
		candles[i] = technical.Candle{
			Date:    fmt.Sprintf("2026-01-%02d", i+1),
			DateRaw: 20260100 + i + 1,
			High:    100 + float64(i)*2,
			Low:     90 + float64(i)*2,
			Close:   95 + float64(i)*2,
			Volume:  1000 + int64(i)*50,
		}
	}

	cfg := technical.DefaultConfig()

	// Run analysis on first 40 candles
	result40, err := technical.RunAnalysis("FOOLAD", "12345", candles[:40], cfg)
	if err != nil {
		t.Fatalf("unexpected error on 40 candles: %v", err)
	}

	// Run analysis on full 50 candles
	result50, err := technical.RunAnalysis("FOOLAD", "12345", candles, cfg)
	if err != nil {
		t.Fatalf("unexpected error on 50 candles: %v", err)
	}

	// Compare indicator values at index 39 (candle 40) in both results
	val40 := result40.Latest // index 39
	// In result50, RecentSeries contains indices 35..49 (15 bars). Index 39 is at offset 39 - 35 = 4
	val50Recent := result50.RecentSeries[4]

	if val40.Date != val50Recent.Date {
		t.Fatalf("date mismatch: val40=%s, val50Recent=%s", val40.Date, val50Recent.Date)
	}

	// Assert ZERO future leakage across all indicators
	if !floatPtrClose(val40.RSI, val50Recent.RSI, 1e-12) {
		t.Errorf("future leakage detected in RSI: val40=%v, val50=%v", *val40.RSI, *val50Recent.RSI)
	}
	if !floatPtrClose(val40.SMA["sma_20"], val50Recent.SMA["sma_20"], 1e-12) {
		t.Errorf("future leakage detected in SMA_20: val40=%v, val50=%v", *val40.SMA["sma_20"], *val50Recent.SMA["sma_20"])
	}
	if !floatPtrClose(val40.EMA["ema_12"], val50Recent.EMA["ema_12"], 1e-12) {
		t.Errorf("future leakage detected in EMA_12: val40=%v, val50=%v", *val40.EMA["ema_12"], *val50Recent.EMA["ema_12"])
	}
	if !floatPtrClose(val40.BollingerBands.Upper, val50Recent.BollingerBands.Upper, 1e-12) {
		t.Errorf("future leakage detected in Bollinger Bands Upper: val40=%v, val50=%v", *val40.BollingerBands.Upper, *val50Recent.BollingerBands.Upper)
	}
	if !floatPtrClose(val40.BollingerBands.Middle, val50Recent.BollingerBands.Middle, 1e-12) {
		t.Errorf("future leakage detected in Bollinger Bands Middle: val40=%v, val50=%v", *val40.BollingerBands.Middle, *val50Recent.BollingerBands.Middle)
	}
	if !floatPtrClose(val40.BollingerBands.Lower, val50Recent.BollingerBands.Lower, 1e-12) {
		t.Errorf("future leakage detected in Bollinger Bands Lower: val40=%v, val50=%v", *val40.BollingerBands.Lower, *val50Recent.BollingerBands.Lower)
	}
	if !floatPtrClose(val40.BollingerBands.BandWidth, val50Recent.BollingerBands.BandWidth, 1e-12) {
		t.Errorf("future leakage detected in Bollinger Bands BandWidth")
	}
	if !floatPtrClose(val40.BollingerBands.PercentB, val50Recent.BollingerBands.PercentB, 1e-12) {
		t.Errorf("future leakage detected in Bollinger Bands PercentB")
	}
	if !floatPtrClose(val40.MACD.MACD, val50Recent.MACD.MACD, 1e-12) {
		t.Errorf("future leakage detected in MACD line")
	}
	if !floatPtrClose(val40.MACD.Signal, val50Recent.MACD.Signal, 1e-12) {
		t.Errorf("future leakage detected in MACD signal line")
	}
	if !floatPtrClose(val40.MACD.Histogram, val50Recent.MACD.Histogram, 1e-12) {
		t.Errorf("future leakage detected in MACD histogram")
	}
	if !floatPtrClose(val40.ATR, val50Recent.ATR, 1e-12) {
		t.Errorf("future leakage detected in ATR: val40=%v, val50=%v", *val40.ATR, *val50Recent.ATR)
	}
	if val40.Volume.CurrentVolume != val50Recent.Volume.CurrentVolume {
		t.Errorf("future leakage detected in CurrentVolume")
	}
	if !floatPtrClose(val40.Volume.AverageVolume, val50Recent.Volume.AverageVolume, 1e-12) {
		t.Errorf("future leakage detected in AverageVolume")
	}
	if !floatPtrClose(val40.Volume.VolumeRatio, val50Recent.Volume.VolumeRatio, 1e-12) {
		t.Errorf("future leakage detected in VolumeRatio")
	}
	if !floatPtrClose(val40.PriceChangePercent, val50Recent.PriceChangePercent, 1e-12) {
		t.Errorf("future leakage detected in PriceChangePercent")
	}
}

func TestInsufficientDataAndWarmup(t *testing.T) {
	// Provide only 5 candles
	candles := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: 100, High: 105, Low: 95, Volume: 1000},
		{Date: "2026-01-02", DateRaw: 20260102, Close: 102, High: 106, Low: 98, Volume: 1200},
		{Date: "2026-01-03", DateRaw: 20260103, Close: 101, High: 104, Low: 99, Volume: 1100},
		{Date: "2026-01-04", DateRaw: 20260104, Close: 105, High: 108, Low: 100, Volume: 1500},
		{Date: "2026-01-05", DateRaw: 20260105, Close: 104, High: 107, Low: 102, Volume: 1300},
	}

	cfg := technical.DefaultConfig()
	result, err := technical.RunAnalysis("KAVEH", "54321", candles, cfg)
	if err != nil {
		t.Fatalf("unexpected error for 5 candles: %v", err)
	}

	if result.CandleCount != 5 {
		t.Errorf("expected 5 candles, got %d", result.CandleCount)
	}

	// RSI(14), SMA(20), BB(20), MACD(12,26,9) should all be nil in latest summary
	if result.Latest.RSI != nil {
		t.Errorf("expected RSI to be nil for 5 candles, got %v", *result.Latest.RSI)
	}
	if result.Latest.BollingerBands.Upper != nil {
		t.Errorf("expected Bollinger Bands to be nil for 5 candles")
	}
	if result.Latest.MACD.MACD != nil {
		t.Errorf("expected MACD to be nil for 5 candles")
	}
	if result.Latest.SMA["sma_20"] != nil {
		t.Errorf("expected SMA_20 to be nil for 5 candles")
	}

	// Warmup notes must contain explanations
	if len(result.WarmupNotes) == 0 {
		t.Errorf("expected warmup notes explaining insufficient data")
	}
}

func TestInvalidConfigurations(t *testing.T) {
	candles := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: 100, High: 105, Low: 95, Volume: 1000},
		{Date: "2026-01-02", DateRaw: 20260102, Close: 102, High: 106, Low: 98, Volume: 1200},
	}

	// 1. MACD fast >= slow
	cfg := technical.DefaultConfig()
	cfg.MACDFast = 26
	cfg.MACDSlow = 12
	_, err := technical.RunAnalysis("TEST", "001", candles, cfg)
	if err == nil {
		t.Errorf("expected error when MACD fast >= slow")
	}

	// 2. RSI period <= 0
	cfg2 := technical.DefaultConfig()
	cfg2.RSIPeriod = 0
	_, err = technical.RunAnalysis("TEST", "001", candles, cfg2)
	if err == nil {
		t.Errorf("expected error when RSI period <= 0")
	}

	// 3. BB std dev multiplier <= 0
	cfg3 := technical.DefaultConfig()
	cfg3.BBStdDevMult = -1.0
	_, err = technical.RunAnalysis("TEST", "001", candles, cfg3)
	if err == nil {
		t.Errorf("expected error when BB std dev <= 0")
	}
}

func TestIndependentMath_ReferenceCalculations(t *testing.T) {
	// 1. Independent exact SMA(3) verification
	// Prices: [12.5, 14.5, 18.0, 15.0, 20.0]
	// Expected:
	// index 2: (12.5 + 14.5 + 18.0) / 3 = 15.0
	// index 3: (14.5 + 18.0 + 15.0) / 3 = 15.833333333333334
	// index 4: (18.0 + 15.0 + 20.0) / 3 = 17.666666666666668
	smaPrices := []float64{12.5, 14.5, 18.0, 15.0, 20.0}
	sma, err := technical.CalculateSMA(smaPrices, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sma[2] == nil || math.Abs(*sma[2]-15.0) > 1e-12 {
		t.Errorf("SMA[2] = %v, want 15.0", sma[2])
	}
	if sma[3] == nil || math.Abs(*sma[3]-(47.5/3.0)) > 1e-12 {
		t.Errorf("SMA[3] = %v, want %v", sma[3], 47.5/3.0)
	}
	if sma[4] == nil || math.Abs(*sma[4]-(53.0/3.0)) > 1e-12 {
		t.Errorf("SMA[4] = %v, want %v", sma[4], 53.0/3.0)
	}

	// 2. Independent exact EMA(3) verification
	// Prices: [10, 11, 12, 13, 14, 15]
	// alpha = 2 / (3 + 1) = 0.5
	// Seed at index 2: (10 + 11 + 12) / 3 = 11.0
	// index 3: 13 * 0.5 + 11 * 0.5 = 12.0
	// index 4: 14 * 0.5 + 12 * 0.5 = 13.0
	// index 5: 15 * 0.5 + 13 * 0.5 = 14.0
	emaPrices := []float64{10, 11, 12, 13, 14, 15}
	ema, err := technical.CalculateEMA(emaPrices, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ema[2] == nil || math.Abs(*ema[2]-11.0) > 1e-12 {
		t.Errorf("EMA[2] = %v, want 11.0", ema[2])
	}
	if ema[3] == nil || math.Abs(*ema[3]-12.0) > 1e-12 {
		t.Errorf("EMA[3] = %v, want 12.0", ema[3])
	}
	if ema[4] == nil || math.Abs(*ema[4]-13.0) > 1e-12 {
		t.Errorf("EMA[4] = %v, want 13.0", ema[4])
	}
	if ema[5] == nil || math.Abs(*ema[5]-14.0) > 1e-12 {
		t.Errorf("EMA[5] = %v, want 14.0", ema[5])
	}

	// 3. Independent exact Wilder's RSI(14) verification
	// Hand-calculated benchmark with 16 prices:
	rsiPrices := []float64{
		100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 111, 110, 112, 114, 113, 115,
	}
	// First 14 changes (index 1 to 14): 9 gains of 2.0 (sum=18.0), 5 losses of 1.0 (sum=5.0)
	// AvgGain = 18/14, AvgLoss = 5/14, RS = 18/5 = 3.6
	// RSI[14] = 100 - (100 / (1 + 3.6)) = 100 - 500/23 = 78.26086956521739
	// Bar 15: price=115, gain=2, loss=0
	// AvgGain[15] = (18/14 * 13 + 2)/14 = 262/196
	// AvgLoss[15] = (5/14 * 13 + 0)/14 = 65/196
	// RS[15] = 262 / 65
	// RSI[15] = 100 - (100 / (1 + 262/65)) = 100 - 6500/327 = 80.1223241590214
	rsi, err := technical.CalculateRSI(rsiPrices, 14)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantRSI14 := 100.0 - (500.0 / 23.0)
	if rsi[14] == nil || math.Abs(*rsi[14]-wantRSI14) > 1e-10 {
		t.Errorf("RSI[14] = %v, want %v", *rsi[14], wantRSI14)
	}
	wantRSI15 := 100.0 - (6500.0 / 327.0)
	if rsi[15] == nil || math.Abs(*rsi[15]-wantRSI15) > 1e-10 {
		t.Errorf("RSI[15] = %v, want %v", *rsi[15], wantRSI15)
	}

	// 4. Independent exact MACD(3, 5, 3) verification
	macdPrices := []float64{10, 12, 14, 16, 18, 20, 22, 24, 26, 28}
	macd, err := technical.CalculateMACD(macdPrices, 3, 5, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// At index 6 (candle 7):
	// FastEMA[6] = 20.0, SlowEMA[6] = 18.0 => MACD line = 2.0
	// Signal line seed at index 6 = (2.0 + 2.0 + 2.0) / 3 = 2.0
	// Histogram = 2.0 - 2.0 = 0.0
	if macd[6].MACD == nil || math.Abs(*macd[6].MACD-2.0) > 1e-12 {
		t.Errorf("MACD line at index 6 = %v, want 2.0", macd[6].MACD)
	}
	if macd[6].Signal == nil || math.Abs(*macd[6].Signal-2.0) > 1e-12 {
		t.Errorf("MACD signal at index 6 = %v, want 2.0", macd[6].Signal)
	}
	if macd[6].Histogram == nil || math.Abs(*macd[6].Histogram-0.0) > 1e-12 {
		t.Errorf("MACD histogram at index 6 = %v, want 0.0", macd[6].Histogram)
	}

	// 5. Independent exact Bollinger Bands(4, 2.0) verification
	// Prices: [10, 20, 10, 20, 10]
	// Index 3 window: [10, 20, 10, 20] => Mean=15, Var=25, Std=5
	// Upper = 25, Lower = 5, BandWidth = 133.33333333333334%, %B = (20-5)/20 = 0.75
	// Index 4 window: [20, 10, 20, 10] => Mean=15, Upper=25, Lower=5, %B = (10-5)/20 = 0.25
	bbPrices := []float64{10, 20, 10, 20, 10}
	bb, err := technical.CalculateBollingerBands(bbPrices, 4, 2.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bb[3].Middle == nil || math.Abs(*bb[3].Middle-15.0) > 1e-12 {
		t.Errorf("BB[3].Middle = %v, want 15.0", bb[3].Middle)
	}
	if bb[3].Upper == nil || math.Abs(*bb[3].Upper-25.0) > 1e-12 {
		t.Errorf("BB[3].Upper = %v, want 25.0", bb[3].Upper)
	}
	if bb[3].Lower == nil || math.Abs(*bb[3].Lower-5.0) > 1e-12 {
		t.Errorf("BB[3].Lower = %v, want 5.0", bb[3].Lower)
	}
	if bb[3].BandWidth == nil || math.Abs(*bb[3].BandWidth-(2000.0/15.0)) > 1e-12 {
		t.Errorf("BB[3].BandWidth = %v, want %v", bb[3].BandWidth, 2000.0/15.0)
	}
	if bb[3].PercentB == nil || math.Abs(*bb[3].PercentB-0.75) > 1e-12 {
		t.Errorf("BB[3].PercentB = %v, want 0.75", bb[3].PercentB)
	}
	if bb[4].PercentB == nil || math.Abs(*bb[4].PercentB-0.25) > 1e-12 {
		t.Errorf("BB[4].PercentB = %v, want 0.25", bb[4].PercentB)
	}

	// 6. Independent exact ATR(3) verification with price gap
	// C0: H=12, L=10, C=11
	// C1: H=14, L=11, C=13 => TR1 = 3
	// C2: H=15, L=12, C=14 => TR2 = 3
	// C3: H=16, L=13, C=15 => TR3 = 3 => Initial ATR[3] = 3.0
	// C4: H=20, L=18, C=19 => TR4 = max(2, |20-15|=5, |18-15|=3) = 5.0
	// ATR[4] = (3.0 * 2 + 5.0) / 3 = 11/3 = 3.6666666666666665
	atrCandles := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, High: 12, Low: 10, Close: 11},
		{Date: "2026-01-02", DateRaw: 20260102, High: 14, Low: 11, Close: 13},
		{Date: "2026-01-03", DateRaw: 20260103, High: 15, Low: 12, Close: 14},
		{Date: "2026-01-04", DateRaw: 20260104, High: 16, Low: 13, Close: 15},
		{Date: "2026-01-05", DateRaw: 20260105, High: 20, Low: 18, Close: 19},
	}
	atr, err := technical.CalculateATR(atrCandles, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atr[3] == nil || math.Abs(*atr[3]-3.0) > 1e-12 {
		t.Errorf("ATR[3] = %v, want 3.0", atr[3])
	}
	if atr[4] == nil || math.Abs(*atr[4]-(11.0/3.0)) > 1e-12 {
		t.Errorf("ATR[4] = %v, want %v", atr[4], 11.0/3.0)
	}
}

func TestCandleValidation_StrictIntegrity(t *testing.T) {
	// 1. NaN Close price must be rejected
	nanCandle := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: math.NaN(), High: 100, Low: 90},
	}
	if _, err := technical.ValidateAndSortCandles(nanCandle); err == nil {
		t.Errorf("expected error for NaN Close price")
	}

	// 2. +Inf Close price must be rejected
	infCandle := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: math.Inf(1), High: 100, Low: 90},
	}
	if _, err := technical.ValidateAndSortCandles(infCandle); err == nil {
		t.Errorf("expected error for +Inf Close price")
	}

	// 3. High < Low must be rejected
	highLowCandle := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: 95, High: 90, Low: 100},
	}
	if _, err := technical.ValidateAndSortCandles(highLowCandle); err == nil {
		t.Errorf("expected error when High < Low")
	}

	// 4. Negative volume must be rejected
	negVolCandle := []technical.Candle{
		{Date: "2026-01-01", DateRaw: 20260101, Close: 100, High: 105, Low: 95, Volume: -500},
	}
	if _, err := technical.ValidateAndSortCandles(negVolCandle); err == nil {
		t.Errorf("expected error for negative volume")
	}

	// 5. Missing date information must be rejected
	missingDate := []technical.Candle{
		{Close: 100, High: 105, Low: 95},
	}
	if _, err := technical.ValidateAndSortCandles(missingDate); err == nil {
		t.Errorf("expected error for missing date")
	}
}

func TestCalculateVolumeAnalysis_Deterministic(t *testing.T) {
	// 1. Period <= 0 error check
	candles := []technical.Candle{
		{Volume: 1000}, {Volume: 2000}, {Volume: 3000}, {Volume: 4000}, {Volume: 5000},
	}
	if _, err := technical.CalculateVolumeAnalysis(candles, 0); err == nil {
		t.Errorf("expected error for period 0")
	}

	// 2. Insufficient data (period > len)
	resShort, err := technical.CalculateVolumeAnalysis(candles[:2], 3)
	if err != nil {
		t.Fatalf("unexpected error for short data: %v", err)
	}
	if len(resShort) != 2 || resShort[0].AverageVolume != nil || resShort[1].AverageVolume != nil {
		t.Errorf("expected warmup nil for insufficient volume data")
	}

	// 3. Exact deterministic math (period = 3)
	res, err := technical.CalculateVolumeAnalysis(candles, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 5 {
		t.Fatalf("expected 5 results, got %d", len(res))
	}

	// Index 0, 1 warmup
	if res[0].AverageVolume != nil || res[1].AverageVolume != nil {
		t.Errorf("expected warmup indices to have nil AverageVolume")
	}

	// Index 2: (1000 + 2000 + 3000) / 3 = 2000.0, Ratio = 3000 / 2000 = 1.5
	if res[2].AverageVolume == nil || math.Abs(*res[2].AverageVolume-2000.0) > 1e-12 {
		t.Errorf("res[2].AverageVolume = %v, want 2000.0", res[2].AverageVolume)
	}
	if res[2].VolumeRatio == nil || math.Abs(*res[2].VolumeRatio-1.5) > 1e-12 {
		t.Errorf("res[2].VolumeRatio = %v, want 1.5", res[2].VolumeRatio)
	}

	// Index 3: (2000 + 3000 + 4000) / 3 = 3000.0, Ratio = 4000 / 3000 = 4/3
	if res[3].AverageVolume == nil || math.Abs(*res[3].AverageVolume-3000.0) > 1e-12 {
		t.Errorf("res[3].AverageVolume = %v, want 3000.0", res[3].AverageVolume)
	}
	if res[3].VolumeRatio == nil || math.Abs(*res[3].VolumeRatio-(4.0/3.0)) > 1e-12 {
		t.Errorf("res[3].VolumeRatio = %v, want %v", res[3].VolumeRatio, 4.0/3.0)
	}

	// Index 4: (3000 + 4000 + 5000) / 3 = 4000.0, Ratio = 5000 / 4000 = 1.25
	if res[4].AverageVolume == nil || math.Abs(*res[4].AverageVolume-4000.0) > 1e-12 {
		t.Errorf("res[4].AverageVolume = %v, want 4000.0", res[4].AverageVolume)
	}
	if res[4].VolumeRatio == nil || math.Abs(*res[4].VolumeRatio-1.25) > 1e-12 {
		t.Errorf("res[4].VolumeRatio = %v, want 1.25", res[4].VolumeRatio)
	}
}

func TestCalculatePriceChangePercent_EdgeCases(t *testing.T) {
	// Empty input
	empty := technical.CalculatePriceChangePercent(nil)
	if len(empty) != 0 {
		t.Errorf("expected empty result for nil input")
	}

	// Prices with standard changes, negative return, zero price guard
	prices := []float64{100.0, 110.0, 99.0, 0.0, 50.0}
	chgs := technical.CalculatePriceChangePercent(prices)
	if len(chgs) != 5 {
		t.Fatalf("expected 5 results, got %d", len(chgs))
	}

	// Index 0 is always nil (no prior bar)
	if chgs[0] != nil {
		t.Errorf("expected chgs[0] == nil")
	}

	// Index 1: (110 - 100) / 100 * 100 = +10.0%
	if chgs[1] == nil || math.Abs(*chgs[1]-10.0) > 1e-12 {
		t.Errorf("chgs[1] = %v, want 10.0", chgs[1])
	}

	// Index 2: (99 - 110) / 110 * 100 = -10.0%
	if chgs[2] == nil || math.Abs(*chgs[2]-(-10.0)) > 1e-12 {
		t.Errorf("chgs[2] = %v, want -10.0", chgs[2])
	}

	// Index 3: (0 - 99) / 99 * 100 = -100.0%
	if chgs[3] == nil || math.Abs(*chgs[3]-(-100.0)) > 1e-12 {
		t.Errorf("chgs[3] = %v, want -100.0", chgs[3])
	}

	// Index 4: prior price is 0.0 => division by zero guard must yield nil
	if chgs[4] != nil {
		t.Errorf("expected chgs[4] == nil when previous price is zero, got %v", *chgs[4])
	}
}
