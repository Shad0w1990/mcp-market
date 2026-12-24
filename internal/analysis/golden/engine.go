package golden

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"mcp-market/internal/normalizer"
)

const (
	StatutoryDisclaimer = "کلیه محاسبات و گزینش‌های موتور طلایی (Golden Engine) کاملاً گذشته‌نگر، مبتنی بر فرمول‌های ریاضی دترمینستیک و ریزساختار عمق بازار بوده و به هیچ وجه سیگنال خرید قطعی، تضمین سود یا توصیه مالی محسوب نمی‌شوند."
)

// Engine executes the two-stage Golden Selection Algorithm.
type Engine struct {
	config GoldenConfig
}

// NewEngine constructs a new Golden Engine with the specified or default configuration.
func NewEngine(cfg ...GoldenConfig) *Engine {
	c := DefaultGoldenConfig()
	if len(cfg) > 0 {
		c = cfg[0]
	}
	return &Engine{config: c}
}

// Execute performs the multi-algorithm screening, market grouping, and two-stage selection.
func (e *Engine) Execute(universe []GoldenSymbolInput) (*GoldenScreenResult, error) {
	now := time.Now().UTC()
	cfg := e.config

	result := &GoldenScreenResult{
		EvaluatedAt:         now,
		TotalUniverseCount:  len(universe),
		MarketCategories:    make(map[MarketCategory]MarketGroupPicks),
		SectorCategories:    make(map[string]SectorGroupPicks),
		FinalGolden5:        make([]ScoredGoldenSymbol, 0, 5),
		StatutoryDisclaimer: StatutoryDisclaimer,
	}

	// Aggregate market-wide flow metrics to detect overall market trend & capital flight
	totalRetailFlow := 0.0
	totalRetailTradeValue := 0.0
	advances := 0
	declines := 0
	totalBuyQueueVal := 0.0
	totalSellQueueVal := 0.0

	for _, s := range universe {
		totalRetailTradeValue += s.Value
		totalRetailFlow += float64(s.IndividualNetVol) * s.LastPrice
		if s.PriceChangePct > 0 {
			advances++
		} else if s.PriceChangePct < 0 {
			declines++
		}
		if s.Queue.OrderBook.BestBidPrice > 0 {
			totalBuyQueueVal += float64(s.Queue.OrderBook.TotalBidVolume) * s.Queue.OrderBook.BestBidPrice
		}
		if s.Queue.OrderBook.BestAskPrice > 0 {
			totalSellQueueVal += float64(s.Queue.OrderBook.TotalAskVolume) * s.Queue.OrderBook.BestAskPrice
		}
	}

	intelEng := NewMarketIntelEngine()
	// Capital flight to fixed income: inverse of equities flow (when equities bleed, fixed-income absorbs)
	fixedIncomeFlow := -0.35 * totalRetailFlow
	marketTrend := intelEng.DetectMarketTrend(
		totalRetailFlow,
		fixedIncomeFlow,
		totalRetailTradeValue,
		advances,
		declines,
		totalBuyQueueVal,
		totalSellQueueVal,
	)
	result.MarketTrend = *marketTrend

	// Prepare market & sector groups
	candidatesByMarket := map[MarketCategory][]ScoredGoldenSymbol{
		MarketBourse:     {},
		MarketFaraBourse: {},
		MarketPaye:       {},
	}
	countsByMarket := map[MarketCategory]int{
		MarketBourse:     0,
		MarketFaraBourse: 0,
		MarketPaye:       0,
	}
	candidatesBySector := map[string][]ScoredGoldenSymbol{}
	countsBySector := map[string]int{}
	bottomReversalPool := make([]ScoredGoldenSymbol, 0, 10)

	// 1. Filtering & Scoring Pass
	for _, sym := range universe {
		market := normalizeMarketCategory(sym.Market, sym.MarketBoard)
		countsByMarket[market]++

		sector := strings.TrimSpace(sym.SectorName)
		if sector == "" {
			sector = "سایر صنایع"
		}
		countsBySector[sector]++

		// Assess Buyability and Queue Lock
		qm := EvaluateBuyability(sym, cfg)

		// Check Suspended
		if cfg.ExcludeSuspended && qm.Status == StatusSuspendedOrHalted {
			result.ExcludedSuspended++
			continue
		}

		// Check Locked Buy Queue (Heavy upper-limit lock)
		if cfg.ExcludeLockedBuyQueues && qm.Status == StatusLockedBuyQueue {
			result.ExcludedLockedQueue++
			continue
		}

		// Check Locked Sell Queue
		if qm.Status == StatusLockedSellQueue {
			result.ExcludedLockedQueue++
			continue
		}

		// Check Liquidity
		if cfg.MinTradeValue > 0 && sym.Value < cfg.MinTradeValue {
			result.ExcludedLowLiquidity++
			continue
		}

		// Detect dynamic TSE microstructure regime
		regime := DetectDynamicMarketRegime(sym, now)

		// Calculate Intrinsic Valuation & Codal Financial Health
		intrinsicValue, marginOfSafety := CalculateIntrinsicValuation(sym)

		// Assess Price Action & Candlestick Anatomy
		pa := EvaluatePriceAction(sym)

		// Assess Institutional Dumping, Stock Psychology & Correction Bottom Reversal
		instMetrics := EvaluateInstitutionalSelling(sym, sym.LegalBuyVolume, sym.LegalSellVolume, sym.LegalBuyCount, sym.LegalSellCount)
		psychMetrics := AnalyzeStockPsychology(sym)
		bottomMetrics := EvaluateCorrectionReversal(sym, marketTrend, intrinsicValue, marginOfSafety, instMetrics, psychMetrics)

		// Hard Filter: Reject symbols facing hostile institutional dump at ceiling
		if cfg.ExcludeHostileInstitutionalDumps && instMetrics.DumpLevel == DumpLevelHostile {
			result.ExcludedInstitutionalDump++
			continue
		}

		// Calculate Component Scores for all strategy dimensions
		smartScore := computeSmartMoneyScore(sym)
		fundScore := computeFundamentalScore(sym, intrinsicValue, marginOfSafety)
		psychScore := psychMetrics.PsychologyScore
		techScore := computeTechnicalScore(sym)
		buyScore := ComputeBuyabilityScore(qm, sym.Value, cfg.MinTradeValue)
		instSafetyScore := instMetrics.PenaltyDiscountFactor
		paScore := pa.PriceActionScore

		// Forward Trend Forecast & Direction Score
		forecast := ForecastSymbolTrend(sym, marketTrend, instMetrics, psychMetrics, intrinsicValue, marginOfSafety)
		forecastScore := 0.50
		if forecast.Forecast3D == ForecastStrongUp {
			forecastScore = 0.85 + (forecast.ConfidenceScore/100.0)*0.15
		} else if forecast.Forecast3D == ForecastMildUp {
			forecastScore = 0.70 + (forecast.ConfidenceScore/100.0)*0.10
		} else if forecast.Forecast3D == ForecastMildDown {
			forecastScore = 0.35
		} else if forecast.Forecast3D == ForecastStrongDown {
			forecastScore = 0.15
		}
		forecastScore = math.Round(forecastScore*100) / 100

		// Multi-Factor Linear Combination with Normalized Weights
		totalWeights := cfg.SmartMoneyWeight +
			cfg.FundamentalWeight +
			cfg.PsychologyWeight +
			cfg.ForecastWeight +
			cfg.PriceActionWeight +
			cfg.TechnicalWeight +
			cfg.BuyabilityWeight

		if totalWeights <= 0 {
			totalWeights = 1.0
		}

		composite := (smartScore*cfg.SmartMoneyWeight +
			fundScore*cfg.FundamentalWeight +
			psychScore*cfg.PsychologyWeight +
			forecastScore*cfg.ForecastWeight +
			paScore*cfg.PriceActionWeight +
			techScore*cfg.TechnicalWeight +
			buyScore*cfg.BuyabilityWeight) / totalWeights

		// Apply Macro Market Trend & Capital Flight Multiplier
		if marketTrend.CapitalFlightSeverity == FlightLevelCritical {
			// In extreme retail flight to fixed income, only defensive stocks survive
			if marginOfSafety < 20.0 {
				composite *= 0.80
			}
		} else if marketTrend.CapitalFlightSeverity == FlightLevelHeavy {
			if marginOfSafety < 10.0 {
				composite *= 0.90
			}
		} else if marketTrend.Regime == MarketTrendBullish {
			composite *= 1.03 // Expansion boost
		}

		// Apply Institutional dumping penalty
		if instMetrics.PenaltyDiscountFactor < 1.0 {
			composite = composite * instMetrics.PenaltyDiscountFactor
		}

		// Apply dynamic TSE weekend/holiday holding risk discount
		if regime.WeekendRiskPenaltyFactor > 0 {
			composite = composite * regime.WeekendRiskPenaltyFactor
		}
		composite = math.Round(composite*1000) / 1000

		// Explainability tags
		why := make([]string, 0, 11)
		if sym.BuyerPowerRatio >= 1.3 {
			why = append(why, fmt.Sprintf("قدرت خریدار حقیقی چشمگیر (%.2f)", sym.BuyerPowerRatio))
		}
		if psychMetrics.LastVsCloseSpreadPct > 1.0 {
			why = append(why, fmt.Sprintf("روانشناسی تقاضای پرشتاب تا پایان معاملات (آخرین معامله +%.2f٪ بالاتر از پایانی)", psychMetrics.LastVsCloseSpreadPct))
		}
		if forecast.Forecast3D == ForecastStrongUp {
			why = append(why, fmt.Sprintf("پیش‌بینی روند صعودی پرقدرت با ضریب اطمینان %.0f٪", forecast.ConfidenceScore))
		}
		if pa.IsBullishRejection {
			why = append(why, fmt.Sprintf("پرایس‌اکشن صعودی (%s با رد قدرتمند کف قیمتی)", pa.PrimaryPattern))
		}
		if pa.IsStoppingVolume {
			why = append(why, "جذب حجم عرضه در کف (Stopping Volume) بر مبنای تحلیل حجم-اسپرد وایکوف")
		}
		if pa.MarketStructure == StructureBullishCHoCH {
			why = append(why, "تغییر ماهیت ساختار بازار به صعودی (Bullish CHoCH)")
		}
		if pa.HasBullishFVG {
			why = append(why, fmt.Sprintf("خلاء نقدینگی و گپ ارزش منصفانه صعودی (FVG: +%.2f٪)", pa.FVGSizePct))
		}
		if sym.RSI14 >= 38 && sym.RSI14 <= 60 {
			why = append(why, fmt.Sprintf("شاخص RSI در منطقه بهینه صعودی (%.1f)", sym.RSI14))
		}
		if sym.PERatio > 0 && sym.PERatio <= 7.5 {
			why = append(why, fmt.Sprintf("ارزش‌گذاری جذاب با نسبت P/E معقول (%.1f)", sym.PERatio))
		}
		if marginOfSafety >= 12.0 {
			why = append(why, fmt.Sprintf("حاشیه امنیت %.1f٪ زیر ارزش ذاتی (ارزش برآوردی: %.0f ریال)", marginOfSafety, intrinsicValue))
		}
		if sym.PiotroskiScore >= 7 {
			why = append(why, fmt.Sprintf("سلامت ممتاز صورت‌های مالی کدال (Piotroski: %d/9)", sym.PiotroskiScore))
		}
		if sym.OperatingCashFlow > 0 && sym.NetIncome > 0 && sym.OperatingCashFlow >= sym.NetIncome {
			why = append(why, "کیفیت سود بالا و پشتیبانی کامل با جریان نقد عملیاتی واقعی")
		}
		if sym.PNavRatio > 0 && sym.PNavRatio <= 0.70 {
			why = append(why, fmt.Sprintf("معامله در محدوده جذاب %.0f٪ خالص ارزش دارایی‌ها (P/NAV)", sym.PNavRatio*100))
		}
		if qm.Status == StatusBuyableReady {
			why = append(why, "تراکنش‌پذیری و روان بودن عمق معاملات بدون قفل صف")
		}
		if regime.AssetClass == AssetLeveragedFund {
			why = append(why, fmt.Sprintf("صندوق اهرمی پویا با دامنه وسیع‌تر (±%.1f٪) و بدون حجم مبنا", regime.DetectedLimitPct))
		}

		riskNotes := make([]string, 0, 9)
		if instMetrics.WarningMessage != "" {
			riskNotes = append(riskNotes, instMetrics.WarningMessage)
		}
		if pa.IsBearishRejection {
			riskNotes = append(riskNotes, "پرایس‌اکشن: سایه بالایی بلند در کندل و فشار عرضه در سقف (Shooting Star)")
		}
		if psychMetrics.LastVsCloseSpreadPct < -1.0 {
			riskNotes = append(riskNotes, fmt.Sprintf("فشار عرضه در دقایق پایانی (آخرین قیمت %.2f٪ زیر پایانی)", psychMetrics.LastVsCloseSpreadPct))
		}
		if marketTrend.CapitalFlightSeverity != FlightLevelNone {
			riskNotes = append(riskNotes, fmt.Sprintf("ریسک مهاجرت پول بازار به صندوق‌های درآمد ثابت (شدت: %s)", marketTrend.CapitalFlightSeverity))
		}
		if qm.Status == StatusBuyableModerate {
			riskNotes = append(riskNotes, "نقدشوندگی متوسط - در اردرگذاری مراقب اسپرد مظنه باشید")
		}
		if sym.PriceChangePct > 4.0 {
			riskNotes = append(riskNotes, "نوسان روزانه نزدیک سقف - بررسی تایید تقاضا در روز بعد توصیه می‌شود")
		}
		if marginOfSafety < -15.0 {
			riskNotes = append(riskNotes, fmt.Sprintf("قیمت بالاتر از ارزش ذاتی برآوردی (اضافه‌ارزش %.1f٪)", math.Abs(marginOfSafety)))
		}
		if sym.PiotroskiScore > 0 && sym.PiotroskiScore <= 3 {
			riskNotes = append(riskNotes, fmt.Sprintf("امتیاز سلامت مالی کدال ضعیف است (Piotroski: %d/9)", sym.PiotroskiScore))
		}
		if sym.OperatingCashFlow < 0 && sym.NetIncome > 0 {
			riskNotes = append(riskNotes, "جریان نقد عملیاتی منفی علیرغم سود دفتری - ریسک نقدینگی تعهدی")
		}
		if regime.IsRestrictedEmergency {
			riskNotes = append(riskNotes, fmt.Sprintf("دامنه محدود اضطراری (±%.1f٪) - ریسک چرخش سریع با بازدهی محدود", regime.DetectedLimitPct))
		}
		if regime.IsAsymmetricBand {
			riskNotes = append(riskNotes, fmt.Sprintf("دامنه نوسان نامتقارن (+%.1f٪ / -%.1f٪)", regime.UpperLimitPct, regime.LowerLimitPct))
		}
		if regime.IsLikelyClosingStarved {
			riskNotes = append(riskNotes, fmt.Sprintf("حجم مبنا پر نشده (نسبت %.2f) - ریسک گره معاملاتی و عدم تغییر پایانی", regime.VolumeFillRatio))
		}
		if regime.DaysUntilNextSession >= 3 {
			riskNotes = append(riskNotes, fmt.Sprintf("ریسک گپ اخبار تعطیلات (%d روز تا جلسه %s)", regime.DaysUntilNextSession, regime.NextTradingSessionDate))
		}

		scored := ScoredGoldenSymbol{
			Symbol:           sym.Symbol,
			InsCode:          sym.InsCode,
			CompanyName:      sym.CompanyName,
			Market:           market,
			MarketBoard:      sym.MarketBoard,
			SectorName:       sector,
			LastPrice:        sym.LastPrice,
			PriceChangePct:   sym.PriceChangePct,
			Value:            sym.Value,
			BuyerPowerRatio:  sym.BuyerPowerRatio,
			CompositeScore:   composite,
			Factors: FactorBreakdown{
				SmartMoneyScore:          smartScore,
				FundamentalScore:         fundScore,
				PsychologyScore:          psychScore,
				ForecastScore:            forecastScore,
				PriceActionScore:         paScore,
				TechnicalScore:           techScore,
				BuyabilityScore:          buyScore,
				InstitutionalSafetyScore: instSafetyScore,
			},
			BuyabilityStatus: qm.Status,
			ExecutionProb:    qm.ExecutionProbability,
			Regime:           regime,
			IntrinsicValue:   intrinsicValue,
			MarginOfSafety:   marginOfSafety,
			PiotroskiScore:   sym.PiotroskiScore,
			WhySelected:      why,
			RiskNotes:        riskNotes,
			Institutional:    instMetrics,
			Psychology:       psychMetrics,
			Forecast:         forecast,
			BottomReversal:   bottomMetrics,
			PriceAction:      pa,
		}

		if bottomMetrics.IsAtCorrectionBottom && qm.Status == StatusBuyableReady {
			bottomReversalPool = append(bottomReversalPool, scored)
		}

		candidatesByMarket[market] = append(candidatesByMarket[market], scored)
		candidatesBySector[sector] = append(candidatesBySector[sector], scored)
	}

	// 2. Stage 1 Selection: Pick Top 5 per Market Category
	poolForFinalStage := make([]ScoredGoldenSymbol, 0, 15)

	for _, m := range []MarketCategory{MarketBourse, MarketFaraBourse, MarketPaye} {
		items := candidatesByMarket[m]

		// Sort by CompositeScore descending
		sort.Slice(items, func(i, j int) bool {
			if items[i].CompositeScore != items[j].CompositeScore {
				return items[i].CompositeScore > items[j].CompositeScore
			}
			return items[i].Value > items[j].Value
		})

		topCount := 5
		if len(items) < topCount {
			topCount = len(items)
		}

		top5 := make([]ScoredGoldenSymbol, topCount)
		for idx := 0; idx < topCount; idx++ {
			items[idx].Rank = idx + 1
			top5[idx] = items[idx]
			poolForFinalStage = append(poolForFinalStage, items[idx])
		}

		result.MarketCategories[m] = MarketGroupPicks{
			Market:         m,
			TotalEvaluated: countsByMarket[m],
			EligibleCount:  len(items),
			Top5:           top5,
		}
	}

	// 2.2 Process Sector Categories (Top 5 per Industry)
	for sector, items := range candidatesBySector {
		sort.Slice(items, func(i, j int) bool {
			if items[i].CompositeScore != items[j].CompositeScore {
				return items[i].CompositeScore > items[j].CompositeScore
			}
			return items[i].Value > items[j].Value
		})

		topCount := 5
		if len(items) < topCount {
			topCount = len(items)
		}

		top5 := make([]ScoredGoldenSymbol, topCount)
		for idx := 0; idx < topCount; idx++ {
			items[idx].Rank = idx + 1
			top5[idx] = items[idx]
		}

		result.SectorCategories[sector] = SectorGroupPicks{
			Sector:         sector,
			TotalEvaluated: countsBySector[sector],
			EligibleCount:  len(items),
			Top5:           top5,
		}
	}

	// 3. Stage 2 Selection: Final Golden 5 from the Stage 1 winners
	// Sort the aggregated finalists by CompositeScore descending
	sort.Slice(poolForFinalStage, func(i, j int) bool {
		if poolForFinalStage[i].CompositeScore != poolForFinalStage[j].CompositeScore {
			return poolForFinalStage[i].CompositeScore > poolForFinalStage[j].CompositeScore
		}
		return poolForFinalStage[i].Value > poolForFinalStage[j].Value
	})

	final5 := make([]ScoredGoldenSymbol, 0, 5)
	marketCount := map[MarketCategory]int{}

	// Diversified picking: Max 3 from any single market
	for _, item := range poolForFinalStage {
		if len(final5) >= 5 {
			break
		}
		if cfg.MinBuyerPowerRatio > 0 && item.BuyerPowerRatio < cfg.MinBuyerPowerRatio {
			continue
		}
		if marketCount[item.Market] >= 3 && len(final5) < 4 {
			// give chance to other markets if available
			continue
		}
		item.Rank = len(final5) + 1
		final5 = append(final5, item)
		marketCount[item.Market]++
	}

	// If fewer than 5 due to diversity cap, fill remaining
	if len(final5) < 5 {
		for _, item := range poolForFinalStage {
			if len(final5) >= 5 {
				break
			}
			if cfg.MinBuyerPowerRatio > 0 && item.BuyerPowerRatio < cfg.MinBuyerPowerRatio {
				continue
			}
			alreadyIncluded := false
			for _, f := range final5 {
				if f.InsCode == item.InsCode {
					alreadyIncluded = true
					break
				}
			}
			if !alreadyIncluded {
				item.Rank = len(final5) + 1
				final5 = append(final5, item)
			}
		}
	}

	result.FinalGolden5 = final5

	// 4. Stage 3 Selection: Top 5 Bottom Reversal Picks (پایان اصلاح نزولی و چرخش صعودی)
	sort.Slice(bottomReversalPool, func(i, j int) bool {
		if bottomReversalPool[i].BottomReversal.ReversalConfidenceScore != bottomReversalPool[j].BottomReversal.ReversalConfidenceScore {
			return bottomReversalPool[i].BottomReversal.ReversalConfidenceScore > bottomReversalPool[j].BottomReversal.ReversalConfidenceScore
		}
		return bottomReversalPool[i].MarginOfSafety > bottomReversalPool[j].MarginOfSafety
	})

	topBottomCount := 5
	if len(bottomReversalPool) < topBottomCount {
		topBottomCount = len(bottomReversalPool)
	}
	bottomPicks := make([]ScoredGoldenSymbol, topBottomCount)
	for idx := 0; idx < topBottomCount; idx++ {
		bottomReversalPool[idx].Rank = idx + 1
		bottomPicks[idx] = bottomReversalPool[idx]
	}
	result.BottomReversalPicks = bottomPicks

	return result, nil
}

