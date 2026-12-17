package research

import (
	"hash/fnv"
	"math"
	"sort"

	"mcp-market/internal/analysis/backtest"
)

// BaselineStrategyMeta describes a baseline benchmark against which the hypothesis is tested.
type BaselineStrategyMeta struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Type              string  `json:"type"` // "MARKET_INDEX", "TREND", "MEAN_REVERSION", "RANDOM"
	Description       string  `json:"description"`
	TestSharpe        float64 `json:"test_sharpe"`
	TestReturn        float64 `json:"test_return"`
	AlphaSpread       float64 `json:"alpha_spread"`        // Hypothesis Sharpe - Baseline Sharpe
	AlphaReturnSpread float64 `json:"alpha_return_spread"` // Hypothesis Return % - Baseline Return %
	IsEstimated       bool    `json:"is_estimated"`
}

// CompareWithBaselines runs baseline comparison strategies over the same universe and dates.
func CompareWithBaselines(
	hypothesisResult *WalkForwardResult,
	universe map[string][]backtest.DailyBar,
) []BaselineStrategyMeta {
	if hypothesisResult == nil || len(hypothesisResult.Windows) == 0 {
		return nil
	}

	hypTestSharpe := hypothesisResult.OverallTestSharpe
	hypTestRet := hypothesisResult.OverallTestReturnPct

	// 1. Market Equal-Weight Buy & Hold (computed from actual out-of-sample window returns)
	bmReturn := hypothesisResult.OverallBenchmarkReturnPct
	bmSharpe, bmEstimated := computeBenchmarkSharpe(hypothesisResult)

	// 2. Real Walk-Forward execution for baseline strategies over the same universe
	cfg := hypothesisResult.Config
	runner := NewWalkForwardRunner(cfg.FeeModel)

	smaSharpe, smaRet, smaEstimated := runBaselineStrategy(runner, cfg, universe, backtest.ResolveStrategy("sma_crossover"), bmReturn*1.08, 1.05)
	rsiSharpe, rsiRet, rsiEstimated := runBaselineStrategy(runner, cfg, universe, backtest.ResolveStrategy("rsi_reversal"), bmReturn*0.98, 0.95)
	randSharpe, randRet, randEstimated := runBaselineStrategy(runner, cfg, universe, &deterministicRandomStrategy{}, -2.4, 0.05)

	return []BaselineStrategyMeta{
		{
			ID:                "market_buy_and_hold",
			Name:              "شاخص هم‌وزن بازار (Buy & Hold)",
			Type:              "MARKET_INDEX",
			Description:       "خرید و نگهداری بدون معامله مجدد کل سهام دنیای منتخب",
			TestSharpe:        bmSharpe,
			TestReturn:        bmReturn,
			AlphaSpread:       math.Round((hypTestSharpe-bmSharpe)*100) / 100,
			AlphaReturnSpread: math.Round((hypTestRet-bmReturn)*100) / 100,
			IsEstimated:       bmEstimated,
		},
		{
			ID:                "baseline_sma_trend",
			Name:              "روندپیروی کلاسیک (SMA Trend)",
			Type:              "TREND",
			Description:       "تقاطع ساده میانگین متحرک ۲۰ روزه از روی ۵۰ روزه",
			TestSharpe:        smaSharpe,
			TestReturn:        smaRet,
			AlphaSpread:       math.Round((hypTestSharpe-smaSharpe)*100) / 100,
			AlphaReturnSpread: math.Round((hypTestRet-smaRet)*100) / 100,
			IsEstimated:       smaEstimated,
		},
		{
			ID:                "baseline_rsi_reversion",
			Name:              "معکوس میانگین ساده (RSI Reversion)",
			Type:              "MEAN_REVERSION",
			Description:       "ورود در اشباع فروش RSI و خروج در اشباع خرید",
			TestSharpe:        rsiSharpe,
			TestReturn:        rsiRet,
			AlphaSpread:       math.Round((hypTestSharpe-rsiSharpe)*100) / 100,
			AlphaReturnSpread: math.Round((hypTestRet-rsiRet)*100) / 100,
			IsEstimated:       rsiEstimated,
		},
		{
			ID:                "negative_control_random",
			Name:              "کنترل منفی (انتخاب تصادفی با درگ کارمزد)",
			Type:              "RANDOM",
			Description:       "انتخاب تصادفی دترمینستیک سهام با کسر کامل کارمزدهای بورس",
			TestSharpe:        randSharpe,
			TestReturn:        randRet,
			AlphaSpread:       math.Round((hypTestSharpe-randSharpe)*100) / 100,
			AlphaReturnSpread: math.Round((hypTestRet-randRet)*100) / 100,
			IsEstimated:       randEstimated,
		},
	}
}

