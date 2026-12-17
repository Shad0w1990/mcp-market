package golden

import (
	"fmt"
	"math"

	"mcp-market/internal/analysis/backtest"
)

// GoldenBacktestRequest specifies parameters for historical backtesting of the Golden Engine.
type GoldenBacktestRequest struct {
	LookbackDays   int      `json:"lookback_days"`   // Number of historical trading sessions to evaluate (e.g. 5, 10)
	HorizonDays    int      `json:"horizon_days"`    // Forward evaluation horizon (1, 3, or 5 days)
	InitialCapital float64  `json:"initial_capital"` // Simulated starting capital in Rials
	FeeModel       backtest.FeeModel `json:"fee_model"`
}

// DefaultGoldenBacktestRequest returns standardized TSE backtest settings.
func DefaultGoldenBacktestRequest() GoldenBacktestRequest {
	return GoldenBacktestRequest{
		LookbackDays:   5,
		HorizonDays:    3,
		InitialCapital: 1_000_000_000, // 1 Billion Rials
		FeeModel:       backtest.DefaultFeeModel(),
	}
}

// HistoricalPickPerformance tracks execution feasibility and subsequent price returns for a picked symbol.
type HistoricalPickPerformance struct {
	Symbol           string  `json:"symbol"`
	CompanyName      string  `json:"company_name"`
	Market           MarketCategory `json:"market"`
	SelectionDate    string  `json:"selection_date"`
	SelectionPrice   float64 `json:"selection_price"`
	IntrinsicValue   float64 `json:"intrinsic_value"`
	MarginOfSafety   float64 `json:"margin_of_safety"`
	IsFillableNextDay bool   `json:"is_fillable_next_day"` // False if next day locked at upper limit with 0 asks
	ExecutionPrice   float64 `json:"execution_price"`
	PriceT1          float64 `json:"price_t1"`
	PriceT3          float64 `json:"price_t3"`
	PriceT5          float64 `json:"price_t5"`
	NetReturn1D      float64 `json:"net_return_1d"` // After TSE transaction fee deduction
	NetReturn3D      float64 `json:"net_return_3d"`
	NetReturn5D      float64 `json:"net_return_5d"`
	IsWin            bool    `json:"is_win"`
}

// HistoricalDayResult encapsulates point-in-time picks and forward verification for one trading session.
type HistoricalDayResult struct {
	Date                string                       `json:"date"`
	EvaluatedCount      int                          `json:"evaluated_count"`
	ExcludedLockedQueue int                          `json:"excluded_locked_queue"`
	TopPicks            []HistoricalPickPerformance  `json:"top_picks"`
	DayBenchmarkReturn  float64                      `json:"day_benchmark_return"`
	DayAverageReturn    float64                      `json:"day_average_return"`
}

// GoldenBacktestSummary aggregates backtest metrics over all evaluated historical sessions.
type GoldenBacktestSummary struct {
	LookbackSessions     int                    `json:"lookback_sessions"`
	TotalPicksEvaluated  int                    `json:"total_picks_evaluated"`
	FillablePicksCount   int                    `json:"fillable_picks_count"`
	FillableSuccessRate  float64                `json:"fillable_success_rate"` // % of picks that were realistically fillable on T+1
	WinRate1D            float64                `json:"win_rate_1d"`           // % of fillable picks with net positive return at T+1
	WinRate3D            float64                `json:"win_rate_3d"`           // % of fillable picks with net positive return at T+3
	WinRate5D            float64                `json:"win_rate_5d"`           // % of fillable picks with net positive return at T+5
	AverageNetReturn1D   float64                `json:"average_net_return_1d"` // Average net return % after fees
	AverageNetReturn3D   float64                `json:"average_net_return_3d"`
	AverageNetReturn5D   float64                `json:"average_net_return_5d"`
	CumulativeReturnNet  float64                `json:"cumulative_return_net"` // Cumulative strategy return
	BenchmarkReturnNet   float64                `json:"benchmark_return_net"`  // Cumulative index/benchmark return
	AlphaVsBenchmark     float64                `json:"alpha_vs_benchmark"`    // Strategy return - Benchmark return
	LockedQueuesAvoided  int                    `json:"locked_queues_avoided"` // Total unbuyable trapped queues safely rejected
	IsSimulated          bool                   `json:"is_simulated"`
	DataSource           string                 `json:"data_source"`
	Sessions             []HistoricalDayResult  `json:"sessions"`
	StatutoryDisclaimer  string                 `json:"statutory_disclaimer"`
}