func normalizeMarketCategory(cat MarketCategory, board string) MarketCategory {
	s := strings.TrimSpace(string(cat))
	b := strings.TrimSpace(board)

	if strings.Contains(s, "فرابورس") || strings.Contains(b, "فرابورس") {
		if strings.Contains(s, "پایه") || strings.Contains(b, "پایه") || strings.Contains(b, "زرد") || strings.Contains(b, "نارنجی") || strings.Contains(b, "قرمز") {
			return MarketPaye
		}
		return MarketFaraBourse
	}

	if strings.Contains(s, "پایه") || strings.Contains(b, "پایه") {
		return MarketPaye
	}

	if strings.Contains(s, "بورس") || strings.Contains(b, "بورس") {
		return MarketBourse
	}

	return MarketBourse
}

func computeSmartMoneyScore(sym GoldenSymbolInput) float64 {
	score := 0.2

	// Buyer power ratio (ideal: > 1.25)
	if sym.BuyerPowerRatio >= 2.0 {
		score += 0.50
	} else if sym.BuyerPowerRatio >= 1.5 {
		score += 0.40
	} else if sym.BuyerPowerRatio >= 1.2 {
		score += 0.25
	} else if sym.BuyerPowerRatio >= 1.0 {
		score += 0.10
	}

	// Individual net volume
	if sym.IndividualNetVol > 0 {
		score += 0.15
	}

	// Volume Ratio (ideal: 1.3 to 3.5)
	if sym.VolumeRatio >= 1.3 && sym.VolumeRatio <= 3.5 {
		score += 0.15
	} else if sym.VolumeRatio > 3.5 {
		score += 0.05
	}

	if score > 1.0 {
		score = 1.0
	}
	return math.Round(score*100) / 100
}

