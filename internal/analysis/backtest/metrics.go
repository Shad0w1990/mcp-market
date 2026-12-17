package backtest

import (
	"math"
)

const TradingDaysPerYear = 240.0

// CalculatePerformanceMetrics computes statistical risk and return metrics.
func CalculatePerformanceMetrics(
	initialCapital float64,
	equityCurve []DailyEquity,
	trades []TradeExecution,
	totalFees float64,
) PerformanceMetrics {
	metrics := PerformanceMetrics{
		InitialCapital: initialCapital,
		TotalFeesPaid:  totalFees,
	}

	if len(equityCurve) == 0 {
		return metrics
	}

	finalEquity := equityCurve[len(equityCurve)-1].TotalEquity
	metrics.FinalEquity = finalEquity

	totalReturn := (finalEquity - initialCapital) / initialCapital
	metrics.TotalReturnPct = totalReturn * 100.0

	// Benchmark return
	initialBm := equityCurve[0].BenchmarkValue
	finalBm := equityCurve[len(equityCurve)-1].BenchmarkValue
	if initialBm > 0 {
		metrics.BenchmarkReturnPct = ((finalBm - initialBm) / initialBm) * 100.0
	}

	// CAGR
	numDays := float64(len(equityCurve))
	if numDays > 1 && initialCapital > 0 && finalEquity > 0 {
		years := numDays / TradingDaysPerYear
		if years > 0.05 {
			metrics.CAGR = (math.Pow(finalEquity/initialCapital, 1.0/years) - 1.0) * 100.0
		} else {
			metrics.CAGR = metrics.TotalReturnPct
		}
	}

	// Daily returns statistics (20% annual risk-free rate in Iran, daily rf = 0.20 / 240)
	dailyRf := 0.20 / TradingDaysPerYear
	var sumR, sumSqR, sumDownsideSq float64
	var returns []float64
	var bmReturns []float64

	for i := 1; i < len(equityCurve); i++ {
		r := equityCurve[i].DailyReturnPct / 100.0
		bmR := equityCurve[i].BenchmarkDailyReturn / 100.0
		returns = append(returns, r)
		bmReturns = append(bmReturns, bmR)

		sumR += r
		sumSqR += r * r
		if diff := r - dailyRf; diff < 0 {
			sumDownsideSq += diff * diff
		}
	}

	n := float64(len(returns))
	if n > 1 {
		meanR := sumR / n
		variance := (sumSqR - (n * meanR * meanR)) / (n - 1)
		if variance < 0 {
			variance = 0
		}
		stdDev := math.Sqrt(variance)

		// Sharpe Ratio
		if stdDev > 1e-8 {
			metrics.SharpeRatio = ((meanR - dailyRf) / stdDev) * math.Sqrt(TradingDaysPerYear)
		}

		// Sortino Ratio (MAR = dailyRf consistent with numerator)
		downsideVariance := sumDownsideSq / n
		downsideStdDev := math.Sqrt(downsideVariance)
		if downsideStdDev > 1e-8 {
			metrics.SortinoRatio = ((meanR - dailyRf) / downsideStdDev) * math.Sqrt(TradingDaysPerYear)
		}

		// Beta and Jensen's Alpha relative to benchmark
		metrics.Beta, metrics.Alpha = calculateBetaAlpha(returns, bmReturns, dailyRf)
	}

	// Max Drawdown & Max Drawdown Days
	peak := initialCapital
	maxDD := 0.0
	currentDDDays := 0
	maxDDDays := 0

	for _, eq := range equityCurve {
		if eq.TotalEquity > peak {
			peak = eq.TotalEquity
			currentDDDays = 0
		} else {
			currentDDDays++
			if currentDDDays > maxDDDays {
				maxDDDays = currentDDDays
			}
			if peak > 0 {
				dd := (peak - eq.TotalEquity) / peak
				if dd > maxDD {
					maxDD = dd
				}
			}
		}
	}

	metrics.MaxDrawdownPct = maxDD * 100.0
	metrics.MaxDrawdownDays = maxDDDays

	if metrics.MaxDrawdownPct > 0.001 {
		metrics.CalmarRatio = metrics.CAGR / metrics.MaxDrawdownPct
	}

	// Trade analysis (from closed sell trades)
	var winCount, lossCount int
	var totalProfit, totalLoss float64

	for _, t := range trades {
		if t.Side == TradeSideSell {
			metrics.TotalTrades++
			if t.PnL > 0 {
				winCount++
				totalProfit += t.PnL
			} else if t.PnL < 0 {
				lossCount++
				totalLoss += math.Abs(t.PnL)
			}
		}
	}

	metrics.WinningTrades = winCount
	metrics.LosingTrades = lossCount

	if metrics.TotalTrades > 0 {
		metrics.WinRatePct = (float64(winCount) / float64(metrics.TotalTrades)) * 100.0
	}

	if totalLoss > 0 {
		metrics.ProfitFactor = totalProfit / totalLoss
	} else if totalProfit > 0 {
		metrics.ProfitFactor = 99.99 // High capped
	}

	if winCount > 0 {
		metrics.AverageWin = totalProfit / float64(winCount)
	}
	if lossCount > 0 {
		metrics.AverageLoss = totalLoss / float64(lossCount)
	}

	return metrics
}

