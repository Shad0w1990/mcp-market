package backtest

import (
	"math"
	"testing"
)

func TestEngine_DeterministicRun(t *testing.T) {
	universe := GenerateRandomWalkUniverse([]string{"SYM_A", "SYM_B", "SYM_C"}, 100, 5000, 0.3, 42)

	req := BacktestRequest{
		StrategyID:        "sma_crossover",
		InitialCapital:    1_000_000_000,
		MaxPositions:      3,
		AllocationPct:     0.33,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
		Parameters: map[string]float64{
			"fast_period": 5,
			"slow_period": 15,
		},
	}

	engine := NewBacktestEngine(req.FeeModel)
	strat := ResolveStrategy(req.StrategyID)

	res1, err := engine.Run(req, universe, strat)
	if err != nil {
		t.Fatalf("run 1 failed: %v", err)
	}

	res2, err := engine.Run(req, universe, strat)
	if err != nil {
		t.Fatalf("run 2 failed: %v", err)
	}

	if res1.Metrics.FinalEquity != res2.Metrics.FinalEquity {
		t.Errorf("expected deterministic final equity, got %f vs %f", res1.Metrics.FinalEquity, res2.Metrics.FinalEquity)
	}
	if len(res1.Trades) != len(res2.Trades) {
		t.Errorf("expected deterministic trade count, got %d vs %d", len(res1.Trades), len(res2.Trades))
	}
}

func TestEngine_LimitLocks(t *testing.T) {
	// Setup 2 bars where Day 1 generates signal, Day 2 is locked at Upper Limit
	bars := map[string][]DailyBar{
		"LOCKED_SYM": {
			{
				Date:        "2025-01-01",
				Open:        1000,
				High:        1050,
				Low:         980,
				Close:       1040,
				Volume:      100000,
				TradesCount: 50,
				UpperLimit:  1050,
				LowerLimit:  950,
			},
			{
				Date:        "2025-01-02",
				Open:        1050,
				High:        1050,
				Low:         1050, // Locked at Upper Limit!
				Close:       1050,
				Volume:      100000,
				TradesCount: 1,
				UpperLimit:  1050,
				LowerLimit:  950,
			},
			{
				Date:        "2025-01-03",
				Open:        1020,
				High:        1030,
				Low:         1010,
				Close:       1020,
				Volume:      100000,
				TradesCount: 50,
				UpperLimit:  1100,
				LowerLimit:  1000,
			},
		},
	}

	// Mock strategy that tries to BUY on day 1
	strat := &mockAlwaysBuyStrategy{}

	req := BacktestRequest{
		StrategyID:        "mock_buy",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
	}

	engine := NewBacktestEngine(req.FeeModel)
	res, err := engine.Run(req, bars, strat)
	if err != nil {
		t.Fatalf("backtest run failed: %v", err)
	}

	// On Day 2, execution should have been blocked because Low == UpperLimit (locked صف خرید)
	// On Day 3, buy can execute because it's no longer locked
	for _, tr := range res.Trades {
		if tr.Date == "2025-01-02" {
			t.Errorf("trade executed on locked day 2025-01-02, expected limit lock rejection")
		}
	}
}

type mockAlwaysBuyStrategy struct{}

func (m *mockAlwaysBuyStrategy) ID() string   { return "mock_buy" }
func (m *mockAlwaysBuyStrategy) Name() string { return "Mock Always Buy" }
func (m *mockAlwaysBuyStrategy) GenerateSignals(date string, hist map[string][]DailyBar, pos map[string]Position, params map[string]float64) []Signal {
	if _, held := pos["LOCKED_SYM"]; !held {
		return []Signal{{Symbol: "LOCKED_SYM", Side: TradeSideBuy, Reason: "Mock buy signal"}}
	}
	return nil
}