func computeTechnicalScore(sym GoldenSymbolInput) float64 {
	score := 0.2

	// RSI 14 (ideal sweet-spot: 40 - 62)
	if sym.RSI14 >= 42 && sym.RSI14 <= 62 {
		score += 0.30
	} else if sym.RSI14 >= 30 && sym.RSI14 < 42 {
		score += 0.22 // Oversold rebound potential
	} else if sym.RSI14 > 62 && sym.RSI14 <= 72 {
		score += 0.15 // Momentum continuation
	} else if sym.RSI14 > 75 {
		score -= 0.15 // Overbought penalty
	}

	// MACD Histogram
	if sym.MACDHist > 0 {
		score += 0.20
	}

	// SMA20 vs SMA50 cross (populated when history >= 50 bars)
	if sym.SMA20 > 0 && sym.SMA50 > 0 {
		if sym.SMA20 > sym.SMA50 {
			score += 0.15
		} else {
			score -= 0.05
		}
	}

	// MFI 14 money flow confirmation
	if sym.MFI14 > 0 {
		if sym.MFI14 >= 45 && sym.MFI14 <= 75 {
			score += 0.10
		} else if sym.MFI14 > 85 {
			score -= 0.08
		}
	}

	// Price relative to 20-session Rolling VWAP
	if sym.RollingVWAP20 > 0 && sym.ClosePrice > 0 {
		if sym.ClosePrice >= sym.RollingVWAP20 {
			score += 0.05
		}
	}

	if score < 0 {
		score = 0
	}
	if score > 1.0 {
		score = 1.0
	}
	return math.Round(score*100) / 100
}

