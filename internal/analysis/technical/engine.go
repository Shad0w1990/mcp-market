package technical

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"
)

// ValidateAndSortCandles validates raw historical candle records and sorts them chronologically
// ascending (oldest first, newest last) so that indicators compute from past to present without future leakage.
// It detects and rejects duplicate dates, NaN/Inf floats, High < Low, and invalid prices (<= 0).
func ValidateAndSortCandles(raw []Candle) ([]Candle, error) {
	if len(raw) == 0 {
		return nil, errors.New("candle series is empty")
	}

	candles := make([]Candle, len(raw))
	copy(candles, raw)

	// Ensure Time or DateRaw is populated for deterministic sorting, and validate candle data integrity
	for i := range candles {
		c := &candles[i]

		// 1. Validate Close price (must be positive and finite)
		if math.IsNaN(c.Close) || math.IsInf(c.Close, 0) || c.Close <= 0 {
			return nil, fmt.Errorf("candle at index %d has invalid closing price (NaN, Inf, or <= 0): %v", i, c.Close)
		}

		// 2. Validate High & Low if populated
		if math.IsNaN(c.High) || math.IsInf(c.High, 0) || math.IsNaN(c.Low) || math.IsInf(c.Low, 0) {
			return nil, fmt.Errorf("candle at index %d has NaN or Inf in High/Low: High=%v, Low=%v", i, c.High, c.Low)
		}
		if c.High > 0 && c.Low > 0 && c.High < c.Low {
			return nil, fmt.Errorf("candle at index %d has invalid High < Low: High=%v, Low=%v", i, c.High, c.Low)
		}

		// Normalize missing High/Low to Close price if unpopulated
		if c.High <= 0 {
			c.High = c.Close
		}
		if c.Low <= 0 {
			c.Low = c.Close
		}
		if c.Close > c.High {
			c.High = c.Close
		}
		if c.Close < c.Low {
			c.Low = c.Close
		}

		// 3. Validate Volume
		if c.Volume < 0 {
			return nil, fmt.Errorf("candle at index %d has negative volume: %d", i, c.Volume)
		}

		// 4. Validate LastTrade if populated
		if c.LastTrade != 0 && (math.IsNaN(c.LastTrade) || math.IsInf(c.LastTrade, 0) || c.LastTrade < 0) {
			return nil, fmt.Errorf("candle at index %d has invalid LastTrade price: %v", i, c.LastTrade)
		}

		// 5. Validate Date
		if c.DateRaw <= 0 && c.Date == "" && c.Time.IsZero() {
			return nil, fmt.Errorf("candle at index %d has missing date information", i)
		}

		if c.DateRaw > 0 && c.Time.IsZero() {
			strRaw := strconv.Itoa(c.DateRaw)
			if len(strRaw) == 8 {
				parsed, err := time.Parse("20060102", strRaw)
				if err == nil {
					c.Time = parsed
				}
			}
		}
		if c.Time.IsZero() && c.Date != "" {
			parsed, err := time.Parse("2006-01-02", c.Date)
			if err == nil {
				c.Time = parsed
			}
		}
	}

	// Sort chronologically ascending
	sort.Slice(candles, func(i, j int) bool {
		if !candles[i].Time.IsZero() && !candles[j].Time.IsZero() {
			return candles[i].Time.Before(candles[j].Time)
		}
		if candles[i].DateRaw > 0 && candles[j].DateRaw > 0 {
			return candles[i].DateRaw < candles[j].DateRaw
		}
		return candles[i].Date < candles[j].Date
	})

	// Detect duplicate dates and ensure strict monotonicity
	seenDates := make(map[string]bool)
	for i, c := range candles {
		dateKey := c.Date
		if dateKey == "" && c.DateRaw > 0 {
			dateKey = strconv.Itoa(c.DateRaw)
		}
		if dateKey == "" && !c.Time.IsZero() {
			dateKey = c.Time.Format("2006-01-02")
		}
		if dateKey != "" {
			if seenDates[dateKey] {
				return nil, fmt.Errorf("duplicate trading date found in candle series: %s (index %d)", dateKey, i)
			}
			seenDates[dateKey] = true
		}
	}

	return candles, nil
}