func TestEngine_SuspensionGuard(t *testing.T) {
	bars := map[string][]DailyBar{
		"SUSP_SYM": {
			{Date: "2025-01-01", Open: 1000, Close: 1000, Volume: 50000, TradesCount: 20},
			{Date: "2025-01-02", Open: 1000, Close: 1000, Volume: 0, TradesCount: 0, IsSuspended: true}, // Suspended day!
			{Date: "2025-01-03", Open: 1020, Close: 1020, Volume: 40000, TradesCount: 15},
		},
	}

	strat := &mockAlwaysBuySuspStrategy{}
	req := BacktestRequest{
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
	}
	engine := NewBacktestEngine(req.FeeModel)
	res, err := engine.Run(req, bars, strat)
	if err != nil {
		t.Fatalf("backtest failed: %v", err)
	}

	for _, tr := range res.Trades {
		if tr.Date == "2025-01-02" {
			t.Errorf("trade executed on suspended day 2025-01-02")
		}
	}
}

type mockAlwaysBuySuspStrategy struct{}

func (m *mockAlwaysBuySuspStrategy) ID() string   { return "mock_buy_susp" }
func (m *mockAlwaysBuySuspStrategy) Name() string { return "Mock Buy Susp" }
func (m *mockAlwaysBuySuspStrategy) GenerateSignals(date string, hist map[string][]DailyBar, pos map[string]Position, params map[string]float64) []Signal {
	if _, held := pos["SUSP_SYM"]; !held {
		return []Signal{{Symbol: "SUSP_SYM", Side: TradeSideBuy, Reason: "Susp signal"}}
	}
	return nil
}

func TestEngine_FeeModelAccuracy(t *testing.T) {
	feeModel := FeeModel{
		BuyFeeRate:   0.003712,
		SellFeeRate:  0.008800,
		SlippageRate: 0.0,
	}

	bars := map[string][]DailyBar{
		"TEST_FEE": {
			{Date: "2025-01-01", Open: 1000, Close: 1000, Volume: 10000, TradesCount: 10},
			{Date: "2025-01-02", Open: 1000, Close: 1000, Volume: 10000, TradesCount: 10},
			{Date: "2025-01-03", Open: 1000, Close: 1000, Volume: 10000, TradesCount: 10},
		},
	}

	strat := &mockBuyThenSellStrategy{}
	req := BacktestRequest{
		InitialCapital: 10_000_000,
		MaxPositions:   1,
		AllocationPct:  1.0,
		FeeModel:       feeModel,
	}

	engine := NewBacktestEngine(feeModel)
	res, err := engine.Run(req, bars, strat)
	if err != nil {
		t.Fatalf("backtest failed: %v", err)
	}

	if len(res.Trades) != 2 {
		t.Fatalf("expected 2 trades (1 buy, 1 sell), got %d", len(res.Trades))
	}

	buyTr := res.Trades[0]
	sellTr := res.Trades[1]

	expectedBuyFee := buyTr.GrossAmount * feeModel.BuyFeeRate
	if buyTr.Fee != expectedBuyFee {
		t.Errorf("buy fee mismatch: expected %f, got %f", expectedBuyFee, buyTr.Fee)
	}

	expectedSellFee := sellTr.GrossAmount * feeModel.SellFeeRate
	if sellTr.Fee != expectedSellFee {
		t.Errorf("sell fee mismatch: expected %f, got %f", expectedSellFee, sellTr.Fee)
	}

	if res.Metrics.TotalFeesPaid <= 0 {
		t.Errorf("expected positive total fees paid, got %f", res.Metrics.TotalFeesPaid)
	}

	// Realized PnL on closed round-trip must include buy fee and match net equity change
	expectedEquityDelta := res.Metrics.FinalEquity - req.InitialCapital
	if math.Abs(sellTr.PnL-expectedEquityDelta) > 1e-4 {
		t.Errorf("realized PnL (%f) does not match equity delta (%f); buy fee likely omitted", sellTr.PnL, expectedEquityDelta)
	}
	if len(res.EquityCurve) > 1 && res.EquityCurve[len(res.EquityCurve)-1].DrawdownPct <= 0 {
		t.Errorf("expected positive DrawdownPct after paying fees, got %f", res.EquityCurve[len(res.EquityCurve)-1].DrawdownPct)
	}
}