// CalculateIntrinsicValuation estimates fair value based on Graham Number, NAV discount, or normalized earnings multiple.
func CalculateIntrinsicValuation(sym GoldenSymbolInput) (float64, float64) {
	intrinsic := 0.0

	// 1. Holding / Investment Companies Valuation (P/NAV)
	normSector := normalizer.NormalizePersian(sym.SectorName)
	if (strings.Contains(normSector, "سرمایه گذاری") || strings.Contains(normSector, "مالی") || sym.PNavRatio > 0) && sym.LastPrice > 0 {
		pNav := sym.PNavRatio
		if pNav <= 0 {
			pNav = 0.70 // Typical default target for diversified holdings
		}
		nav := sym.LastPrice / pNav
		// Fair conservative value is 75% of NAV in TSE
		intrinsic = nav * 0.75
	} else if sym.EPS > 0 && sym.BookValuePerShare > 0 {
		// 2. Graham Number for Industrial / Commercial firms: sqrt(22.5 * EPS * BVPS)
		graham := math.Sqrt(22.5 * sym.EPS * sym.BookValuePerShare)
		if graham > 0 {
			intrinsic = graham
		}
	} else if sym.PERatio > 0 && sym.LastPrice > 0 {
		// 3. Fallback: Normalized Sector Multiple Fair Value (assume fair median P/E = 7.0)
		eps := sym.LastPrice / sym.PERatio
		intrinsic = eps * 7.0
	} else {
		// Fallback to LastPrice if no fundamental metrics
		intrinsic = sym.LastPrice
	}

	intrinsic = math.Round(intrinsic)
	marginOfSafety := 0.0
	if intrinsic > 0 && sym.LastPrice > 0 {
		marginOfSafety = ((intrinsic - sym.LastPrice) / intrinsic) * 100.0
		marginOfSafety = math.Round(marginOfSafety*10) / 10
	}

	return intrinsic, marginOfSafety
}