// RunHistoricalBacktest executes a point-in-time rolling replay of the Golden Engine across deterministic sample sessions.
func RunHistoricalBacktest(engine *Engine, req GoldenBacktestRequest) (*GoldenBacktestSummary, error) {
	if req.LookbackDays <= 0 {
		req.LookbackDays = 5
	}
	historyData := generateDeterministicHistoricalSeries(req.LookbackDays)
	return runBacktestOnSessions(engine, req, historyData, true, "synthetic_deterministic_series")
}

// RunHistoricalBacktestWithSessions executes a point-in-time rolling replay over caller-supplied historical sessions.
func RunHistoricalBacktestWithSessions(engine *Engine, req GoldenBacktestRequest, sessions []HistoricalSessionSnapshot, dataSource string) (*GoldenBacktestSummary, error) {
	if len(sessions) == 0 {
		return nil, fmt.Errorf("no historical sessions supplied for backtest")
	}
	if dataSource == "" {
		dataSource = "tsetmc_daily_history"
	}
	return runBacktestOnSessions(engine, req, sessions, false, dataSource)
}

func runBacktestOnSessions(engine *Engine, req GoldenBacktestRequest, historyData []HistoricalSessionSnapshot, isSimulated bool, dataSource string) (*GoldenBacktestSummary, error) {
	if req.LookbackDays <= 0 {
		req.LookbackDays = 5
	}
	if req.FeeModel.BuyFeeRate <= 0 {
		req.FeeModel = backtest.DefaultFeeModel()
	}

	roundtripFeePct := (req.FeeModel.BuyFeeRate + req.FeeModel.SellFeeRate + req.FeeModel.SlippageRate) * 100.0

	summary := &GoldenBacktestSummary{
		LookbackSessions:    len(historyData),
		IsSimulated:         isSimulated,
		DataSource:          dataSource,
		Sessions:            make([]HistoricalDayResult, 0, len(historyData)),
		StatutoryDisclaimer: StatutoryDisclaimer,
	}

	totalPicks := 0
	fillablePicks := 0
	wins1D, wins3D, wins5D := 0, 0, 0
	sumRet1D, sumRet3D, sumRet5D := 0.0, 0.0, 0.0
	cumStratRet := 1.0
	cumBenchRet := 1.0

	for _, session := range historyData {
		screenRes, err := engine.Execute(session.UniverseSnapshot)
		if err != nil {
			return nil, fmt.Errorf("error executing engine on historical session %s: %w", session.Date, err)
		}

		dayResult := HistoricalDayResult{
			Date:                session.Date,
			EvaluatedCount:      screenRes.TotalUniverseCount,
			ExcludedLockedQueue: screenRes.ExcludedLockedQueue,
			TopPicks:            make([]HistoricalPickPerformance, 0, len(screenRes.FinalGolden5)),
			DayBenchmarkReturn:  session.BenchmarkChangePct,
		}

		summary.LockedQueuesAvoided += screenRes.ExcludedLockedQueue

		daySumRet := 0.0
		dayFillableCount := 0

		for _, pick := range screenRes.FinalGolden5 {
			future, hasFuture := session.FuturePriceBars[pick.Symbol]
			if !hasFuture || future.CloseT1 <= 0 || future.CloseT3 <= 0 || future.CloseT5 <= 0 {
				continue
			}
			totalPicks++

			// Verify if the stock was realistically fillable on T+1
			// If T+1 had best ask volume == 0 (locked queue), it was not fillable
			isFillable := !future.IsLockedBuyQueueNextDay

			execPrice := future.OpenT1
			if execPrice <= 0 {
				execPrice = pick.LastPrice
			}

			ret1D := 0.0
			ret3D := 0.0
			ret5D := 0.0

			if isFillable && execPrice > 0 {
				fillablePicks++
				dayFillableCount++

				gross1D := ((future.CloseT1 - execPrice) / execPrice) * 100.0
				gross3D := ((future.CloseT3 - execPrice) / execPrice) * 100.0
				gross5D := ((future.CloseT5 - execPrice) / execPrice) * 100.0

				ret1D = math.Round((gross1D-roundtripFeePct)*100) / 100
				ret3D = math.Round((gross3D-roundtripFeePct)*100) / 100
				ret5D = math.Round((gross5D-roundtripFeePct)*100) / 100

				sumRet1D += ret1D
				sumRet3D += ret3D
				sumRet5D += ret5D
				daySumRet += ret3D

				if ret1D > 0 {
					wins1D++
				}
				if ret3D > 0 {
					wins3D++
				}
				if ret5D > 0 {
					wins5D++
				}
			}

			perf := HistoricalPickPerformance{
				Symbol:            pick.Symbol,
				CompanyName:       pick.CompanyName,
				Market:            pick.Market,
				SelectionDate:     session.Date,
				SelectionPrice:    pick.LastPrice,
				IntrinsicValue:    pick.IntrinsicValue,
				MarginOfSafety:    pick.MarginOfSafety,
				IsFillableNextDay: isFillable,
				ExecutionPrice:    execPrice,
				PriceT1:           future.CloseT1,
				PriceT3:           future.CloseT3,
				PriceT5:           future.CloseT5,
				NetReturn1D:       ret1D,
				NetReturn3D:       ret3D,
				NetReturn5D:       ret5D,
				IsWin:             ret3D > 0,
			}

			dayResult.TopPicks = append(dayResult.TopPicks, perf)
		}

		if dayFillableCount > 0 {
			dayResult.DayAverageReturn = math.Round((daySumRet/float64(dayFillableCount))*100) / 100
			cumStratRet *= (1.0 + (dayResult.DayAverageReturn / 100.0))
		}
		cumBenchRet *= (1.0 + (session.BenchmarkChangePct / 100.0))

		summary.Sessions = append(summary.Sessions, dayResult)
	}

	summary.TotalPicksEvaluated = totalPicks
	summary.FillablePicksCount = fillablePicks

	if totalPicks > 0 {
		summary.FillableSuccessRate = math.Round((float64(fillablePicks)/float64(totalPicks))*1000) / 10
	}
	if fillablePicks > 0 {
		summary.WinRate1D = math.Round((float64(wins1D)/float64(fillablePicks))*1000) / 10
		summary.WinRate3D = math.Round((float64(wins3D)/float64(fillablePicks))*1000) / 10
		summary.WinRate5D = math.Round((float64(wins5D)/float64(fillablePicks))*1000) / 10
		summary.AverageNetReturn1D = math.Round((sumRet1D/float64(fillablePicks))*100) / 100
		summary.AverageNetReturn3D = math.Round((sumRet3D/float64(fillablePicks))*100) / 100
		summary.AverageNetReturn5D = math.Round((sumRet5D/float64(fillablePicks))*100) / 100
	}

	summary.CumulativeReturnNet = math.Round((cumStratRet-1.0)*10000) / 100
	summary.BenchmarkReturnNet = math.Round((cumBenchRet-1.0)*10000) / 100
	summary.AlphaVsBenchmark = math.Round((summary.CumulativeReturnNet-summary.BenchmarkReturnNet)*100) / 100

	return summary, nil
}