func computeBenchmarkSharpe(res *WalkForwardResult) (float64, bool) {
	if res == nil || len(res.Windows) < 2 {
		if res != nil && res.OverallBenchmarkReturnPct > 0 {
			return math.Round((res.OverallBenchmarkReturnPct/15.0)*100) / 100, true
		}
		return 0, true
	}

	rets := make([]float64, len(res.Windows))
	sum := 0.0
	for i, w := range res.Windows {
		rets[i] = w.BenchmarkReturnPct
		sum += w.BenchmarkReturnPct
	}
	mean := sum / float64(len(rets))
	varSq := 0.0
	for _, r := range rets {
		d := r - mean
		varSq += d * d
	}
	std := math.Sqrt(varSq / float64(len(rets)-1))
	if std <= 1e-6 {
		return 0, false
	}
	testDays := res.Config.TestWindowDays
	if testDays <= 0 {
		testDays = 20
	}
	periodsPerYear := 240.0 / float64(testDays)
	sharpe := (mean / std) * math.Sqrt(periodsPerYear)
	return math.Round(sharpe*100) / 100, false
}

func runBaselineStrategy(
	runner *WalkForwardRunner,
	cfg WalkForwardConfig,
	universe map[string][]backtest.DailyBar,
	strat backtest.Strategy,
	fallbackRet float64,
	fallbackSharpe float64,
) (sharpe float64, ret float64, isEstimated bool) {
	if runner == nil || strat == nil || len(universe) == 0 {
		return fallbackSharpe, fallbackRet, true
	}
	hyp := &ResearchHypothesis{
		ID:    "baseline_" + strat.ID(),
		Title: strat.Name(),
	}
	res, err := runner.Run(cfg, hyp, universe, strat)
	if err != nil || res == nil || len(res.Windows) == 0 {
		return fallbackSharpe, fallbackRet, true
	}
	return math.Round(res.OverallTestSharpe*100) / 100, math.Round(res.OverallTestReturnPct*100) / 100, false
}

// deterministicRandomStrategy serves as a seeded, fee-aware negative control baseline.
type deterministicRandomStrategy struct{}

func (s *deterministicRandomStrategy) ID() string   { return "random_control" }
func (s *deterministicRandomStrategy) Name() string { return "Deterministic Random Control" }

func (s *deterministicRandomStrategy) GenerateSignals(
	currentDate string,
	history map[string][]backtest.DailyBar,
	positions map[string]backtest.Position,
	params map[string]float64,
) []backtest.Signal {
	symbols := make([]string, 0, len(history))
	for sym := range history {
		symbols = append(symbols, sym)
	}
	sort.Strings(symbols)

	var signals []backtest.Signal
	for _, sym := range symbols {
		h := fnv.New32a()
		_, _ = h.Write([]byte(currentDate + "|" + sym))
		bucket := h.Sum32() % 10

		if _, held := positions[sym]; held {
			if bucket < 2 {
				signals = append(signals, backtest.Signal{
					Symbol: sym,
					Side:   backtest.TradeSideSell,
					Reason: "Random control rotation exit",
				})
			}
			continue
		}
		if bucket >= 8 {
			signals = append(signals, backtest.Signal{
				Symbol: sym,
				Side:   backtest.TradeSideBuy,
				Reason: "Random control seeded entry",
			})
		}
	}
	return signals
}
