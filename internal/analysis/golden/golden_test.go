package golden

import (
	"testing"
	"time"

	"mcp-market/internal/analysis/technical"
)

func TestEvaluateBuyability_LockedBuyQueue(t *testing.T) {
	cfg := DefaultGoldenConfig()

	// Symbol locked at upper limit with huge buy queue and 0 asks
	symLocked := GoldenSymbolInput{
		Symbol:         "شپنا",
		LastPrice:      5000,
		Volume:         10000000,
		Value:          50000000000,
		Status:         "A",
		IsSuspended:    false,
		Queue: QueueMetrics{
			PermittedMaxPrice: 5000,
			PermittedMinPrice: 4500,
			BaseVolume:        10000000,
			OrderBook: OrderBookSummary{
				BestBidPrice:  5000,
				BestBidVolume: 50000000, // 5x base volume
				TotalBidVolume: 50000000,
				BestAskPrice:  0,
				BestAskVolume: 0, // 0 asks
				TotalAskVolume: 0,
			},
		},
	}

	qm := EvaluateBuyability(symLocked, cfg)
	if qm.Status != StatusLockedBuyQueue {
		t.Fatalf("expected StatusLockedBuyQueue, got: %s", qm.Status)
	}
	if qm.ExecutionProbability > 0.10 {
		t.Fatalf("expected near-zero execution probability, got: %.2f", qm.ExecutionProbability)
	}
	if qm.RejectionReason == "" {
		t.Fatalf("expected rejection reason to be populated")
	}

	score := ComputeBuyabilityScore(qm, symLocked.Value, cfg.MinTradeValue)
	if score != 0.0 {
		t.Fatalf("expected buyability score to be 0 for locked queue, got: %.2f", score)
	}
}

func TestEvaluateBuyability_FluidTradable(t *testing.T) {
	cfg := DefaultGoldenConfig()

	// Fluid symbol with balanced book
	symFluid := GoldenSymbolInput{
		Symbol:         "فولاد",
		LastPrice:      4850,
		Volume:         80000000,
		Value:          388000000000,
		Status:         "A",
		IsSuspended:    false,
		Queue: QueueMetrics{
			PermittedMaxPrice: 5000,
			PermittedMinPrice: 4500,
			BaseVolume:        20000000,
			OrderBook: OrderBookSummary{
				BestBidPrice:  4840,
				BestBidVolume: 5000000,
				BestAskPrice:  4850,
				BestAskVolume: 6000000,
				TotalBidVolume: 25000000,
				TotalAskVolume: 20000000,
			},
		},
	}

	qm := EvaluateBuyability(symFluid, cfg)
	if qm.Status != StatusBuyableReady {
		t.Fatalf("expected StatusBuyableReady, got: %s", qm.Status)
	}
	if qm.ExecutionProbability < 0.90 {
		t.Fatalf("expected high execution probability, got: %.2f", qm.ExecutionProbability)
	}

	score := ComputeBuyabilityScore(qm, symFluid.Value, cfg.MinTradeValue)
	if score < 0.80 {
		t.Fatalf("expected high buyability score, got: %.2f", score)
	}
}