func computeFundamentalScore(sym GoldenSymbolInput, intrinsic, marginOfSafety float64) float64 {
	score := 0.15

	// 1. Valuation Multiple (P/E Ratio)
	if sym.PERatio > 0 && sym.PERatio <= 6.5 {
		score += 0.25
	} else if sym.PERatio > 6.5 && sym.PERatio <= 9.0 {
		score += 0.18
	} else if sym.PERatio > 9.0 && sym.PERatio <= 13.0 {
		score += 0.10
	} else if sym.PERatio < 0 {
		score -= 0.15 // Loss making penalty
	}

	// 2. Profitability (ROE %)
	if sym.ROEPct >= 28.0 {
		score += 0.20
	} else if sym.ROEPct >= 18.0 {
		score += 0.15
	} else if sym.ROEPct >= 10.0 {
		score += 0.08
	}

	// 3. Margin of Safety vs Intrinsic Value (Graham/NAV)
	if marginOfSafety >= 25.0 {
		score += 0.20 // Substantial discount to fair value
	} else if marginOfSafety >= 10.0 {
		score += 0.12
	} else if marginOfSafety < -15.0 {
		score -= 0.10 // Overpriced relative to intrinsic value
	}

	// 4. Piotroski F-Score (0-9) from Codal financial statements
	if sym.PiotroskiScore >= 8 {
		score += 0.15 // Superior financial health
	} else if sym.PiotroskiScore >= 6 {
		score += 0.10 // Solid financial health
	} else if sym.PiotroskiScore > 0 && sym.PiotroskiScore <= 3 {
		score -= 0.10 // Distressed financial structure
	}

	// 5. Cash Flow & Earnings Quality (Operating Cash Flow vs Net Income)
	if sym.OperatingCashFlow > 0 && sym.NetIncome > 0 {
		if sym.OperatingCashFlow >= sym.NetIncome {
			score += 0.10 // High cash quality
		}
	} else if sym.OperatingCashFlow < 0 && sym.NetIncome > 0 {
		score -= 0.10 // Paper earnings without cash backing
	}

	// 6. Holding P/NAV Ratio
	if sym.PNavRatio > 0 {
		if sym.PNavRatio <= 0.65 {
			score += 0.10
		} else if sym.PNavRatio > 0.85 {
			score -= 0.05
		}
	}

	if score < 0 {
		score = 0
	}
	if score > 1.0 {
		score = 1.0
	}
	return math.Round(score*100) / 100
}