// RunAnalysis executes the technical analysis engine on a series of validated candles.
func RunAnalysis(symbol, insCode string, rawCandles []Candle, cfg IndicatorConfig) (*AnalysisResult, error) {
	candles, err := ValidateAndSortCandles(rawCandles)
	if err != nil {
		return nil, fmt.Errorf("candle validation failed: %w", err)
	}

	n := len(candles)
	if n == 0 {
		return nil, errors.New("no valid candles provided")
	}

	// Validate config parameters
	if cfg.RSIPeriod <= 0 {
		return nil, errors.New("invalid RSI period: must be > 0")
	}
	if cfg.MACDFast <= 0 || cfg.MACDSlow <= 0 || cfg.MACDSignal <= 0 || cfg.MACDFast >= cfg.MACDSlow {
		return nil, errors.New("invalid MACD periods: fast, slow, and signal must be > 0 and fast < slow")
	}
	if cfg.BBPeriod <= 0 || cfg.BBStdDevMult <= 0 {
		return nil, errors.New("invalid Bollinger Bands period or multiplier")
	}
	if cfg.ATRPeriod <= 0 {
		return nil, errors.New("invalid ATR period: must be > 0")
	}
	if cfg.VolumeSMAPeriod <= 0 {
		return nil, errors.New("invalid volume SMA period: must be > 0")
	}

	// Extract price series based on requested source
	prices := make([]float64, n)
	for i, c := range candles {
		if cfg.PriceSource == "last_trade" && c.LastTrade > 0 {
			prices[i] = c.LastTrade
		} else {
			prices[i] = c.Close
		}
	}

	var warmupNotes []string

	// 1. SMA calculations
	smaResults := make(map[string][]*float64)
	for _, p := range cfg.SMAPeriods {
		if p <= 0 {
			continue
		}
		key := fmt.Sprintf("sma_%d", p)
		vals, err := CalculateSMA(prices, p)
		if err != nil {
			return nil, fmt.Errorf("SMA calculation failed for period %d: %w", p, err)
		}
		smaResults[key] = vals
		if n < p {
			warmupNotes = append(warmupNotes, fmt.Sprintf("SMA(%d) is in warm-up (requires %d candles, got %d)", p, p, n))
		}
	}

	// 2. EMA calculations
	emaResults := make(map[string][]*float64)
	for _, p := range cfg.EMAPeriods {
		if p <= 0 {
			continue
		}
		key := fmt.Sprintf("ema_%d", p)
		vals, err := CalculateEMA(prices, p)
		if err != nil {
			return nil, fmt.Errorf("EMA calculation failed for period %d: %w", p, err)
		}
		emaResults[key] = vals
		if n < p {
			warmupNotes = append(warmupNotes, fmt.Sprintf("EMA(%d) is in warm-up (requires %d candles, got %d)", p, p, n))
		}
	}

	// 3. RSI calculation
	rsiVals, err := CalculateRSI(prices, cfg.RSIPeriod)
	if err != nil {
		return nil, fmt.Errorf("RSI calculation failed: %w", err)
	}
	if n < cfg.RSIPeriod+1 {
		warmupNotes = append(warmupNotes, fmt.Sprintf("RSI(%d) is in warm-up (requires %d candles, got %d)", cfg.RSIPeriod, cfg.RSIPeriod+1, n))
	}

	// 4. MACD calculation
	macdVals, err := CalculateMACD(prices, cfg.MACDFast, cfg.MACDSlow, cfg.MACDSignal)
	if err != nil {
		return nil, fmt.Errorf("MACD calculation failed: %w", err)
	}
	minMACD := cfg.MACDSlow + cfg.MACDSignal - 1
	if n < minMACD {
		warmupNotes = append(warmupNotes, fmt.Sprintf("MACD(%d,%d,%d) is in warm-up (requires %d candles for signal line, got %d)", cfg.MACDFast, cfg.MACDSlow, cfg.MACDSignal, minMACD, n))
	}

	// 5. Bollinger Bands calculation
	bbVals, err := CalculateBollingerBands(prices, cfg.BBPeriod, cfg.BBStdDevMult)
	if err != nil {
		return nil, fmt.Errorf("Bollinger Bands calculation failed: %w", err)
	}
	if n < cfg.BBPeriod {
		warmupNotes = append(warmupNotes, fmt.Sprintf("BollingerBands(%d) is in warm-up (requires %d candles, got %d)", cfg.BBPeriod, cfg.BBPeriod, n))
	}

	// 6. ATR calculation
	atrVals, err := CalculateATR(candles, cfg.ATRPeriod)
	if err != nil {
		return nil, fmt.Errorf("ATR calculation failed: %w", err)
	}
	if n < cfg.ATRPeriod+1 {
		warmupNotes = append(warmupNotes, fmt.Sprintf("ATR(%d) is in warm-up (requires %d candles, got %d)", cfg.ATRPeriod, cfg.ATRPeriod+1, n))
	}

	// 7. Volume Analysis
	volVals, err := CalculateVolumeAnalysis(candles, cfg.VolumeSMAPeriod)
	if err != nil {
		return nil, fmt.Errorf("volume analysis calculation failed: %w", err)
	}
	if n < cfg.VolumeSMAPeriod {
		warmupNotes = append(warmupNotes, fmt.Sprintf("VolumeSMA(%d) is in warm-up (requires %d candles, got %d)", cfg.VolumeSMAPeriod, cfg.VolumeSMAPeriod, n))
	}

	// 8. Period-over-period price changes
	priceChanges := CalculatePriceChangePercent(prices)

	// Build Latest Summary (at index n-1)
	lastIdx := n - 1
	lastCandle := candles[lastIdx]

	latestSMA := make(map[string]*float64)
	for k, arr := range smaResults {
		latestSMA[k] = arr[lastIdx]
	}

	latestEMA := make(map[string]*float64)
	for k, arr := range emaResults {
		latestEMA[k] = arr[lastIdx]
	}

	latest := LatestSummary{
		Date:               lastCandle.Date,
		DateShamsi:         lastCandle.DateShamsi,
		Close:              lastCandle.Close,
		PriceChangePercent: priceChanges[lastIdx],
		SMA:                latestSMA,
		EMA:                latestEMA,
		RSI:                rsiVals[lastIdx],
		MACD:               macdVals[lastIdx],
		BollingerBands:     bbVals[lastIdx],
		ATR:                atrVals[lastIdx],
		Volume:             volVals[lastIdx],
	}

	// Build Recent Series (last 15 candles or total available if fewer)
	recentCount := 15
	if n < recentCount {
		recentCount = n
	}
	startRecent := n - recentCount

	recentSeries := make([]BarAnalysis, 0, recentCount)
	for i := startRecent; i < n; i++ {
		c := candles[i]
		barSMA := make(map[string]*float64)
		for k, arr := range smaResults {
			barSMA[k] = arr[i]
		}
		barEMA := make(map[string]*float64)
		for k, arr := range emaResults {
			barEMA[k] = arr[i]
		}

		recentSeries = append(recentSeries, BarAnalysis{
			Date:               c.Date,
			DateShamsi:         c.DateShamsi,
			Close:              c.Close,
			PriceChangePercent: priceChanges[i],
			SMA:                barSMA,
			EMA:                barEMA,
			RSI:                rsiVals[i],
			MACD:               macdVals[i],
			BollingerBands:     bbVals[i],
			ATR:                atrVals[i],
			Volume:             volVals[i],
		})
	}

	// Unadjusted data warning in warmup notes
	warmupNotes = append(warmupNotes, "Data source provides raw unadjusted prices. Corporate actions (splits, capital increases, dividend cashouts) cause price discontinuities in historical data.")

	result := &AnalysisResult{
		Symbol:          symbol,
		InsCode:         insCode,
		CandleCount:     n,
		IsAdjusted:      false,
		PriceSourceUsed: cfg.PriceSource,
		ConfigUsed:      cfg,
		Latest:          latest,
		RecentSeries:    recentSeries,
		WarmupNotes:     warmupNotes,
		Disclaimer:      "محاسبات ارائه‌شده صرفاً مقادیر شاخص‌های تکنیکال بر پایه قیمت‌های خام تاریخی است و به هیچ عنوان سیگنال خرید، فروش یا پیشنهاد سرمایه‌گذاری نمی‌باشد.",
	}

	return result, nil
}
