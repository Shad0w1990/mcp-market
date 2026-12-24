package backtest

import (
	"math"
	"math/rand"
	"time"

	"mcp-market/internal/analysis/limits"
)

// GenerateRandomWalkUniverse generates synthetic price and volume data for negative control testing.
// It uses a geometric Brownian motion with specified seed for 100% deterministic reproducibility.
// Daily price limits follow the date-dependent TSE schedule (±3% until 2026-12-21, then ±5% for stocks).
func GenerateRandomWalkUniverse(
	symbols []string,
	numDays int,
	startPrice float64,
	annualVolatility float64,
	seed int64,
) map[string][]DailyBar {
	return GenerateRandomWalkUniverseWithProfile(symbols, numDays, startPrice, annualVolatility, seed, limits.ProfileStandard)
}

// GenerateRandomWalkUniverseWithProfile is like GenerateRandomWalkUniverse but applies the
// daily band of the given instrument profile: standard (3% then 5%) or leveraged (3% then 8%).
func GenerateRandomWalkUniverseWithProfile(
	symbols []string,
	numDays int,
	startPrice float64,
	annualVolatility float64,
	seed int64,
	profile limits.Profile,
) map[string][]DailyBar {
	if len(symbols) == 0 {
		symbols = []string{"SYMB_RW_1", "SYMB_RW_2", "SYMB_RW_3", "SYMB_RW_4", "SYMB_RW_5"}
	}
	if numDays <= 0 {
		numDays = 120
	}
	if startPrice <= 0 {
		startPrice = 5000.0 // 5,000 Rials
	}
	if annualVolatility <= 0 {
		annualVolatility = 0.35 // 35% annualized volatility
	}

	rng := rand.New(rand.NewSource(seed))
	dailyVol := annualVolatility / math.Sqrt(TradingDaysPerYear)

	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	universe := make(map[string][]DailyBar, len(symbols))

	sectors := []string{"فلزات اساسی", "خودرو و ساخت قطعات", "شیمیایی", "بانک‌ها و مؤسسات اعتباری", "سرمایه‌گذاری‌ها"}

	for sIdx, sym := range symbols {
		var bars []DailyBar
		currPrice := startPrice * (1.0 + float64(sIdx)*0.1)
		sector := sectors[sIdx%len(sectors)]
		tier := (sIdx % 10) + 1 // Liquidity tier 1 to 10

		for d := 0; d < numDays; d++ {
			dayTime := startDate.AddDate(0, 0, d)
			// Skip weekends (Friday / Thursday in Iran, or Sat/Sun standard)
			dateStr := dayTime.Format("2006-01-02")

			prevClose := currPrice

			// Geometric Brownian shock with 0 drift (pure negative control)
			z := rng.NormFloat64()
			dailyReturn := math.Exp(-0.5*dailyVol*dailyVol+dailyVol*z) - 1.0

			// Enforce the date-dependent daily price band (3% -> 5%/8% from 2026-12-22)
			band := limits.BandPct(dateStr, profile)
			if dailyReturn > band {
				dailyReturn = band
			} else if dailyReturn < -band {
				dailyReturn = -band
			}

			closePrice := math.Round(prevClose*(1.0+dailyReturn)*10.0) / 10.0
			if closePrice < 100.0 {
				closePrice = 100.0
			}

			upperLimit := math.Round(prevClose*(1.0+band)*10.0) / 10.0
			lowerLimit := math.Round(prevClose*(1.0-band)*10.0) / 10.0

			// Generate intraday High, Low, Open
			openPrice := math.Round((prevClose+(closePrice-prevClose)*0.4)*10.0) / 10.0
			highPrice := math.Max(openPrice, closePrice) + math.Abs(rng.NormFloat64()*dailyVol*closePrice*0.5)
			lowPrice := math.Min(openPrice, closePrice) - math.Abs(rng.NormFloat64()*dailyVol*closePrice*0.5)

			if highPrice > upperLimit {
				highPrice = upperLimit
			}
			if lowPrice < lowerLimit {
				lowPrice = lowerLimit
			}

			volume := int64(1_000_000 + rng.Intn(5_000_000))
			tradeValue := float64(volume) * closePrice
			tradesCount := int64(500 + rng.Intn(2000))

			// Synthetic buyer power ratio
			buyerPower := 0.7 + rng.Float64()*0.8 // centered around 1.1

			// Inject occasional suspension (e.g. 2% probability)
			isSuspended := false
			if d > 10 && d%40 == 0 && sIdx == 0 {
				isSuspended = true
				volume = 0
				tradeValue = 0
				tradesCount = 0
				highPrice = prevClose
				lowPrice = prevClose
				openPrice = prevClose
				closePrice = prevClose
			}

			bars = append(bars, DailyBar{
				Date:          dateStr,
				Open:          openPrice,
				High:          highPrice,
				Low:           lowPrice,
				Close:         closePrice,
				PrevClose:     prevClose,
				Volume:        volume,
				Value:         tradeValue,
				TradesCount:   tradesCount,
				IsSuspended:   isSuspended,
				UpperLimit:    upperLimit,
				LowerLimit:    lowerLimit,
				Sector:        sector,
				LiquidityTier: tier,
				CustomMetrics: map[string]float64{
					"buyer_power_ratio": buyerPower,
				},
			})

			currPrice = closePrice
		}

		universe[sym] = bars
	}

	return universe
}

// GenerateSampleUniverse creates a realistic sample universe for default backtesting runs in the UI.
func GenerateSampleUniverse() map[string][]DailyBar {
	symbols := []string{"فولاد", "فملی", "شپنا", "خساپا", "وبملت"}
	return GenerateRandomWalkUniverse(symbols, 180, 4800.0, 0.30, 1337)
}