func TestStrategies_DeterministicOrderingWhenCapacityLimited(t *testing.T) {
	universe := GenerateRandomWalkUniverse([]string{"SYM_Z", "SYM_A", "SYM_M", "SYM_B"}, 60, 5000, 0.35, 77)
	req := BacktestRequest{
		StrategyID:     "sma_crossover",
		InitialCapital: 1_000_000_000,
		MaxPositions:   1, // Forces capacity contention across simultaneous signals
		AllocationPct:  1.0,
		FeeModel:       DefaultFeeModel(),
		Parameters:     map[string]float64{"fast_period": 3, "slow_period": 8},
	}
	engine := NewBacktestEngine(req.FeeModel)
	strat := ResolveStrategy(req.StrategyID)

	first, err := engine.Run(req, universe, strat)
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	for i := 0; i < 10; i++ {
		run, err := engine.Run(req, universe, strat)
		if err != nil {
			t.Fatalf("run %d failed: %v", i, err)
		}
		if len(run.Trades) != len(first.Trades) || run.Metrics.FinalEquity != first.Metrics.FinalEquity {
			t.Fatalf("non-deterministic backtest on iteration %d", i)
		}
		for j := range first.Trades {
			if run.Trades[j].Symbol != first.Trades[j].Symbol {
				t.Fatalf("trade %d symbol mismatch on iteration %d: got %s want %s", j, i, run.Trades[j].Symbol, first.Trades[j].Symbol)
			}
		}
	}
}

type mockBuyThenSellStrategy struct{}

func (m *mockBuyThenSellStrategy) ID() string   { return "buy_then_sell" }
func (m *mockBuyThenSellStrategy) Name() string { return "Buy Then Sell" }
func (m *mockBuyThenSellStrategy) GenerateSignals(date string, hist map[string][]DailyBar, pos map[string]Position, params map[string]float64) []Signal {
	if date == "2025-01-01" {
		return []Signal{{Symbol: "TEST_FEE", Side: TradeSideBuy, Reason: "Day 1 Buy"}}
	} else if date == "2025-01-02" {
		return []Signal{{Symbol: "TEST_FEE", Side: TradeSideSell, Reason: "Day 2 Sell"}}
	}
	return nil
}

func TestEngine_NegativeControlRandomWalk(t *testing.T) {
	// Negative control: 150 days of geometric Brownian motion
	universe := GenerateRandomWalkUniverse([]string{"RW1", "RW2", "RW3", "RW4"}, 150, 4000, 0.25, 9999)

	req := BacktestRequest{
		StrategyID:        "rsi_reversal",
		InitialCapital:    1_000_000_000,
		MaxPositions:      4,
		AllocationPct:     0.25,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
		Parameters: map[string]float64{
			"rsi_period": 14,
			"oversold":   30,
			"overbought": 70,
		},
	}

	engine := NewBacktestEngine(req.FeeModel)
	strat := ResolveStrategy(req.StrategyID)

	res, err := engine.Run(req, universe, strat)
	if err != nil {
		t.Fatalf("negative control run failed: %v", err)
	}

	if len(res.EquityCurve) == 0 {
		t.Errorf("expected non-empty equity curve")
	}

	if res.StatutoryDisclaimer == "" {
		t.Errorf("statutory disclaimer must not be empty")
	}

	// Verify breakdowns
	if len(res.SectorBreakdown) == 0 && len(res.Trades) > 0 {
		t.Errorf("expected sector breakdown for executed trades")
	}
	if len(res.LiquidityBreakdown) != 10 {
		t.Errorf("expected 10 liquidity deciles, got %d", len(res.LiquidityBreakdown))
	}
}

func TestEngine_SampleUniverseDefault(t *testing.T) {
	universe := GenerateSampleUniverse()
	req := BacktestRequest{
		StrategyID:        "sma_crossover",
		InitialCapital:    1_000_000_000,
		MaxPositions:      5,
		AllocationPct:     0.2,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
		Parameters: map[string]float64{
			"fast_period": 10,
			"slow_period": 30,
		},
	}
	engine := NewBacktestEngine(req.FeeModel)
	strat := ResolveStrategy(req.StrategyID)
	res, err := engine.Run(req, universe, strat)
	if err != nil {
		t.Fatalf("failed: %v", err)
	}
	t.Logf("Trades count: %d, Final Equity: %.2f, Total Return: %.2f%%, Benchmark Return: %.2f%%",
		len(res.Trades), res.Metrics.FinalEquity, res.Metrics.TotalReturnPct, res.Metrics.BenchmarkReturnPct)

	// Now test REVERSED universe (as returned by TSETMC API)
	reversedUniverse := make(map[string][]DailyBar)
	for sym, barList := range universe {
		rev := make([]DailyBar, len(barList))
		for i, b := range barList {
			rev[len(barList)-1-i] = b
		}
		reversedUniverse[sym] = rev
	}

	resRev, err := engine.Run(req, reversedUniverse, strat)
	if err != nil {
		t.Fatalf("reversed run failed: %v", err)
	}
	t.Logf("REVERSED BARS Trades count: %d, Total Return: %.2f%%", len(resRev.Trades), resRev.Metrics.TotalReturnPct)
}