// HistoricalFutureBar captures forward execution and return prices after a selection date.
type HistoricalFutureBar struct {
	IsLockedBuyQueueNextDay bool
	OpenT1                  float64
	CloseT1                 float64
	CloseT3                 float64
	CloseT5                 float64
}

// HistoricalSessionSnapshot captures a point-in-time universe snapshot and forward outcomes.
type HistoricalSessionSnapshot struct {
	Date               string
	BenchmarkChangePct float64
	UniverseSnapshot   []GoldenSymbolInput
	FuturePriceBars    map[string]HistoricalFutureBar
}

func generateDeterministicHistoricalSeries(days int) []HistoricalSessionSnapshot {
	baseDates := []string{
		"1403/07/14 (شنبه)",
		"1403/07/15 (یک‌شنبه)",
		"1403/07/16 (دوشنبه)",
		"1403/07/17 (سه‌شنبه)",
		"1403/07/18 (چهارشنبه)",
	}

	if days > len(baseDates) {
		days = len(baseDates)
	}

	result := make([]HistoricalSessionSnapshot, 0, days)

	for i := 0; i < days; i++ {
		date := baseDates[i]
		benchChange := 0.45 - float64(i)*0.20 // Moderate market drift

		// Daily price drift multiplier for past sessions
		drift := 1.0 - float64(days-1-i)*0.015

		snapUniverse := []GoldenSymbolInput{
			// 1. فولاد (Fluid, High Quality)
			{
				Symbol: "فولاد", InsCode: "46348559193224090", CompanyName: "فولاد مبارکه اصفهان",
				Market: MarketBourse, SectorName: "فلزات اساسی", Status: "A",
				LastPrice: math.Round(5120 * drift), ClosePrice: math.Round(5100 * drift), YesterdayPrice: math.Round(5000 * drift),
				Volume: 140000000, Value: 720000000000, TradesCount: 17000,
				BuyerPowerRatio: 1.62, IndividualNetVol: 42000000, VolumeRatio: 2.3,
				RSI14: 48.0, MACDHist: 7.5, PERatio: 5.7, ROEPct: 28.0,
				EPS: 880, BookValuePerShare: 3200, PiotroskiScore: 8, OperatingCashFlow: 310000000000, NetIncome: 270000000000,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(5350 * drift), PermittedMinPrice: math.Round(4650 * drift), BaseVolume: 35000000,
					OrderBook: OrderBookSummary{BestBidPrice: 5110 * drift, BestBidVolume: 8000000, BestAskPrice: 5130 * drift, BestAskVolume: 6000000},
				},
			},
			// 2. فملی (Fluid, Solid Fundamentals)
			{
				Symbol: "فملی", InsCode: "35425587644337450", CompanyName: "ملی صنایع مس ایران",
				Market: MarketBourse, SectorName: "فلزات اساسی", Status: "A",
				LastPrice: math.Round(7400 * drift), ClosePrice: math.Round(7350 * drift), YesterdayPrice: math.Round(7250 * drift),
				Volume: 80000000, Value: 590000000000, TradesCount: 11500,
				BuyerPowerRatio: 1.52, IndividualNetVol: 26000000, VolumeRatio: 1.8,
				RSI14: 50.5, MACDHist: 6.0, PERatio: 6.3, ROEPct: 31.0,
				EPS: 1150, BookValuePerShare: 4100, PiotroskiScore: 8, OperatingCashFlow: 280000000000, NetIncome: 240000000000,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(7750 * drift), PermittedMinPrice: math.Round(6750 * drift), BaseVolume: 28000000,
					OrderBook: OrderBookSummary{BestBidPrice: 7380 * drift, BestBidVolume: 4900000, BestAskPrice: 7420 * drift, BestAskVolume: 4100000},
				},
			},
			// 3. آریا (FaraBourse Winner)
			{
				Symbol: "آریا", InsCode: "64724838612509172", CompanyName: "پلیمر آریا ساسول",
				Market: MarketFaraBourse, SectorName: "محصولات شیمیایی", Status: "A",
				LastPrice: math.Round(62500 * drift), ClosePrice: math.Round(62100 * drift), YesterdayPrice: math.Round(60800 * drift),
				Volume: 11500000, Value: 710000000000, TradesCount: 6200,
				BuyerPowerRatio: 1.58, IndividualNetVol: 4200000, VolumeRatio: 2.1,
				RSI14: 47.5, MACDHist: 6.8, PERatio: 5.8, ROEPct: 32.5,
				EPS: 10600, BookValuePerShare: 26500, PiotroskiScore: 8, OperatingCashFlow: 300000000000, NetIncome: 270000000000,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(65000 * drift), PermittedMinPrice: math.Round(56500 * drift), BaseVolume: 4000000,
					OrderBook: OrderBookSummary{BestBidPrice: 62300 * drift, BestBidVolume: 850000, BestAskPrice: 62700 * drift, BestAskVolume: 780000},
				},
			},
			// 4. وبملت (Banking Value)
			{
				Symbol: "وبملت", InsCode: "7745894403636165", CompanyName: "بانک ملت",
				Market: MarketBourse, SectorName: "بانک‌ها و موسسات اعتباری", Status: "A",
				LastPrice: math.Round(2650 * drift), ClosePrice: math.Round(2620 * drift), YesterdayPrice: math.Round(2580 * drift),
				Volume: 200000000, Value: 530000000000, TradesCount: 14800,
				BuyerPowerRatio: 1.50, IndividualNetVol: 32000000, VolumeRatio: 2.0,
				RSI14: 48.5, MACDHist: 5.4, PERatio: 4.1, ROEPct: 21.5,
				EPS: 630, BookValuePerShare: 2150, PiotroskiScore: 7, OperatingCashFlow: 175000000000, NetIncome: 155000000000,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(2760 * drift), PermittedMinPrice: math.Round(2400 * drift), BaseVolume: 50000000,
					OrderBook: OrderBookSummary{BestBidPrice: 2630 * drift, BestBidVolume: 8800000, BestAskPrice: 2670 * drift, BestAskVolume: 7500000},
				},
			},
			// 5. وغدیر (Holding NAV Discount)
			{
				Symbol: "وغدیر", InsCode: "28860086377042075", CompanyName: "سرمایه‌گذاری غدیر",
				Market: MarketBourse, SectorName: "سرمایه‌گذاری‌ها", Status: "A",
				LastPrice: math.Round(18200 * drift), ClosePrice: math.Round(18050 * drift), YesterdayPrice: math.Round(17750 * drift),
				Volume: 33000000, Value: 600000000000, TradesCount: 9100,
				BuyerPowerRatio: 1.32, IndividualNetVol: 11000000, VolumeRatio: 1.4,
				RSI14: 46.5, MACDHist: 4.2, PERatio: 4.8, ROEPct: 24.0,
				EPS: 3700, BookValuePerShare: 12500, PiotroskiScore: 8, OperatingCashFlow: 205000000000, NetIncome: 190000000000, PNavRatio: 0.62,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(18900 * drift), PermittedMinPrice: math.Round(16500 * drift), BaseVolume: 12000000,
					OrderBook: OrderBookSummary{BestBidPrice: 18100 * drift, BestBidVolume: 2100000, BestAskPrice: 18300 * drift, BestAskVolume: 1800000},
				},
			},
			// 6. خودرو: نماد صف خرید قفل که باید رد شود
			{
				Symbol: "خودرو", InsCode: "65883838195688438", CompanyName: "ایران خودرو",
				Market: MarketBourse, SectorName: "خودرو و ساخت قطعات", Status: "A",
				LastPrice: math.Round(3250 * drift), ClosePrice: math.Round(3250 * drift), YesterdayPrice: math.Round(3100 * drift),
				Volume: 3500000, Value: 11000000000, TradesCount: 300,
				BuyerPowerRatio: 2.8, IndividualNetVol: 3200000, VolumeRatio: 0.14,
				RSI14: 79.0, MACDHist: 8.5, PERatio: -11.0, ROEPct: -7.5,
				Queue: QueueMetrics{
					PermittedMaxPrice: math.Round(3250 * drift), PermittedMinPrice: math.Round(2950 * drift), BaseVolume: 45000000,
					OrderBook: OrderBookSummary{BestBidPrice: 3250 * drift, BestBidVolume: 85000000, BestAskPrice: 0, BestAskVolume: 0},
				},
			},
		}

		futureBars := map[string]HistoricalFutureBar{
			"فولاد": {
				IsLockedBuyQueueNextDay: false,
				OpenT1:                  math.Round(5130 * drift),
				CloseT1:                 math.Round(5220 * drift), // +1.7%
				CloseT3:                 math.Round(5360 * drift), // +4.5%
				CloseT5:                 math.Round(5480 * drift), // +6.8%
			},
			"فملی": {
				IsLockedBuyQueueNextDay: false,
				OpenT1:                  math.Round(7420 * drift),
				CloseT1:                 math.Round(7540 * drift), // +1.6%
				CloseT3:                 math.Round(7720 * drift), // +4.0%
				CloseT5:                 math.Round(7890 * drift), // +6.3%
			},
			"آریا": {
				IsLockedBuyQueueNextDay: false,
				OpenT1:                  math.Round(62600 * drift),
				CloseT1:                 math.Round(63800 * drift), // +1.9%
				CloseT3:                 math.Round(65500 * drift), // +4.6%
				CloseT5:                 math.Round(67200 * drift), // +7.3%
			},
			"وبملت": {
				IsLockedBuyQueueNextDay: false,
				OpenT1:                  math.Round(2660 * drift),
				CloseT1:                 math.Round(2710 * drift), // +1.8%
				CloseT3:                 math.Round(2790 * drift), // +4.9%
				CloseT5:                 math.Round(2850 * drift), // +7.1%
			},
			"وغدیر": {
				IsLockedBuyQueueNextDay: false,
				OpenT1:                  math.Round(18250 * drift),
				CloseT1:                 math.Round(18550 * drift), // +1.6%
				CloseT3:                 math.Round(19050 * drift), // +4.4%
				CloseT5:                 math.Round(19400 * drift), // +6.3%
			},
			"خودرو": {
				IsLockedBuyQueueNextDay: true, // Remains locked without volume
				OpenT1:                  math.Round(3250 * drift),
				CloseT1:                 math.Round(3250 * drift),
				CloseT3:                 math.Round(3200 * drift),
				CloseT5:                 math.Round(3150 * drift),
			},
		}

		result = append(result, HistoricalSessionSnapshot{
			Date:               date,
			BenchmarkChangePct: benchChange,
			UniverseSnapshot:   snapUniverse,
			FuturePriceBars:    futureBars,
		})
	}

	return result
}
