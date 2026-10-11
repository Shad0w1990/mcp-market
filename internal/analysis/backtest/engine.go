package backtest

import (
	"fmt"
	"math"
	"sort"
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
	if feeModel.BuyFeeRate <= 0 && feeModel.SellFeeRate <= 0 {
		feeModel = DefaultFeeModel()
	}

	// 1. Gather all unique dates and sort ascending
	dateSet := make(map[string]bool)
	barsBySymbolDate := make(map[string]map[string]DailyBar)

	for sym, barList := range bars {
		barsBySymbolDate[sym] = make(map[string]DailyBar)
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

	for sym := range bars {
		if b, ok := barsBySymbolDate[sym][firstDate]; ok && b.Close > 0 {
			initialActiveSymbols++
		}
	}
	if initialActiveSymbols > 0 {
		capitalPerSymbol := benchmarkInitialCapital / float64(initialActiveSymbols)
		for sym := range bars {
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

					costBasis := float64(pos.Shares) * pos.AverageEntryPrice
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

		equityCurve = append(equityCurve, DailyEquity{
			Date:                 currentDate,
			Cash:                 cash,
			HoldingsValue:        holdingsVal,
			TotalEquity:          totalEquity,
			DailyReturnPct:       dailyRet,
			BenchmarkValue:       bmVal,
			BenchmarkDailyReturn: bmDailyRet,
			ActivePositionsCount: len(positions),
		})

		// C. Generate Signals on Day t Close (WITHOUT FUTURE LEAKAGE)
		// Only up to current day data is passed to Strategy
		if dayIdx < len(evalDates)-1 {
			historyUpToCurrent := make(map[string][]DailyBar, len(bars))
			for sym, barList := range bars {
				var sliced []DailyBar
				for _, b := range barList {
					if b.Date <= currentDate {
						sliced = append(sliced, b)
					}
				}
				if len(sliced) > 0 {
					historyUpToCurrent[sym] = sliced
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

	return &BacktestResult{
		StrategyID:          strat.ID(),
		StrategyName:        strat.Name(),
		Config:              req,
		Metrics:             metrics,
		EquityCurve:         equityCurve,
		Trades:              executedTrades,
		SectorBreakdown:     sectorBreakdown,
		LiquidityBreakdown:  liquidityBreakdown,
		StatutoryDisclaimer: StatutoryDisclaimer,
	}, nil
}