func TestEngine_SymbolsAndDateRangeFiltersAndEngineFeeModel(t *testing.T) {
	universe := GenerateRandomWalkUniverse([]string{"SYM_A", "SYM_B", "SYM_C"}, 20, 5000, 0.25, 42)

	// 1. Symbols filter must restrict trades to requested symbols
	reqFiltered := BacktestRequest{
		StrategyID:     "sma_crossover",
		InitialCapital: 500_000_000,
		Symbols:        []string{"SYM_A"},
		MaxPositions:   3,
		Parameters:     map[string]float64{"fast_period": 2, "slow_period": 5},
	}
	customFee := FeeModel{BuyFeeRate: 0.01, SellFeeRate: 0.02, SlippageRate: 0.0}
	eng := NewBacktestEngine(customFee)
	strat := ResolveStrategy("sma_crossover")
	resFiltered, err := eng.Run(reqFiltered, universe, strat)
	if err != nil {
		t.Fatalf("filtered backtest failed: %v", err)
	}
	for _, tr := range resFiltered.Trades {
		if tr.Symbol != "SYM_A" {
			t.Errorf("unexpected trade in non-requested symbol %s", tr.Symbol)
		}
		if tr.Side == TradeSideBuy && math.Abs(tr.Fee-(tr.GrossAmount*customFee.BuyFeeRate)) > 1e-4 {
			t.Errorf("expected engine feeModel BuyFeeRate %v to apply when req.FeeModel is zero, got fee %v on gross %v",
				customFee.BuyFeeRate, tr.Fee, tr.GrossAmount)
		}
	}

	// 2. Date range with < 2 trading days must error instead of silently running full history
	reqEmptyRange := BacktestRequest{
		StrategyID:     "sma_crossover",
		InitialCapital: 500_000_000,
		StartDate:      "2099-01-01",
		EndDate:        "2099-01-05",
	}
	if _, err := eng.Run(reqEmptyRange, universe, strat); err == nil {
		t.Fatalf("expected error when date range has < 2 bars, got nil")
	}
}

func TestCalculatePerformanceMetrics_JensensAlphaAndSortino(t *testing.T) {
	// Flat 0% strategy vs benchmark moving +1%, 0%, +1%, 0%
	curve := []DailyEquity{
		{Date: "2025-01-01", TotalEquity: 1000, BenchmarkValue: 1000},
		{Date: "2025-01-02", TotalEquity: 1000, DailyReturnPct: 0, BenchmarkValue: 1010, BenchmarkDailyReturn: 1.0},
		{Date: "2025-01-03", TotalEquity: 1000, DailyReturnPct: 0, BenchmarkValue: 1010, BenchmarkDailyReturn: 0.0},
		{Date: "2025-01-04", TotalEquity: 1000, DailyReturnPct: 0, BenchmarkValue: 1020.1, BenchmarkDailyReturn: 1.0},
	}
	m := CalculatePerformanceMetrics(1000, curve, nil, 0)
	// With beta=0 and 0% return vs 20% annual Rf, Jensen's Alpha must be approximately -20%
	if math.Abs(m.Alpha-(-20.0)) > 0.5 {
		t.Errorf("expected Jensen's Alpha near -20.0%% for 0%% return at beta=0, got %.4f%%", m.Alpha)
	}
	// With r=0 < dailyRf, Sortino downside deviation is non-zero and SortinoRatio must be negative
	if m.SortinoRatio >= 0 {
		t.Errorf("expected negative SortinoRatio when return (0%%) is below dailyRf, got %.4f", m.SortinoRatio)
	}
}
