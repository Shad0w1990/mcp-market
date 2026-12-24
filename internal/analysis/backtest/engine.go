package backtest

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"mcp-market/internal/analysis/limits"
)

// Signal represents a trading decision generated at day t for execution at day t+1.
type Signal struct {
	Symbol string
	Side   TradeSide
	Reason string
}

// Strategy is an interface for generating trading signals without future leakage.
type Strategy interface {
	Name() string
	ID() string
	GenerateSignals(
		currentDate string,
		historicalData map[string][]DailyBar,
		currentPositions map[string]Position,
		params map[string]float64,
	) []Signal
}

// BacktestEngine executes deterministic portfolio backtests with TSE micro-structure rules.
type BacktestEngine struct {
	feeModel FeeModel
}

// NewBacktestEngine constructs a new BacktestEngine.
func NewBacktestEngine(feeModel FeeModel) *BacktestEngine {
	return &BacktestEngine{
		feeModel: feeModel,
	}
}

// Run executes the backtest over the provided multi-symbol bars.
func (e *BacktestEngine) Run(
	req BacktestRequest,
	bars map[string][]DailyBar,
	strat Strategy,
) (*BacktestResult, error) {
	if req.InitialCapital <= 0 {
		req.InitialCapital = 1_000_000_000 // 1B Rials default
	}
	if req.MaxPositions <= 0 {
		req.MaxPositions = 5
	}
	if req.AllocationPct <= 0 {
		req.AllocationPct = 1.0 / float64(req.MaxPositions)
	}

	feeModel := req.FeeModel
	if feeModel == (FeeModel{}) {
		feeModel = e.feeModel
	}
	if feeModel.BuyFeeRate <= 0 && feeModel.SellFeeRate <= 0 {
		feeModel = DefaultFeeModel()
	}

	// Daily price bands: either an explicit override from the fee model or the
	// date-dependent schedule (3% until 2026-12-21; then 5% stocks / 8%
	// leveraged funds from 2026-12-22, 1 Dey 1405).
	profile := limits.NormalizeProfile(limits.Profile(req.InstrumentProfile))
	bandOverride := feeModel.DailyPriceLimitPct > 0
	audit := ExecutionAudit{
		PriceBandMode:     "dynamic_schedule",
		InstrumentProfile: string(profile),
	}
	if bandOverride {
		audit.PriceBandMode = "fee_model_override"
	}
	bandForDate := func(date string) float64 {
		if bandOverride {
			return feeModel.DailyPriceLimitPct
		}
		return limits.BandPct(date, profile)
	}

	// Filter universe by req.Symbols when explicitly specified
	activeBars := bars
	if len(req.Symbols) > 0 {
		allowed := make(map[string]bool, len(req.Symbols))
		for _, s := range req.Symbols {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				allowed[trimmed] = true
			}
		}
		if len(allowed) > 0 {
			filtered := make(map[string][]DailyBar, len(allowed))
			for sym, barList := range bars {
				if allowed[sym] {
					filtered[sym] = barList
				}
			}
			if len(filtered) == 0 {
				return nil, fmt.Errorf("none of requested symbols %v found in universe", req.Symbols)
			}
			activeBars = filtered
		}
	}

	// 1. Gather all unique dates and ensure each symbol's bar list is sorted ascending by date (chronological order)
	dateSet := make(map[string]bool)
	barsBySymbolDate := make(map[string]map[string]DailyBar, len(activeBars))

	for sym, barList := range activeBars {
		sorted := make([]DailyBar, len(barList))
		copy(sorted, barList)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Date < sorted[j].Date
		})
		// Normalize daily limits: fill missing limits from the scheduled band
		// for each bar's date; an explicit fee-model override replaces both.
		for i := range sorted {
			b := &sorted[i]
			if b.PrevClose <= 0 {
				continue
			}
			band := bandForDate(b.Date)
			if band <= 0 {
				continue
			}
			if bandOverride || b.UpperLimit <= 0 {
				b.UpperLimit = b.PrevClose * (1 + band)
			}
			if bandOverride || b.LowerLimit <= 0 {
				b.LowerLimit = b.PrevClose * (1 - band)
			}
		}
		activeBars[sym] = sorted
	}

	for sym, barList := range activeBars {
		barsBySymbolDate[sym] = make(map[string]DailyBar, len(barList))
		for _, b := range barList {
			dateSet[b.Date] = true
			barsBySymbolDate[sym][b.Date] = b
		}
	}

	var allDates []string
	for d := range dateSet {
		allDates = append(allDates, d)
	}
	sort.Strings(allDates)

	if len(allDates) < 2 {
		return nil, fmt.Errorf("insufficient dates for backtest (minimum 2 days required, got %d)", len(allDates))
	}

	// Filter by StartDate and EndDate if provided
	var evalDates []string
	for _, d := range allDates {
		if req.StartDate != "" && d < req.StartDate {
			continue
		}
		if req.EndDate != "" && d > req.EndDate {
			continue
		}
		evalDates = append(evalDates, d)
	}

	if len(evalDates) < 2 {
		if req.StartDate != "" || req.EndDate != "" {
			return nil, fmt.Errorf("insufficient trading dates in requested range [%s..%s] (minimum 2 required, got %d)", req.StartDate, req.EndDate, len(evalDates))
		}
		evalDates = allDates
	}

	// 2. Initialize Portfolio State
	cash := req.InitialCapital
	positions := make(map[string]Position)
	var executedTrades []TradeExecution
	var equityCurve []DailyEquity
	var totalFeesPaid float64

	// Benchmark state (Buy and hold equal-weight initial universe)
	var benchmarkInitialCapital = req.InitialCapital
	benchmarkShares := make(map[string]int64)
	initialActiveSymbols := 0
	firstDate := evalDates[0]

	for sym := range activeBars {
		if b, ok := barsBySymbolDate[sym][firstDate]; ok && b.Close > 0 {
			initialActiveSymbols++
		}
	}
	if initialActiveSymbols > 0 {
		capitalPerSymbol := benchmarkInitialCapital / float64(initialActiveSymbols)
		for sym := range activeBars {
			if b, ok := barsBySymbolDate[sym][firstDate]; ok && b.Close > 0 {
				shares := int64(capitalPerSymbol / b.Close)
				if shares > 0 {
					benchmarkShares[sym] = shares
				}
			}
		}
	}

	var pendingSignals []Signal
	tradeCounter := 0
	peakEquity := req.InitialCapital
	barCursor := make(map[string]int, len(activeBars))

	// 3. Day-by-Day Point-in-Time Simulation
	for dayIdx, currentDate := range evalDates {
		// A. Execute Pending Signals from Day t-1 (at Open of Day t)
		if len(pendingSignals) > 0 {
			for _, sig := range pendingSignals {
				bar, hasBar := barsBySymbolDate[sig.Symbol][currentDate]
				if !hasBar {
					continue
				}

				// Check suspension guard
				if req.EnforceSuspension {
					if bar.IsSuspended || bar.Volume == 0 || bar.TradesCount == 0 {
						// Symbol suspended today: cannot execute
						audit.OrdersBlockedBySuspension++
						continue
					}
				}

				execPrice := bar.Open
				if execPrice <= 0 {
					execPrice = bar.Close
				}
				if execPrice <= 0 {
					continue
				}

				if sig.Side == TradeSideBuy {
					// Regime filter: skip opening new positions on flagged high-stress dates.
					if req.BlockedEntryDates != nil && req.BlockedEntryDates[currentDate] {
						audit.OrdersBlockedByRegime++
						continue
					}
					// Check if already held or at max capacity
					if _, alreadyHeld := positions[sig.Symbol]; alreadyHeld {
						continue
					}
					if len(positions) >= req.MaxPositions {
						continue
					}

					// Check price limit lock guard (صف خرید قفل)
					if req.EnforceLimitLocks && bar.UpperLimit > 0 {
						if bar.Close >= bar.UpperLimit-1e-2 && bar.Low >= bar.UpperLimit-1e-2 {
							// Locked in Upper Limit: BUY orders cannot be filled
							audit.OrdersBlockedByUpperLock++
							continue
						}
					}

					// Apply slippage
					effectivePrice := execPrice * (1.0 + feeModel.SlippageRate)

					targetBudget := math.Min(cash, req.InitialCapital*req.AllocationPct)
					if targetBudget < effectivePrice*10 {
						continue // Not enough cash for minimum meaningful lot
					}

					// Compute shares to buy
					maxGross := targetBudget / (1.0 + feeModel.BuyFeeRate)
					sharesToBuy := int64(maxGross / effectivePrice)
					if sharesToBuy <= 0 {
						continue
					}

					grossAmt := float64(sharesToBuy) * effectivePrice
					fee := grossAmt * feeModel.BuyFeeRate
					netCost := grossAmt + fee

					if cash >= netCost {
						cash -= netCost
						totalFeesPaid += fee

						positions[sig.Symbol] = Position{
							Symbol:            sig.Symbol,
							Sector:            bar.Sector,
							Shares:            sharesToBuy,
							AverageEntryPrice: effectivePrice,
							EntryFee:          fee,
							CurrentPrice:      effectivePrice,
							MarketValue:       grossAmt,
							EntryDate:         currentDate,
							HoldingDays:       0,
						}

						tradeCounter++
						executedTrades = append(executedTrades, TradeExecution{
							ID:          fmt.Sprintf("TRD-%05d", tradeCounter),
							Symbol:      sig.Symbol,
							Sector:      bar.Sector,
							Side:        TradeSideBuy,
							Date:        currentDate,
							Price:       effectivePrice,
							Shares:      sharesToBuy,
							GrossAmount: grossAmt,
							Fee:         fee,
							NetAmount:   netCost,
							Reason:      sig.Reason,
						})
					}

				} else if sig.Side == TradeSideSell {
					pos, isHeld := positions[sig.Symbol]
					if !isHeld || pos.Shares <= 0 {
						continue
					}

					// Check price limit lock guard (صف فروش قفل)
					if req.EnforceLimitLocks && bar.LowerLimit > 0 {
						if bar.Close <= bar.LowerLimit+1e-2 && bar.High <= bar.LowerLimit+1e-2 {
							// Locked in Lower Limit: SELL orders cannot be filled
							audit.OrdersBlockedByLowerLock++
							continue
						}
					}

					// Apply slippage
					effectivePrice := execPrice * (1.0 - feeModel.SlippageRate)
					grossAmt := float64(pos.Shares) * effectivePrice
					fee := grossAmt * feeModel.SellFeeRate
					netProceeds := grossAmt - fee

					cash += netProceeds
					totalFeesPaid += fee

					costBasis := float64(pos.Shares)*pos.AverageEntryPrice + pos.EntryFee
					realizedPnL := netProceeds - costBasis
					realizedPnLPct := 0.0
					if costBasis > 0 {
						realizedPnLPct = (realizedPnL / costBasis) * 100.0
					}

					tradeCounter++
					executedTrades = append(executedTrades, TradeExecution{
						ID:          fmt.Sprintf("TRD-%05d", tradeCounter),
						Symbol:      sig.Symbol,
						Sector:      pos.Sector,
						Side:        TradeSideSell,
						Date:        currentDate,
						Price:       effectivePrice,
						Shares:      pos.Shares,
						GrossAmount: grossAmt,
						Fee:         fee,
						NetAmount:   netProceeds,
						Reason:      sig.Reason,
						PnL:         realizedPnL,
						PnLPct:      realizedPnLPct,
					})

					delete(positions, sig.Symbol)
				}
			}
			pendingSignals = nil
		}

		// B. Mark-to-Market Valuation at Close of Day t
		var holdingsVal float64
		for sym, pos := range positions {
			bar, ok := barsBySymbolDate[sym][currentDate]
			currentPx := pos.CurrentPrice
			if ok && bar.Close > 0 {
				currentPx = bar.Close
			}
			pos.CurrentPrice = currentPx
			pos.MarketValue = float64(pos.Shares) * currentPx
			pos.UnrealizedPnL = pos.MarketValue - (float64(pos.Shares) * pos.AverageEntryPrice)
			if pos.AverageEntryPrice > 0 {
				pos.UnrealizedPnLPct = (pos.UnrealizedPnL / (float64(pos.Shares) * pos.AverageEntryPrice)) * 100.0
			}
			pos.HoldingDays++
			positions[sym] = pos

			holdingsVal += pos.MarketValue
		}

		totalEquity := cash + holdingsVal

		// Benchmark valuation for Day t
		var bmVal float64
		for sym, shs := range benchmarkShares {
			if b, ok := barsBySymbolDate[sym][currentDate]; ok && b.Close > 0 {
				bmVal += float64(shs) * b.Close
			}
		}
		if bmVal <= 0 {
			bmVal = req.InitialCapital
		}

		// Compute Daily Return
		var dailyRet, bmDailyRet float64
		if len(equityCurve) > 0 {
			prevEq := equityCurve[len(equityCurve)-1].TotalEquity
			if prevEq > 0 {
				dailyRet = ((totalEquity - prevEq) / prevEq) * 100.0
			}
			prevBm := equityCurve[len(equityCurve)-1].BenchmarkValue
			if prevBm > 0 {
				bmDailyRet = ((bmVal - prevBm) / prevBm) * 100.0
			}
		}

		if totalEquity > peakEquity {
			peakEquity = totalEquity
		}
		drawdownPct := 0.0
		if peakEquity > 0 && totalEquity < peakEquity {
			drawdownPct = ((peakEquity - totalEquity) / peakEquity) * 100.0
		}

		equityCurve = append(equityCurve, DailyEquity{
			Date:                 currentDate,
			Cash:                 cash,
			HoldingsValue:        holdingsVal,
			TotalEquity:          totalEquity,
			DailyReturnPct:       dailyRet,
			DrawdownPct:          drawdownPct,
			BenchmarkValue:       bmVal,
			BenchmarkDailyReturn: bmDailyRet,
			ActivePositionsCount: len(positions),
		})

		// C. Generate Signals on Day t Close (WITHOUT FUTURE LEAKAGE)
		// Only up to current day data is passed to Strategy using bounded zero-copy sub-slices.
		if dayIdx < len(evalDates)-1 {
			historyUpToCurrent := make(map[string][]DailyBar, len(activeBars))
			for sym, barList := range activeBars {
				cur := barCursor[sym]
				for cur < len(barList) && barList[cur].Date <= currentDate {
					cur++
				}
				barCursor[sym] = cur
				if cur > 0 {
					historyUpToCurrent[sym] = barList[:cur:cur]
				}
			}

			pendingSignals = strat.GenerateSignals(
				currentDate,
				historyUpToCurrent,
				positions,
				req.Parameters,
			)
		}
	}

	// 4. Compute Statistical Performance Metrics
	metrics := CalculatePerformanceMetrics(req.InitialCapital, equityCurve, executedTrades, totalFeesPaid)

	// 5. Sector and Liquidity Tier Breakdowns
	sectorBreakdown := ComputeSectorBreakdown(executedTrades)
	liquidityBreakdown := ComputeLiquidityBreakdown(executedTrades, barsBySymbolDate)

	if executedTrades == nil {
		executedTrades = []TradeExecution{}
	}
	if equityCurve == nil {
		equityCurve = []DailyEquity{}
	}
	if sectorBreakdown == nil {
		sectorBreakdown = []SectorPerformance{}
	}
	if liquidityBreakdown == nil {
		liquidityBreakdown = []LiquidityDecilePerformance{}
	}

	return &BacktestResult{
		StrategyID:          strat.ID(),
		StrategyName:        strat.Name(),
		Config:              req,
		Metrics:             metrics,
		EquityCurve:         equityCurve,
		Trades:              executedTrades,
		SectorBreakdown:     sectorBreakdown,
		LiquidityBreakdown:  liquidityBreakdown,
		ExecutionAudit:      audit,
		StatutoryDisclaimer: StatutoryDisclaimer,
	}, nil
}