func calculateBetaAlpha(rStrategy, rBm []float64, dailyRf float64) (float64, float64) {
	n := float64(len(rStrategy))
	if n < 2 || len(rStrategy) != len(rBm) {
		return 1.0, 0.0
	}

	var sumX, sumY, sumXY, sumX2 float64
	for i := 0; i < len(rStrategy); i++ {
		x := rBm[i]
		y := rStrategy[i]
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	denom := (n * sumX2) - (sumX * sumX)
	if math.Abs(denom) < 1e-10 {
		return 1.0, 0.0
	}

	beta := ((n * sumXY) - (sumX * sumY)) / denom
	// Jensen's Alpha: (meanRp - rf) - beta * (meanRm - rf) = meanRp - beta*meanRm - rf*(1 - beta)
	alphaDaily := ((sumY - (beta * sumX)) / n) - dailyRf*(1.0-beta)
	alphaAnnual := alphaDaily * TradingDaysPerYear * 100.0 // Percentage annualized

	return beta, alphaAnnual
}

// ComputeSectorBreakdown aggregates realized trade performance across sectors.
func ComputeSectorBreakdown(trades []TradeExecution) []SectorPerformance {
	sectorMap := make(map[string]*SectorPerformance)

	for _, t := range trades {
		if t.Side != TradeSideSell {
			continue
		}
		sector := t.Sector
		if sector == "" {
			sector = "سایر صنایع"
		}

		sp, ok := sectorMap[sector]
		if !ok {
			sp = &SectorPerformance{Sector: sector}
			sectorMap[sector] = sp
		}

		sp.TotalTrades++
		sp.RealizedPnL += t.PnL
		if t.PnL > 0 {
			sp.WinningCount++
		}
	}

	var result []SectorPerformance
	for _, sp := range sectorMap {
		if sp.TotalTrades > 0 {
			sp.WinRatePct = (float64(sp.WinningCount) / float64(sp.TotalTrades)) * 100.0
		}
		result = append(result, *sp)
	}
	return result
}

// ComputeLiquidityBreakdown aggregates realized trade performance across 10 liquidity tiers.
func ComputeLiquidityBreakdown(trades []TradeExecution, barsBySymbolDate map[string]map[string]DailyBar) []LiquidityDecilePerformance {
	decileMap := make(map[int]*LiquidityDecilePerformance)
	for d := 1; d <= 10; d++ {
		decileMap[d] = &LiquidityDecilePerformance{Decile: d}
	}

	for _, t := range trades {
		if t.Side != TradeSideSell {
			continue
		}
		tier := 5 // Default middle
		if symbolBars, ok := barsBySymbolDate[t.Symbol]; ok {
			if b, bOk := symbolBars[t.Date]; bOk && b.LiquidityTier >= 1 && b.LiquidityTier <= 10 {
				tier = b.LiquidityTier
			}
		}

		dp := decileMap[tier]
		dp.TotalTrades++
		dp.RealizedPnL += t.PnL
		if t.PnL > 0 {
			dp.WinningCount++
		}
	}

	var result []LiquidityDecilePerformance
	for d := 1; d <= 10; d++ {
		dp := decileMap[d]
		if dp.TotalTrades > 0 {
			dp.WinRatePct = (float64(dp.WinningCount) / float64(dp.TotalTrades)) * 100.0
		}
		result = append(result, *dp)
	}
	return result
}