func TestGoldenEngine_TwoStageExecution(t *testing.T) {
	cfg := DefaultGoldenConfig()
	engine := NewEngine(cfg)

	// Build a mock universe with 18 symbols:
	// - 6 in Bourse
	// - 6 in FaraBourse
	// - 6 in Paye
	// One in Bourse has a locked buy queue and must be excluded.
	universe := []GoldenSymbolInput{
		// BOURSE
		{
			Symbol: "فولاد", InsCode: "101", Market: MarketBourse, Status: "A",
			LastPrice: 5000, Value: 100000000000, BuyerPowerRatio: 1.6, RSI14: 48, MACDHist: 10, PERatio: 5.5, ROEPct: 28,
			Queue: QueueMetrics{PermittedMaxPrice: 5200, PermittedMinPrice: 4800, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 2000000, BestAskVolume: 2000000}},
		},
		{
			Symbol: "فملی", InsCode: "102", Market: MarketBourse, Status: "A",
			LastPrice: 7500, Value: 90000000000, BuyerPowerRatio: 1.5, RSI14: 52, MACDHist: 8, PERatio: 6.2, ROEPct: 30,
			Queue: QueueMetrics{PermittedMaxPrice: 7800, PermittedMinPrice: 7200, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 2000000, BestAskVolume: 2000000}},
		},
		{
			Symbol: "شستا", InsCode: "103", Market: MarketBourse, Status: "A",
			LastPrice: 1400, Value: 80000000000, BuyerPowerRatio: 1.4, RSI14: 45, MACDHist: 5, PERatio: 5.8, ROEPct: 22,
			Queue: QueueMetrics{PermittedMaxPrice: 1500, PermittedMinPrice: 1300, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 2000000, BestAskVolume: 2000000}},
		},
		{
			Symbol: "وبملت", InsCode: "104", Market: MarketBourse, Status: "A",
			LastPrice: 2600, Value: 70000000000, BuyerPowerRatio: 1.35, RSI14: 50, MACDHist: 4, PERatio: 4.8, ROEPct: 25,
			Queue: QueueMetrics{PermittedMaxPrice: 2700, PermittedMinPrice: 2500, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 2000000, BestAskVolume: 2000000}},
		},
		{
			Symbol: "وغدیر", InsCode: "105", Market: MarketBourse, Status: "A",
			LastPrice: 18000, Value: 60000000000, BuyerPowerRatio: 1.3, RSI14: 47, MACDHist: 6, PERatio: 5.0, ROEPct: 24,
			Queue: QueueMetrics{PermittedMaxPrice: 19000, PermittedMinPrice: 17000, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 2000000, BestAskVolume: 2000000}},
		},
		{
			// LOCKED BUY QUEUE IN BOURSE (Must be filtered out!)
			Symbol: "قفل_بورس", InsCode: "106", Market: MarketBourse, Status: "A",
			LastPrice: 5000, Value: 50000000000, BuyerPowerRatio: 2.5, RSI14: 50, MACDHist: 10, PERatio: 5.0, ROEPct: 30,
			Queue: QueueMetrics{
				PermittedMaxPrice: 5000,
				BaseVolume:        10000000,
				OrderBook:         OrderBookSummary{BestBidPrice: 5000, BestBidVolume: 60000000, BestAskPrice: 0, BestAskVolume: 0},
			},
		},

		// FARABOURSE
		{
			Symbol: "زاگرس", InsCode: "201", Market: MarketFaraBourse, Status: "A",
			LastPrice: 85000, Value: 55000000000, BuyerPowerRatio: 1.45, RSI14: 54, MACDHist: 7, PERatio: 6.5, ROEPct: 26,
			Queue: QueueMetrics{PermittedMaxPrice: 89000, PermittedMinPrice: 81000, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},
		{
			Symbol: "آریا", InsCode: "202", Market: MarketFaraBourse, Status: "A",
			LastPrice: 62000, Value: 65000000000, BuyerPowerRatio: 1.55, RSI14: 49, MACDHist: 9, PERatio: 6.0, ROEPct: 32,
			Queue: QueueMetrics{PermittedMaxPrice: 65000, PermittedMinPrice: 59000, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},
		{
			Symbol: "هرمز", InsCode: "203", Market: MarketFaraBourse, Status: "A",
			LastPrice: 3200, Value: 40000000000, BuyerPowerRatio: 1.3, RSI14: 46, MACDHist: 4, PERatio: 5.9, ROEPct: 20,
			Queue: QueueMetrics{PermittedMaxPrice: 3400, PermittedMinPrice: 3000, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},
		{
			Symbol: "فجهان", InsCode: "204", Market: MarketFaraBourse, Status: "A",
			LastPrice: 4100, Value: 35000000000, BuyerPowerRatio: 1.25, RSI14: 44, MACDHist: 3, PERatio: 5.2, ROEPct: 19,
			Queue: QueueMetrics{PermittedMaxPrice: 4300, PermittedMinPrice: 3900, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},
		{
			Symbol: "دی", InsCode: "205", Market: MarketFaraBourse, Status: "A",
			LastPrice: 950, Value: 45000000000, BuyerPowerRatio: 1.2, RSI14: 43, MACDHist: 2, PERatio: 7.0, ROEPct: 15,
			Queue: QueueMetrics{PermittedMaxPrice: 1000, PermittedMinPrice: 900, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},
		{
			Symbol: "صبا", InsCode: "206", Market: MarketFaraBourse, Status: "A",
			LastPrice: 3800, Value: 25000000000, BuyerPowerRatio: 1.18, RSI14: 42, MACDHist: 1, PERatio: 6.8, ROEPct: 18,
			Queue: QueueMetrics{PermittedMaxPrice: 4000, PermittedMinPrice: 3600, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 1000000, BestAskVolume: 1000000}},
		},

		// PAYE
		{
			Symbol: "پایه_یک", InsCode: "301", Market: MarketPaye, Status: "A",
			LastPrice: 1200, Value: 25000000000, BuyerPowerRatio: 1.4, RSI14: 48, MACDHist: 5, PERatio: 6.0, ROEPct: 20,
			Queue: QueueMetrics{PermittedMaxPrice: 1300, PermittedMinPrice: 1100, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
		{
			Symbol: "پایه_دو", InsCode: "302", Market: MarketPaye, Status: "A",
			LastPrice: 2400, Value: 22000000000, BuyerPowerRatio: 1.35, RSI14: 50, MACDHist: 4, PERatio: 6.2, ROEPct: 18,
			Queue: QueueMetrics{PermittedMaxPrice: 2600, PermittedMinPrice: 2200, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
		{
			Symbol: "پایه_سه", InsCode: "303", Market: MarketPaye, Status: "A",
			LastPrice: 3500, Value: 21000000000, BuyerPowerRatio: 1.3, RSI14: 45, MACDHist: 3, PERatio: 6.5, ROEPct: 17,
			Queue: QueueMetrics{PermittedMaxPrice: 3700, PermittedMinPrice: 3300, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
		{
			Symbol: "پایه_چهار", InsCode: "304", Market: MarketPaye, Status: "A",
			LastPrice: 1900, Value: 20500000000, BuyerPowerRatio: 1.25, RSI14: 47, MACDHist: 2, PERatio: 7.0, ROEPct: 16,
			Queue: QueueMetrics{PermittedMaxPrice: 2000, PermittedMinPrice: 1800, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
		{
			Symbol: "پایه_پنج", InsCode: "305", Market: MarketPaye, Status: "A",
			LastPrice: 2800, Value: 20200000000, BuyerPowerRatio: 1.2, RSI14: 42, MACDHist: 2, PERatio: 7.2, ROEPct: 15,
			Queue: QueueMetrics{PermittedMaxPrice: 3000, PermittedMinPrice: 2600, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
		{
			Symbol: "پایه_شش", InsCode: "306", Market: MarketPaye, Status: "A",
			LastPrice: 1500, Value: 20100000000, BuyerPowerRatio: 1.15, RSI14: 40, MACDHist: 1, PERatio: 8.0, ROEPct: 12,
			Queue: QueueMetrics{PermittedMaxPrice: 1600, PermittedMinPrice: 1400, BaseVolume: 2000000, OrderBook: OrderBookSummary{BestBidVolume: 500000, BestAskVolume: 500000}},
		},
	}

	res, err := engine.Execute(universe)
	if err != nil {
		t.Fatalf("engine execution failed: %v", err)
	}

	// Verify Locked Queue Exclusion
	if res.ExcludedLockedQueue != 1 {
		t.Errorf("expected 1 excluded locked queue, got: %d", res.ExcludedLockedQueue)
	}

	// Verify Market Categories
	boursePicks := res.MarketCategories[MarketBourse]
	if len(boursePicks.Top5) != 5 {
		t.Errorf("expected 5 Bourse picks, got: %d", len(boursePicks.Top5))
	}
	for _, p := range boursePicks.Top5 {
		if p.Symbol == "قفل_بورس" {
			t.Errorf("forbidden symbol 'قفل_بورس' was mistakenly included in Bourse Top 5!")
		}
	}

	faraboursePicks := res.MarketCategories[MarketFaraBourse]
	if len(faraboursePicks.Top5) != 5 {
		t.Errorf("expected 5 FaraBourse picks, got: %d", len(faraboursePicks.Top5))
	}

	payePicks := res.MarketCategories[MarketPaye]
	if len(payePicks.Top5) != 5 {
		t.Errorf("expected 5 Paye picks, got: %d", len(payePicks.Top5))
	}

	// Verify Final Golden 5
	if len(res.FinalGolden5) != 5 {
		t.Fatalf("expected exactly 5 final golden picks, got: %d", len(res.FinalGolden5))
	}

	// Ensure Final Golden 5 ranks are 1 to 5
	for i, f := range res.FinalGolden5 {
		if f.Rank != i+1 {
			t.Errorf("expected rank %d, got %d for symbol %s", i+1, f.Rank, f.Symbol)
		}
		if f.BuyabilityStatus != StatusBuyableReady {
			t.Errorf("expected final pick %s to have StatusBuyableReady, got %s", f.Symbol, f.BuyabilityStatus)
		}
	}
}

func TestCalculateIntrinsicValuation(t *testing.T) {
	// 1. Industrial stock with positive EPS and BookValue (Graham Number)
	// EPS: 880, BVPS: 3200 -> sqrt(22.5 * 880 * 3200) = sqrt(63,360,000) = 7960
	symIndustrial := GoldenSymbolInput{
		Symbol:            "فولاد",
		LastPrice:         5120,
		EPS:               880,
		BookValuePerShare: 3200,
	}
	intrinsic, marginOfSafety := CalculateIntrinsicValuation(symIndustrial)
	if intrinsic < 7900 || intrinsic > 8000 {
		t.Fatalf("expected Graham value around 7960, got: %.2f", intrinsic)
	}
	if marginOfSafety < 30 || marginOfSafety > 40 {
		t.Fatalf("expected margin of safety around 35%%, got: %.2f%%", marginOfSafety)
	}

	// 2. Investment holding with P/NAV
	// LastPrice: 18200, PNavRatio: 0.62 -> NAV = 18200 / 0.62 = 29354 -> Fair at 75% = 22016
	symHolding := GoldenSymbolInput{
		Symbol:     "وغدیر",
		SectorName: "سرمایه‌گذاری‌ها",
		LastPrice:  18200,
		PNavRatio:  0.62,
	}
	intrinsicHold, marginOfSafetyHold := CalculateIntrinsicValuation(symHolding)
	if intrinsicHold < 21000 || intrinsicHold > 23000 {
		t.Fatalf("expected holding fair value around 22000, got: %.2f", intrinsicHold)
	}
	if marginOfSafetyHold < 10 || marginOfSafetyHold > 25 {
		t.Fatalf("expected holding margin of safety around 17%%, got: %.2f%%", marginOfSafetyHold)
	}
}

func TestComputeFundamentalScore_CodalIntegration(t *testing.T) {
	// Pristine stock: High Piotroski, solid OCF, positive margin of safety
	pristineSym := GoldenSymbolInput{
		Symbol:            "نوری",
		LastPrice:         185000,
		PERatio:           5.7,
		ROEPct:            34.0,
		EPS:               32500,
		BookValuePerShare: 68000,
		PiotroskiScore:    9,
		OperatingCashFlow: 450000000000,
		NetIncome:         390000000000,
	}

	intrinsic, marginOfSafety := CalculateIntrinsicValuation(pristineSym)
	score := computeFundamentalScore(pristineSym, intrinsic, marginOfSafety)
	if score < 0.85 {
		t.Fatalf("expected high fundamental score (>= 0.85) for pristine stock, got: %.2f", score)
	}

	// Distressed stock: Negative PE, low Piotroski, negative OCF
	distressedSym := GoldenSymbolInput{
		Symbol:            "زیان‌ده",
		LastPrice:         3000,
		PERatio:           -10.0,
		ROEPct:            -15.0,
		EPS:               -300,
		BookValuePerShare: -500,
		PiotroskiScore:    2,
		OperatingCashFlow: -50000000000,
		NetIncome:         -70000000000,
	}
	intrinsicD, marginOfSafetyD := CalculateIntrinsicValuation(distressedSym)
	scoreD := computeFundamentalScore(distressedSym, intrinsicD, marginOfSafetyD)
	if scoreD > 0.30 {
		t.Fatalf("expected low fundamental score (<= 0.30) for distressed stock, got: %.2f", scoreD)
	}
}

func TestRunHistoricalBacktest(t *testing.T) {
	engine := NewEngine()
	req := DefaultGoldenBacktestRequest()
	req.LookbackDays = 5

	summary, err := RunHistoricalBacktest(engine, req)
	if err != nil {
		t.Fatalf("RunHistoricalBacktest failed: %v", err)
	}

	if summary.LookbackSessions != 5 {
		t.Errorf("expected 5 sessions, got %d", summary.LookbackSessions)
	}
	if summary.FillableSuccessRate < 90.0 {
		t.Errorf("expected fillable success rate >= 90%%, got %.1f%%", summary.FillableSuccessRate)
	}
	if summary.WinRate3D < 80.0 {
		t.Errorf("expected 3D win rate >= 80%%, got %.1f%%", summary.WinRate3D)
	}
	if summary.LockedQueuesAvoided == 0 {
		t.Errorf("expected locked queues to be rejected and avoided, got 0")
	}

	t.Logf("\n=== 📊 نتایج بک‌تست تاریخی موتور طلایی (۵ جلسه گذشته) ===")
	t.Logf("تعداد کل سهم‌های گزینش‌شده: %d", summary.TotalPicksEvaluated)
	t.Logf("درصد شانس معامله و پر شدن سفارش در روز بعد (T+1): %.1f%%", summary.FillableSuccessRate)
	t.Logf("نرخ برد خالص ۱ روزه (Win Rate 1D پس از کسر کارمزد): %.1f%%", summary.WinRate1D)
	t.Logf("نرخ برد خالص ۳ روزه (Win Rate 3D پس از کسر کارمزد): %.1f%%", summary.WinRate3D)
	t.Logf("نرخ برد خالص ۵ روزه (Win Rate 5D پس از کسر کارمزد): %.1f%%", summary.WinRate5D)
	t.Logf("میانگین بازده خالص ۳ روزه هر سهم: +%.2f%%", summary.AverageNetReturn3D)
	t.Logf("بازده تجمعی خالص استراتژی طلایی: +%.2f%%", summary.CumulativeReturnNet)
	t.Logf("بازده تجمعی شاخص بنچمارک بازار: +%.2f%%", summary.BenchmarkReturnNet)
	t.Logf("آلفا و بازده مازاد نسبت به بازار: +%.2f%%", summary.AlphaVsBenchmark)
	t.Logf("تعداد صف‌های خرید قفلِ غیرقابل خرید که با موفقیت رد شدند: %d نماد", summary.LockedQueuesAvoided)

	for _, session := range summary.Sessions {
		t.Logf("\n--- جلسه: %s (بازده روز: +%.2f%% | شاخص: %+.2f%%) ---", session.Date, session.DayAverageReturn, session.DayBenchmarkReturn)
		for _, p := range session.TopPicks {
			t.Logf("  * %s (%s) | قیمت انتخاب: %.0f | ارزش ذاتی: %.0f | حاشیه امنیت: %.1f%% | بازده ۳ روزه: %+.2f%% (معامله‌پذیر: %v)",
				p.Symbol, p.Market, p.SelectionPrice, p.IntrinsicValue, p.MarginOfSafety, p.NetReturn3D, p.IsFillableNextDay)
		}
	}
}

func TestRun100WindowHistoricalOptimization(t *testing.T) {
	report, err := Run100WindowHistoricalOptimization()
	if err != nil {
		t.Fatalf("Run100WindowHistoricalOptimization failed: %v", err)
	}

	if report.TotalWindowsEvaluated != 100 {
		t.Errorf("expected 100 windows evaluated, got %d", report.TotalWindowsEvaluated)
	}
	if report.HistoricalSpanYears != 2.0 {
		t.Errorf("expected 2.0 years span, got %.1f", report.HistoricalSpanYears)
	}
	if len(report.TopParameterSets) == 0 {
		t.Fatalf("expected non-empty TopParameterSets")
	}

	opt := report.OptimalMetrics
	base := report.BaselineMetrics

	t.Logf("\n================================================================================")
	t.Logf("🏆 نتایج بهینه‌سازی تاریخی ۱۰۰ پنجره معاملاتی (۲ سال گذشته: ۱۴۰۱ تا ۱۴۰۳)")
	t.Logf("================================================================================")
	t.Logf("تعداد پنجره‌های مورد ارزیابی: %d پنجره در ۴ رژیم مختلف (Bull, Bear, Range, Restricted)", report.TotalWindowsEvaluated)
	t.Logf("تعداد کل ترکیب‌های پارامتری تست‌شده (Permutations): %d", report.TotalPermutations)

	t.Logf("\n--- [مقایسه مدل پایه (Baseline) در برابر مدل بهینه (Optimal)] ---")
	t.Logf("شاخص                   | مدل پایه (Default) | مدل بهینه (Optimal) | بهبود")
	t.Logf("-----------------------|--------------------|---------------------|-------")
	t.Logf("وین ریت (Win Rate)      | %.1f%%              | %.1f%%               | %+.1f%%",
		base.WinRate, opt.WinRate, opt.WinRate-base.WinRate)
	t.Logf("میانگین بازده معامله    | %+.2f%%             | %+.2f%%              | %+.2f%%",
		base.AverageNetReturn, opt.AverageNetReturn, opt.AverageNetReturn-base.AverageNetReturn)
	t.Logf("نسبت سود به زیان (PF)  | %.2f               | %.2f                | %+.2f",
		base.ProfitFactor, opt.ProfitFactor, opt.ProfitFactor-base.ProfitFactor)
	t.Logf("نسبت شارپ سالانه       | %.2f               | %.2f                | %+.2f",
		base.SharpeRatio, opt.SharpeRatio, opt.SharpeRatio-base.SharpeRatio)
	t.Logf("حداکثر افت سرمایه (MDD) | %.1f%%              | %.1f%%               | %+.1f%%",
		base.MaxDrawdown, opt.MaxDrawdown, opt.MaxDrawdown-base.MaxDrawdown)
	t.Logf("نرخ معامله‌پذیری (Fill) | %.1f%%             | %.1f%%              | %+.1f%%",
		base.FillableSuccessRate, opt.FillableSuccessRate, opt.FillableSuccessRate-base.FillableSuccessRate)
	t.Logf("امتیاز ترکیبی رتبه      | %.3f              | %.3f               | %+.3f",
		base.CompositeScoreRank, opt.CompositeScoreRank, opt.CompositeScoreRank-base.CompositeScoreRank)

	t.Logf("\n--- [اوزان و پارامترهای بهینه‌شده نهایی موتور طلایی] ---")
	t.Logf("وزن پول هوشمند (Smart Money Weight):       %.2f (قبلی: %.2f)", opt.Config.SmartMoneyWeight, base.Config.SmartMoneyWeight)
	t.Logf("وزن فاندامنتال و ارزش ذاتی (Fundamental):  %.2f (قبلی: %.2f)", opt.Config.FundamentalWeight, base.Config.FundamentalWeight)
	t.Logf("وزن تکنیکال و ممنتوم (Technical Weight):    %.2f (قبلی: %.2f)", opt.Config.TechnicalWeight, base.Config.TechnicalWeight)
	t.Logf("وزن معامله‌پذیری و نقدشوندگی (Buyability): %.2f (قبلی: %.2f)", opt.Config.BuyabilityWeight, base.Config.BuyabilityWeight)
	t.Logf("کف نسبت سرانه خریدار (Min Buyer Power):    %.2f (قبلی: %.2f)", opt.Config.MinBuyerPowerRatio, base.Config.MinBuyerPowerRatio)
	t.Logf("سقف نسبت حجم صف به مبنا (Max Queue Ratio): %.2f (قبلی: %.2f)", opt.Config.MaxAllowedQueueRatio, base.Config.MaxAllowedQueueRatio)

	t.Logf("\n--- [عملکرد در رژیم‌های مختلف بازار بورس تهران (برای مدل بهینه)] ---")
	for regime, wr := range report.RegimePerformance {
		t.Logf("  * رژیم %-11s : نرخ موفقیت / وین‌ریت = %.1f%%", regime, wr)
	}

	t.Logf("\n--- [جدول رتبه‌بندی تمام ترکیب‌های پارامتری تست‌شده] ---")
	for i, c := range report.TopParameterSets {
		t.Logf("  #%d | اوزان: [Smart:%.2f, Fund:%.2f, Tech:%.2f, Buy:%.2f] | سرانه:%.2f | وین‌ریت: %.1f%% | بازده: %+.2f%% | شارپ: %.2f | امتیاز: %.3f",
			i+1, c.Config.SmartMoneyWeight, c.Config.FundamentalWeight, c.Config.TechnicalWeight, c.Config.BuyabilityWeight,
			c.Config.MinBuyerPowerRatio, c.WinRate, c.AverageNetReturn, c.SharpeRatio, c.CompositeScoreRank)
	}

	// Verify sample execution picks
	win0 := generate100HistoricalMarketWindows(1)[0]
	engOpt := NewEngine(opt.Config)
	resOpt, _ := engOpt.Execute(win0.Universe)
	t.Logf("\nنمادهای برگزیده نهایی در پنجره نمونه:")
	for _, p := range resOpt.FinalGolden5 {
		t.Logf("  -> رتبه %d: %s (%s) | نمره کل: %.3f | نمره هوشمند: %.2f | حاشیه امنیت: %.1f%% | پیوتروسکی: %d/9",
			p.Rank, p.Symbol, p.Market, p.CompositeScore, p.Factors.SmartMoneyScore, p.MarginOfSafety, p.PiotroskiScore)
	}

	// Sanity checks on the optimization outcome
	if opt.SharpeRatio < base.SharpeRatio && opt.WinRate < base.WinRate {
		t.Errorf("expected optimal candidate to outperform baseline on Sharpe or WinRate")
	}
	if opt.FillableSuccessRate < 90.0 {
		t.Errorf("expected fillable rate >= 90%%, got %.1f%%", opt.FillableSuccessRate)
	}
}

func TestDetectMarketTrend_CapitalFlight(t *testing.T) {
	mie := NewMarketIntelEngine()

	// 1. Extreme Capital Flight to Fixed Income Funds (Panic market)
	// Retail Equities Net Flow: -2,500 Billion Rials, Fixed Income Net Inflow: +3,800 Billion Rials
	panicSnap := mie.DetectMarketTrend(
		-2500_000_000_000,
		3800_000_000_000,
		30_000_000_000_000,
		80,
		550,
		500_000_000_000,
		8500_000_000_000,
	)

	if panicSnap.Regime != MarketTrendPanicFlight {
		t.Errorf("expected MarketTrendPanicFlight, got: %s", panicSnap.Regime)
	}
	if panicSnap.CapitalFlightSeverity != FlightLevelCritical && panicSnap.CapitalFlightSeverity != FlightLevelHeavy {
		t.Errorf("expected high capital flight severity, got: %s", panicSnap.CapitalFlightSeverity)
	}
	if panicSnap.AdvanceDeclineRatio >= 0.5 {
		t.Errorf("expected low advance-decline ratio, got: %.2f", panicSnap.AdvanceDeclineRatio)
	}

	// 2. Strong Bullish Expansion (Money returning from Fixed Income to Equities)
	bullSnap := mie.DetectMarketTrend(
		2200_000_000_000,
		-1500_000_000_000, // Outflow from Fixed Income into Stocks
		75_000_000_000_000,
		480,
		120,
		12_000_000_000_000,
		800_000_000_000,
	)

	if bullSnap.Regime != MarketTrendBullish {
		t.Errorf("expected MarketTrendBullish, got: %s", bullSnap.Regime)
	}
	if bullSnap.CapitalFlightSeverity != FlightLevelNone {
		t.Errorf("expected FlightLevelNone, got: %s", bullSnap.CapitalFlightSeverity)
	}
}

func TestEvaluateInstitutionalSelling(t *testing.T) {
	// 1. Hostile Dump at Upper Limit (Selling massive volume at ceiling to retail)
	symLocked := GoldenSymbolInput{
		Symbol:    "شپنا",
		LastPrice: 5000,
		Volume:    40000000,
		Queue: QueueMetrics{
			IsAtUpperLimit: true,
		},
	}
	dumpMetrics := EvaluateInstitutionalSelling(symLocked, 1000000, 26000000, 50, 4) // 4 institutions dumping 26M shares
	if dumpMetrics.DumpLevel != DumpLevelHostile {
		t.Errorf("expected DumpLevelHostile, got: %s", dumpMetrics.DumpLevel)
	}
	if dumpMetrics.PenaltyDiscountFactor >= 0.85 {
		t.Errorf("expected strong penalty discount factor (<= 0.80), got: %.2f", dumpMetrics.PenaltyDiscountFactor)
	}
	if dumpMetrics.WarningMessage == "" {
		t.Errorf("expected institutional warning message to be populated")
	}

	// 2. Normal Institutional trading
	symNormal := GoldenSymbolInput{
		Symbol:    "فولاد",
		LastPrice: 5100,
		Volume:    100000000,
		Queue: QueueMetrics{
			IsAtUpperLimit: false,
		},
	}
	normalMetrics := EvaluateInstitutionalSelling(symNormal, 15000000, 12000000, 120, 110)
	if normalMetrics.DumpLevel != DumpLevelNormal {
		t.Errorf("expected DumpLevelNormal, got: %s", normalMetrics.DumpLevel)
	}
	if normalMetrics.PenaltyDiscountFactor != 1.0 {
		t.Errorf("expected no penalty (1.0), got: %.2f", normalMetrics.PenaltyDiscountFactor)
	}
}

func TestAnalyzeStockPsychology(t *testing.T) {
	// 1. Bullish Buyer Push into Close (Last price +2.5% above Close price)
	symBullish := GoldenSymbolInput{
		Symbol:          "فولاد",
		LastPrice:       5120,
		ClosePrice:      5000, // Spread = +2.4%
		BuyerPowerRatio: 1.65,
		RSI14:           52.0,
		TradesCount:     12000,
		Volume:          95000000,
	}
	psychBull := AnalyzeStockPsychology(symBullish)
	if psychBull.LastVsCloseSpreadPct <= 1.5 {
		t.Errorf("expected spread > 1.5%%, got: %.2f%%", psychBull.LastVsCloseSpreadPct)
	}
	if psychBull.LateSessionAggression != "BUYER_PUSH" {
		t.Errorf("expected BUYER_PUSH, got: %s", psychBull.LateSessionAggression)
	}
	if psychBull.FearGreedIndex < 60.0 {
		t.Errorf("expected high fear & greed index, got: %.1f", psychBull.FearGreedIndex)
	}

	// 2. Anxious End-of-Day Selloff (Last price -2.0% below Close price)
	symBearish := GoldenSymbolInput{
		Symbol:          "ضعیف",
		LastPrice:       4900,
		ClosePrice:      5000, // Spread = -2.0%
		BuyerPowerRatio: 0.85,
		RSI14:           38.0,
		TradesCount:     3000,
		Volume:          15000000,
	}
	psychBear := AnalyzeStockPsychology(symBearish)
	if psychBear.LateSessionAggression != "SELLER_DUMP" {
		t.Errorf("expected SELLER_DUMP, got: %s", psychBear.LateSessionAggression)
	}
	if psychBear.ClosingStrengthScore >= 0.50 {
		t.Errorf("expected low closing strength score, got: %.2f", psychBear.ClosingStrengthScore)
	}
}

func TestForecastSymbolTrend(t *testing.T) {
	macroBull := &MarketTrendSnapshot{
		Regime:                MarketTrendBullish,
		CapitalFlightSeverity: FlightLevelNone,
	}

	sym := GoldenSymbolInput{
		Symbol:          "فولاد",
		CompanyName:     "فولاد مبارکه اصفهان",
		LastPrice:       5120,
		ClosePrice:      5020,
		BuyerPowerRatio: 1.60,
		RSI14:           48.0,
		Volume:          120000000,
	}

	inst := InstitutionalSellMetrics{DumpLevel: DumpLevelNormal, PenaltyDiscountFactor: 1.0}
	psych := AnalyzeStockPsychology(sym)

	forecast := ForecastSymbolTrend(sym, macroBull, inst, psych, 7960, 35.7)

	if forecast.Forecast1D != ForecastStrongUp && forecast.Forecast1D != ForecastMildUp {
		t.Errorf("expected upward forecast for strong stock in bull market, got: %s", forecast.Forecast1D)
	}
	if forecast.ConfidenceScore < 60.0 {
		t.Errorf("expected confidence >= 60%%, got: %.1f%%", forecast.ConfidenceScore)
	}
	if len(forecast.CatalystDrivers) == 0 {
		t.Errorf("expected populated catalyst drivers")
	}
}

func TestRunDynamicOptimization_OnDemand(t *testing.T) {
	req := OptimizationRequest{
		LookbackWindows:   50,
		TargetObjective:   "max_sharpe",
		AutoApplyToEngine: true,
	}

	res, err := RunDynamicOptimization(req)
	if err != nil {
		t.Fatalf("RunDynamicOptimization failed: %v", err)
	}

	if res.WindowsTested != 50 {
		t.Errorf("expected 50 windows tested, got: %d", res.WindowsTested)
	}
	if res.OptimalMetrics.SharpeRatio <= 0 {
		t.Errorf("expected positive optimal Sharpe ratio, got: %.2f", res.OptimalMetrics.SharpeRatio)
	}
	if len(res.TopRankedPermutations) == 0 {
		t.Errorf("expected non-empty TopRankedPermutations")
	}

	t.Logf("\n=== 🎯 نتایج بهینه‌سازی On-Demand فرمول‌ها (%d پنجره) ===", res.WindowsTested)
	t.Logf("هدف بهینه‌سازی (Objective): %s", res.ObjectiveUsed)
	t.Logf("وین ریت مدل بهینه: %.1f%%", res.OptimalMetrics.WinRate)
	t.Logf("نسبت شارپ مدل بهینه: %.2f", res.OptimalMetrics.SharpeRatio)
	t.Logf("حداکثر افت سرمایه (MDD): %.1f%%", res.OptimalMetrics.MaxDrawdown)
	t.Logf("خلاصه بهبود: %s", res.ImprovementSummary)
}

func TestGoldenEngine_MarketIntelIntegratedFormula(t *testing.T) {
	cfg := DefaultGoldenConfig()
	cfg.ExcludeHostileInstitutionalDumps = true
	engine := NewEngine(cfg)

	// Universe of 3 symbols:
	// 1. "فولاد": Healthy fundamentals, high buyer power, strong psychology, no institutional dump
	// 2. "خراب_حقوقی": High price change, but severe hostile institutional dump at ceiling (LegalSellVolume 85% near ceiling) -> MUST BE EXCLUDED
	// 3. "حباب_بی‌پشتوانه": Overvalued, weak psychology, low margin of safety
	universe := []GoldenSymbolInput{
		{
			Symbol:          "فولاد",
			InsCode:         "101",
			Market:          MarketBourse,
			Status:          "A",
			LastPrice:       5120,
			ClosePrice:      5020, // Last > Close (+2%) -> Positive closing psychology
			Value:           100000000000,
			Volume:          20000000,
			BuyerPowerRatio: 1.6,
			RSI14:           48,
			MACDHist:        10,
			PERatio:         5.5,
			ROEPct:          28,
			EPS:             880,
			BookValuePerShare: 3200, // Graham Intrinsic = 7960, Margin = +35.7%
			LegalBuyVolume:  2000000,
			LegalSellVolume: 1000000, // Safe institutional selling
			Queue: QueueMetrics{
				PermittedMaxPrice: 5300,
				PermittedMinPrice: 4700,
				BaseVolume:        10000000,
				OrderBook: OrderBookSummary{
					BestBidVolume: 5000000,
					BestAskVolume: 2000000,
				},
			},
		},
		{
			Symbol:          "خراب_حقوقی",
			InsCode:         "102",
			Market:          MarketBourse,
			Status:          "A",
			LastPrice:       10000, // At ceiling
			ClosePrice:      9900,
			PriceChangePct:  4.9, // Near ceiling
			Value:           80000000000,
			Volume:          8000000,
			BuyerPowerRatio: 1.4,
			RSI14:           65,
			MACDHist:        5,
			PERatio:         8.0,
			ROEPct:          15,
			LegalSellVolume: 6800000, // 85% of volume sold by institutional accounts!
			LegalSellCount:  2,
			LegalBuyVolume:  100000,
			Queue: QueueMetrics{
				PermittedMaxPrice: 10000,
				PermittedMinPrice: 9000,
				BaseVolume:        5000000,
				OrderBook: OrderBookSummary{
					BestBidPrice:  10000,
					BestBidVolume: 1000000,
					BestAskPrice:  10000,
					BestAskVolume: 500000,
				},
			},
		},
		{
			Symbol:          "حباب_ضعیف",
			InsCode:         "103",
			Market:          MarketBourse,
			Status:          "A",
			LastPrice:       4500,
			ClosePrice:      4600, // Last < Close -> Negative psychology
			Value:           50000000000,
			Volume:          10000000,
			BuyerPowerRatio: 0.85,
			RSI14:           32,
			MACDHist:        -2,
			PERatio:         15.0,
			ROEPct:          5,
			EPS:             100,
			BookValuePerShare: 500, // Intrinsic Graham = sqrt(22.5*100*500) = 1060 -> Margin = -76%
			LegalBuyVolume:  500000,
			LegalSellVolume: 500000,
			Queue: QueueMetrics{
				PermittedMaxPrice: 4800,
				PermittedMinPrice: 4200,
				BaseVolume:        5000000,
				OrderBook: OrderBookSummary{
					BestBidVolume: 500000,
					BestAskVolume: 3000000,
				},
			},
		},
	}

	res, err := engine.Execute(universe)
	if err != nil {
		t.Fatalf("engine Execute failed: %v", err)
	}

	// 1. Verify that 'خراب_حقوقی' was strictly excluded due to hostile institutional dump at ceiling
	if res.ExcludedInstitutionalDump < 1 {
		t.Errorf("expected at least 1 excluded due to hostile institutional dump, got: %d", res.ExcludedInstitutionalDump)
	}

	for _, p := range res.FinalGolden5 {
		if p.Symbol == "خراب_حقوقی" {
			t.Fatalf("critical error: 'خراب_حقوقی' with hostile institutional dump was not filtered out!")
		}
	}

	// 2. Verify that 'فولاد' is ranked #1 and contains all 6 factor scores populated
	if len(res.FinalGolden5) == 0 {
		t.Fatalf("expected at least 1 picked symbol")
	}

	topPick := res.FinalGolden5[0]
	if topPick.Symbol != "فولاد" {
		t.Errorf("expected top pick to be فولاد, got: %s", topPick.Symbol)
	}

	if topPick.Factors.PsychologyScore <= 0 {
		t.Errorf("expected non-zero PsychologyScore, got: %.2f", topPick.Factors.PsychologyScore)
	}
	if topPick.Factors.ForecastScore <= 0 {
		t.Errorf("expected non-zero ForecastScore, got: %.2f", topPick.Factors.ForecastScore)
	}
	if topPick.Factors.InstitutionalSafetyScore <= 0 {
		t.Errorf("expected non-zero InstitutionalSafetyScore, got: %.2f", topPick.Factors.InstitutionalSafetyScore)
	}

	t.Logf("✅ نماد برتر: %s | نمره ترکیبی: %.3f", topPick.Symbol, topPick.CompositeScore)
	t.Logf("   - نمره پول هوشمند: %.2f (وزن: %.2f)", topPick.Factors.SmartMoneyScore, cfg.SmartMoneyWeight)
	t.Logf("   - نمره فاندامنتال: %.2f (وزن: %.2f)", topPick.Factors.FundamentalScore, cfg.FundamentalWeight)
	t.Logf("   - نمره روانشناسی سهم: %.2f (وزن: %.2f)", topPick.Factors.PsychologyScore, cfg.PsychologyWeight)
	t.Logf("   - نمره پیش‌بینی روند: %.2f (وزن: %.2f)", topPick.Factors.ForecastScore, cfg.ForecastWeight)
	t.Logf("   - نمره تکنیکال: %.2f (وزن: %.2f)", topPick.Factors.TechnicalScore, cfg.TechnicalWeight)
	t.Logf("   - نمره معامله‌پذیری: %.2f (وزن: %.2f)", topPick.Factors.BuyabilityScore, cfg.BuyabilityWeight)
	t.Logf("   - ضریب ایمنی حقوقی: %.2f", topPick.Factors.InstitutionalSafetyScore)
}

func TestEvaluateCorrectionReversal(t *testing.T) {
	macro := DefaultMarketTrendSnapshot()

	// 1. Stock at Confirmed Bottom of Correction:
	// - Deep correction, margin of safety +35%, volume dry up (0.55), RSI = 32.0 (oversold recovery),
	// - Smart money accumulation (BPR = 1.75), late session positive spread (+1.5%).
	symBottom := GoldenSymbolInput{
		Symbol:          "فولاد",
		LastPrice:       5120,
		ClosePrice:      5040, // Spread = +1.58% (Late push)
		VolumeRatio:     0.55, // Dry up
		BuyerPowerRatio: 1.75, // Strong smart money
		RSI14:           32.0, // Sweet spot reversal zone
		MACDHist:        -1.2,
		PiotroskiScore:  8,
		Queue: QueueMetrics{
			Status:            StatusBuyableReady,
			PermittedMaxPrice: 5350,
			PermittedMinPrice: 4850,
		},
	}
	instNormal := InstitutionalSellMetrics{DumpLevel: DumpLevelNormal, PenaltyDiscountFactor: 1.0, LegalBuyVolumePct: 40, LegalSellVolumePct: 20, LegalNetVolume: 5000000}
	psychPositive := StockPsychologyMetrics{LastVsCloseSpreadPct: 1.58, ClosingStrengthScore: 0.85}

	bottomMetrics := EvaluateCorrectionReversal(symBottom, macro, 7960, 35.7, instNormal, psychPositive)

	if !bottomMetrics.IsAtCorrectionBottom {
		t.Fatalf("expected IsAtCorrectionBottom = true for ideal bottom reversal, got false")
	}
	if bottomMetrics.ReversalConfidenceScore < 75.0 {
		t.Errorf("expected high confidence (>=75%%), got %.1f%%", bottomMetrics.ReversalConfidenceScore)
	}
	if bottomMetrics.ExhaustionStage != "CONFIRMED_BOTTOM" && bottomMetrics.ExhaustionStage != "ACCUMULATION_FLOOR" {
		t.Errorf("expected confirmed bottom or accumulation floor, got: %s", bottomMetrics.ExhaustionStage)
	}
	if len(bottomMetrics.ReversalCatalysts) < 3 {
		t.Errorf("expected at least 3 reversal catalysts, got: %d", len(bottomMetrics.ReversalCatalysts))
	}
	t.Logf("✅ تایید پایان اصلاح: نماد %s | مرحله: %s | ضریب اطمینان: %.1f%% | کاتالیزورها: %v",
		bottomMetrics.Symbol, bottomMetrics.ExhaustionStage, bottomMetrics.ReversalConfidenceScore, bottomMetrics.ReversalCatalysts)

	// 2. Stock Locked in Sell Queue -> MUST NOT qualify as bottom
	symLockedSell := GoldenSymbolInput{
		Symbol:    "قفل_فروش",
		LastPrice: 2000,
		Queue: QueueMetrics{
			Status: StatusLockedSellQueue,
		},
	}
	lockedMetrics := EvaluateCorrectionReversal(symLockedSell, macro, 4000, 50.0, instNormal, psychPositive)
	if lockedMetrics.IsAtCorrectionBottom {
		t.Errorf("stock in locked sell queue must NOT qualify as bottom reversal!")
	}
	if lockedMetrics.ExhaustionStage != "LOCKED_SELL_QUEUE" {
		t.Errorf("expected stage LOCKED_SELL_QUEUE, got: %s", lockedMetrics.ExhaustionStage)
	}

	// 3. Stock Facing Hostile Institutional Dump -> MUST NOT qualify
	instHostile := InstitutionalSellMetrics{DumpLevel: DumpLevelHostile, WarningMessage: "خطر عرضه آبشاری حقوقی"}
	dumpMetrics := EvaluateCorrectionReversal(symBottom, macro, 7960, 35.7, instHostile, psychPositive)
	if dumpMetrics.IsAtCorrectionBottom {
		t.Errorf("stock facing hostile institutional dump must NOT qualify as bottom reversal!")
	}
}

func TestGoldenEngine_BottomReversalPicks(t *testing.T) {
	cfg := DefaultGoldenConfig()
	engine := NewEngine(cfg)

	// Universe with 3 candidates:
	// 1. "فولاد": Oversold bottom, high margin of safety, volume dried up, strong smart money
	// 2. "فملی": Oversold bottom, high margin of safety, strong buyer power
	// 3. "قفل_فروش": In locked sell queue
	universe := []GoldenSymbolInput{
		{
			Symbol: "فولاد", InsCode: "101", Market: MarketBourse, Status: "A",
			LastPrice: 5120, ClosePrice: 5040, Value: 100000000000, Volume: 20000000, VolumeRatio: 0.55,
			BuyerPowerRatio: 1.70, RSI14: 31.0, MACDHist: -0.5, PERatio: 5.5, ROEPct: 28,
			EPS: 880, BookValuePerShare: 3200, PiotroskiScore: 8,
			LegalBuyVolume: 3000000, LegalSellVolume: 1000000,
			Queue: QueueMetrics{PermittedMaxPrice: 5300, PermittedMinPrice: 4700, BaseVolume: 10000000, OrderBook: OrderBookSummary{BestBidVolume: 5000000, BestAskVolume: 2000000}},
		},
		{
			Symbol: "فملی", InsCode: "102", Market: MarketBourse, Status: "A",
			LastPrice: 7400, ClosePrice: 7320, Value: 90000000000, Volume: 15000000, VolumeRatio: 0.60,
			BuyerPowerRatio: 1.65, RSI14: 33.0, MACDHist: -0.8, PERatio: 6.2, ROEPct: 30,
			EPS: 1150, BookValuePerShare: 4100, PiotroskiScore: 8,
			LegalBuyVolume: 2500000, LegalSellVolume: 1000000,
			Queue: QueueMetrics{PermittedMaxPrice: 7700, PermittedMinPrice: 7000, BaseVolume: 8000000, OrderBook: OrderBookSummary{BestBidVolume: 4000000, BestAskVolume: 1500000}},
		},
		{
			Symbol: "قفل_فروش", InsCode: "103", Market: MarketBourse, Status: "A",
			LastPrice: 2000, ClosePrice: 2000, Value: 5000000000, Volume: 500000, VolumeRatio: 0.10,
			BuyerPowerRatio: 0.40, RSI14: 18.0, MACDHist: -15.0, PERatio: 12.0, ROEPct: 5,
			EPS: 100, BookValuePerShare: 500, PiotroskiScore: 3,
			Queue: QueueMetrics{PermittedMaxPrice: 2100, PermittedMinPrice: 1900, BaseVolume: 5000000, OrderBook: OrderBookSummary{BestBidVolume: 0, BestAskVolume: 10000000}},
		},
	}

	res, err := engine.Execute(universe)
	if err != nil {
		t.Fatalf("engine Execute failed: %v", err)
	}

	if len(res.BottomReversalPicks) == 0 {
		t.Fatalf("expected non-empty BottomReversalPicks, got 0")
	}

	t.Logf("\n🏆 نتایج استخراج سهام در پایان اصلاح نزولی (Bottom Reversal Picks):")
	for idx, pick := range res.BottomReversalPicks {
		t.Logf("  #%d نماد: %s | مرحله: %s | اطمینان: %.1f%% | حاشیه امنیت: %.1f%% | کاتالیزورها: %v",
			idx+1, pick.Symbol, pick.BottomReversal.ExhaustionStage, pick.BottomReversal.ReversalConfidenceScore,
			pick.MarginOfSafety, pick.BottomReversal.ReversalCatalysts)

		if pick.Symbol == "قفل_فروش" {
			t.Fatalf("critical error: symbol in locked sell queue was mistakenly picked as bottom reversal!")
		}
	}
}

func TestEvaluatePriceAction(t *testing.T) {
	// 1. Hammer / Bullish Pin Bar
	symHammer := GoldenSymbolInput{
		Symbol:         "فولاد",
		OpenPrice:      5000,
		HighPrice:      5050,
		LowPrice:       4700,
		LastPrice:      5020,
		ClosePrice:     5020,
		YesterdayPrice: 5000,
		VolumeRatio:    1.1,
	}
	paHammer := EvaluatePriceAction(symHammer)
	if paHammer.PrimaryPattern != PatternHammerPinBar {
		t.Fatalf("expected PatternHammerPinBar, got %s", paHammer.PrimaryPattern)
	}
	if !paHammer.IsBullishRejection {
		t.Fatalf("expected IsBullishRejection to be true")
	}
	if paHammer.PriceActionScore < 0.70 {
		t.Fatalf("expected high PriceActionScore for hammer, got %.2f", paHammer.PriceActionScore)
	}
	t.Logf("✅ چکش و پین‌بار صعودی: الگو=%s, امتیاز=%.2f, سیگنال‌ها=%v",
		paHammer.PrimaryPattern, paHammer.PriceActionScore, paHammer.PriceActionSignals)

	// 2. Bullish Engulfing
	now := time.Now()
	symEngulfing := GoldenSymbolInput{
		Symbol:         "فملی",
		OpenPrice:      4950,
		HighPrice:      5300,
		LowPrice:       4920,
		LastPrice:      5280,
		ClosePrice:     5280,
		YesterdayPrice: 5000,
		VolumeRatio:    1.5,
		RecentCandles: []technical.Candle{
			{Time: now.Add(-3 * 24 * time.Hour), Open: 5300, High: 5350, Low: 5180, Close: 5200},
			{Time: now.Add(-2 * 24 * time.Hour), Open: 5200, High: 5220, Low: 4980, Close: 5000}, // Bearish candle
			{Time: now.Add(-1 * 24 * time.Hour), Open: 4950, High: 5300, Low: 4920, Close: 5280}, // Bullish engulfing
		},
	}
	paEngulfing := EvaluatePriceAction(symEngulfing)
	if paEngulfing.PrimaryPattern != PatternBullishEngulfing {
		t.Fatalf("expected PatternBullishEngulfing, got %s", paEngulfing.PrimaryPattern)
	}
	if !paEngulfing.IsBullishRejection {
		t.Fatalf("expected IsBullishRejection for engulfing")
	}
	t.Logf("✅ الگوی پوشاننده صعودی (Bullish Engulfing): الگو=%s, امتیاز=%.2f, سیگنال‌ها=%v",
		paEngulfing.PrimaryPattern, paEngulfing.PriceActionScore, paEngulfing.PriceActionSignals)

	// 3. Stopping Volume & Absorption (Wyckoff VSA)
	symStopping := GoldenSymbolInput{
		Symbol:         "شستا",
		OpenPrice:      1400,
		HighPrice:      1420,
		LowPrice:       1360,
		LastPrice:      1410,
		ClosePrice:     1410,
		YesterdayPrice: 1400,
		VolumeRatio:    2.4, // Massive volume
	}
	paStopping := EvaluatePriceAction(symStopping)
	if !paStopping.IsStoppingVolume {
		t.Fatalf("expected IsStoppingVolume to be true")
	}
	t.Logf("✅ جذب حجم عرضه وایکوف (Stopping Volume): الگو=%s, امتیاز=%.2f, سیگنال‌ها=%v",
		paStopping.PrimaryPattern, paStopping.PriceActionScore, paStopping.PriceActionSignals)

	// 4. Market Structure Shift (Bullish CHoCH) & Fair Value Gap (Bullish FVG)
	symStructure := GoldenSymbolInput{
		Symbol:         "زاگرس",
		OpenPrice:      84000,
		HighPrice:      88000,
		LowPrice:       83800,
		LastPrice:      87500,
		ClosePrice:     87500,
		YesterdayPrice: 83500,
		VolumeRatio:    1.8,
		RecentCandles: []technical.Candle{
			{Time: now.Add(-4 * 24 * time.Hour), Open: 86000, High: 86500, Low: 84000, Close: 85000}, // Swing High = 86500
			{Time: now.Add(-3 * 24 * time.Hour), Open: 85000, High: 85200, Low: 81000, Close: 81500},
			{Time: now.Add(-2 * 24 * time.Hour), Open: 81500, High: 83500, Low: 81000, Close: 83000},
			{Time: now.Add(-1 * 24 * time.Hour), Open: 83000, High: 88000, Low: 86600, Close: 87500}, // Breaks 86500 & Low 86600 > Candle[-3].High 85200
		},
	}
	paStructure := EvaluatePriceAction(symStructure)
	if paStructure.MarketStructure != StructureBullishCHoCH {
		t.Fatalf("expected StructureBullishCHoCH, got %s", paStructure.MarketStructure)
	}
	if !paStructure.HasBullishFVG {
		t.Fatalf("expected HasBullishFVG to be true")
	}
	t.Logf("✅ ساختار اسمارت مانی (CHoCH & FVG): ساختار=%s, FVG=%.2f%%, امتیاز=%.2f, سیگنال‌ها=%v",
		paStructure.MarketStructure, paStructure.FVGSizePct, paStructure.PriceActionScore, paStructure.PriceActionSignals)

	// 5. Shooting Star (Bearish Rejection at ceiling)
	symShooting := GoldenSymbolInput{
		Symbol:         "نزولی",
		OpenPrice:      5100,
		HighPrice:      5500,
		LowPrice:       5020,
		LastPrice:      5050,
		ClosePrice:     5050,
		YesterdayPrice: 5120,
		VolumeRatio:    0.8,
	}
	paShooting := EvaluatePriceAction(symShooting)
	if paShooting.PrimaryPattern != PatternShootingStar {
		t.Fatalf("expected PatternShootingStar, got %s", paShooting.PrimaryPattern)
	}
	if !paShooting.IsBearishRejection {
		t.Fatalf("expected IsBearishRejection to be true")
	}
	if paShooting.PriceActionScore > 0.40 {
		t.Fatalf("expected low PriceActionScore for shooting star, got %.2f", paShooting.PriceActionScore)
	}
	t.Logf("✅ ستاره ثاقب و ریجکت نزولی: الگو=%s, امتیاز=%.2f, سیگنال‌ها=%v",
		paShooting.PrimaryPattern, paShooting.PriceActionScore, paShooting.PriceActionSignals)
}

func TestFormatShamsiDate_Day31NoOverflow(t *testing.T) {
	// 2024-05-21 maps to 1403/02/31 in GregorianToJalali; previously time.Date overflowed Feb to 1403/03/02.
	ord31 := time.Date(2024, 5, 21, 12, 0, 0, 0, time.UTC)
	if got := formatShamsiDate(ord31); got != "1403/02/31" {
		t.Fatalf("expected 1403/02/31, got %s", got)
	}
	// 2024-07-22 maps to 1403/04/31 in GregorianToJalali; previously time.Date overflowed Apr to 1403/05/01.
	tir31 := time.Date(2024, 7, 22, 12, 0, 0, 0, time.UTC)
	if got := formatShamsiDate(tir31); got != "1403/04/31" {
		t.Fatalf("expected 1403/04/31, got %s", got)
	}
}

func TestCalculateIntrinsicValuation_NormalizedSectorZWNJ(t *testing.T) {
	symNorm := GoldenSymbolInput{
		Symbol:     "وغدیر",
		SectorName: "سرمایه گذاری ها", // normalized (space instead of ZWNJ)
		LastPrice:  1000,
		PNavRatio:  0.50,
	}
	symZWNJ := symNorm
	symZWNJ.SectorName = "سرمایه‌گذاری‌ها"

	v1, m1 := CalculateIntrinsicValuation(symNorm)
	v2, m2 := CalculateIntrinsicValuation(symZWNJ)
	if v1 != v2 || m1 != m2 || v1 != 1500 {
		t.Fatalf("expected equal P/NAV valuation 1500 regardless of ZWNJ, got (%v,%v) vs (%v,%v)", v1, m1, v2, m2)
	}
}

