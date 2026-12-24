package backtest

import (
	"math"
	"testing"

	"mcp-market/internal/analysis/limits"
)

func TestRandomWalk_DynamicDailyBands(t *testing.T) {
	const days = 760
	universe := GenerateRandomWalkUniverse([]string{"STD_A", "STD_B"}, days, 4800, 0.30, 42)
	if len(universe) != 2 {
		t.Fatalf("universe symbols = %d, want 2", len(universe))
	}
	sawBefore, sawAfter := false, false
	for sym, bars := range universe {
		if len(bars) != days {
			t.Fatalf("%s bars = %d, want %d", sym, len(bars), days)
		}
		for i, b := range bars {
			band := limits.BandPct(b.Date, limits.ProfileStandard)
			if b.Date < limits.BandScheduleDate {
				sawBefore = true
				if band != 0.03 {
					t.Fatalf("date %s expected 0.03 band before change, got %v", b.Date, band)
				}
			} else {
				sawAfter = true
				if band != 0.05 {
					t.Fatalf("date %s expected 0.05 band after change, got %v", b.Date, band)
				}
			}
			wantUpper := math.Round(b.PrevClose*(1+band)*10) / 10
			wantLower := math.Round(b.PrevClose*(1-band)*10) / 10
			if math.Abs(b.UpperLimit-wantUpper) > 0.11 {
				t.Fatalf("%s[%d] %s upper=%v want %v (band %v)", sym, i, b.Date, b.UpperLimit, wantUpper, band)
			}
			if math.Abs(b.LowerLimit-wantLower) > 0.11 {
				t.Fatalf("%s[%d] %s lower=%v want %v (band %v)", sym, i, b.Date, b.LowerLimit, wantLower, band)
			}
			if b.Close > b.UpperLimit+0.11 || b.Close < b.LowerLimit-0.11 {
				t.Fatalf("%s[%d] %s close=%v outside [%v, %v]", sym, i, b.Date, b.Close, b.LowerLimit, b.UpperLimit)
			}
			if math.Abs(b.High-b.UpperLimit) < 1e-9 && b.Low < b.UpperLimit {
				// fine: high may touch the limit intraday without a locked close
			}
		}
	}
	if !sawBefore || !sawAfter {
		t.Fatalf("test window must cross 2026-12-22 (before=%v after=%v)", sawBefore, sawAfter)
	}
	// Verify the exact boundary bars carry 3% and then 5% caps.
	var bars []DailyBar
	for _, b := range universe {
		bars = b
		break
	}
	for i := 1; i < len(bars); i++ {
		if bars[i-1].Date == "2026-12-21" && bars[i].Date == "2026-12-22" {
			if math.Abs(bars[i-1].UpperLimit/bars[i-1].PrevClose-1.03) > 0.001 {
				t.Errorf("2026-12-21 band should be 3%%, got ratio %v", bars[i-1].UpperLimit/bars[i-1].PrevClose-1)
			}
			if math.Abs(bars[i].UpperLimit/bars[i].PrevClose-1.05) > 0.001 {
				t.Errorf("2026-12-22 band should be 5%%, got ratio %v", bars[i].UpperLimit/bars[i].PrevClose-1)
			}
		}
	}

	// Leveraged funds: ±4% until 2026-11-06, ±6% from 2026-11-07, ±8% from 2026-12-22.
	lev := GenerateRandomWalkUniverseWithProfile([]string{"LEV_A"}, days, 4800, 0.30, 7, limits.ProfileLeveraged)
	levBars := lev["LEV_A"]
	found4, found6, found8 := false, false, false
	for i, b := range levBars {
		band := limits.BandPct(b.Date, limits.ProfileLeveraged)
		switch {
		case b.Date < limits.LeveragedWidenDate:
			if band != 0.04 {
				t.Fatalf("leveraged date %s band=%v want 0.04", b.Date, band)
			}
			found4 = true
		case b.Date < limits.BandScheduleDate:
			if band != 0.06 {
				t.Fatalf("leveraged date %s band=%v want 0.06", b.Date, band)
			}
			found6 = true
		default:
			if band != 0.08 {
				t.Fatalf("leveraged date %s band=%v want 0.08", b.Date, band)
			}
			found8 = true
		}
		wantUpper := math.Round(b.PrevClose*(1+band)*10) / 10
		if math.Abs(b.UpperLimit-wantUpper) > 0.11 {
			t.Fatalf("leveraged[%d] %s upper=%v want %v", i, b.Date, b.UpperLimit, wantUpper)
		}
		if b.Close > b.UpperLimit+0.11 || b.Close < b.LowerLimit-0.11 {
			t.Fatalf("leveraged[%d] %s close=%v outside [%v, %v]", i, b.Date, b.Close, b.LowerLimit, b.UpperLimit)
		}
	}
	if !found4 || !found6 || !found8 {
		t.Fatalf("leveraged window should span all three phases: found4=%v found6=%v found8=%v", found4, found6, found8)
	}
	// Exact boundary bars: 2026-11-06 -> 4%, 2026-11-07 -> 6%, 2026-12-21 -> 6%, 2026-12-22 -> 8%.
	for i := 1; i < len(levBars); i++ {
		prev, cur := levBars[i-1], levBars[i]
		if prev.Date == "2026-11-06" && cur.Date == "2026-11-07" {
			if math.Abs(prev.UpperLimit/prev.PrevClose-1.04) > 0.001 || math.Abs(cur.UpperLimit/cur.PrevClose-1.06) > 0.001 {
				t.Errorf("leveraged boundary 11-06->11-07 ratios: %.4f -> %.4f want 1.04 -> 1.06",
					prev.UpperLimit/prev.PrevClose, cur.UpperLimit/cur.PrevClose)
			}
		}
		if prev.Date == "2026-12-21" && cur.Date == "2026-12-22" {
			if math.Abs(prev.UpperLimit/prev.PrevClose-1.06) > 0.001 || math.Abs(cur.UpperLimit/cur.PrevClose-1.08) > 0.001 {
				t.Errorf("leveraged boundary 12-21->12-22 ratios: %.4f -> %.4f want 1.06 -> 1.08",
					prev.UpperLimit/prev.PrevClose, cur.UpperLimit/cur.PrevClose)
			}
		}
	}
}

type mockSingleSymbolStrategy struct {
	symbol   string
	sellHeld bool
}

func (m *mockSingleSymbolStrategy) ID() string   { return "mock_single" }
func (m *mockSingleSymbolStrategy) Name() string { return "Mock Single Symbol" }
func (m *mockSingleSymbolStrategy) GenerateSignals(date string, hist map[string][]DailyBar, pos map[string]Position, params map[string]float64) []Signal {
	if _, held := pos[m.symbol]; held {
		if m.sellHeld {
			return []Signal{{Symbol: m.symbol, Side: TradeSideSell, Reason: "mock sell"}}
		}
		return nil
	}
	return []Signal{{Symbol: m.symbol, Side: TradeSideBuy, Reason: "mock buy"}}
}

func TestEngine_DynamicBandsFillMissingLimitsAndAudit(t *testing.T) {
	// PrevClose 10000, no explicit limits: engine must fill ±3% on 2026-12-21
	// and ±5% on 2026-12-22. A close pinned at 10300 on 2026-12-21 is an upper
	// lock and blocks the buy until the next (unlocked) session.
	bars := map[string][]DailyBar{
		"SYM_LOCK": {
			{Date: "2026-12-18", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-21", Open: 10100, High: 10300, Low: 10300, Close: 10300, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-22", Open: 10400, High: 10815, Low: 10400, Close: 10700, PrevClose: 10300, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-23", Open: 10700, High: 10800, Low: 10600, Close: 10750, PrevClose: 10700, Volume: 1000, TradesCount: 10},
		},
	}
	req := BacktestRequest{
		StrategyID:        "mock_buy",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
	}
	engine := NewBacktestEngine(req.FeeModel)
	res, err := engine.Run(req, bars, &mockSingleSymbolStrategy{symbol: "SYM_LOCK"})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if len(res.Trades) != 1 {
		t.Fatalf("trades = %d, want 1 (buy delayed past lock): %+v", len(res.Trades), res.Trades)
	}
	if res.Trades[0].Side != TradeSideBuy || res.Trades[0].Date != "2026-12-22" {
		t.Errorf("expected BUY on 2026-12-22 after lock release, got %s %s", res.Trades[0].Side, res.Trades[0].Date)
	}
	if res.ExecutionAudit.PriceBandMode != "dynamic_schedule" || res.ExecutionAudit.InstrumentProfile != "standard" {
		t.Errorf("audit band mode/profile = %+v", res.ExecutionAudit)
	}
	if res.ExecutionAudit.OrdersBlockedByUpperLock != 1 {
		t.Errorf("upper-lock blocks = %d, want 1", res.ExecutionAudit.OrdersBlockedByUpperLock)
	}
	if res.ExecutionAudit.OrdersBlockedByLowerLock != 0 {
		t.Errorf("lower-lock blocks = %d, want 0", res.ExecutionAudit.OrdersBlockedByLowerLock)
	}
}

func TestEngine_LowerLockSellBlockedAndAudit(t *testing.T) {
	// 5% band after 2026-12-22: close 9500 from prev 10000 is a lower lock on
	// 2026-12-23, blocking the sell until the next session.
	bars := map[string][]DailyBar{
		"SYM_FALL": {
			{Date: "2026-12-21", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-22", Open: 10000, High: 10200, Low: 9800, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-23", Open: 9500, High: 9500, Low: 9500, Close: 9500, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-24", Open: 9400, High: 9600, Low: 9400, Close: 9500, PrevClose: 9500, Volume: 1000, TradesCount: 10},
		},
	}
	req := BacktestRequest{
		StrategyID:        "mock_roundtrip",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		EnforceSuspension: true,
		FeeModel:          DefaultFeeModel(),
	}
	engine := NewBacktestEngine(req.FeeModel)
	res, err := engine.Run(req, bars, &mockSingleSymbolStrategy{symbol: "SYM_FALL", sellHeld: true})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if len(res.Trades) != 2 {
		t.Fatalf("trades = %d, want 2 (buy then delayed sell): %+v", len(res.Trades), res.Trades)
	}
	if res.Trades[0].Side != TradeSideBuy || res.Trades[0].Date != "2026-12-22" {
		t.Errorf("expected BUY on 2026-12-22, got %s %s", res.Trades[0].Side, res.Trades[0].Date)
	}
	if res.Trades[1].Side != TradeSideSell || res.Trades[1].Date != "2026-12-24" {
		t.Errorf("expected SELL on 2026-12-24 after lower lock release, got %s %s", res.Trades[1].Side, res.Trades[1].Date)
	}
	if res.ExecutionAudit.OrdersBlockedByLowerLock != 1 || res.ExecutionAudit.OrdersBlockedByUpperLock != 0 {
		t.Errorf("audit lock blocks = %+v, want lower=1 upper=0", res.ExecutionAudit)
	}
}

func TestEngine_ExplicitBandOverrideAndLeveragedProfile(t *testing.T) {
	// Explicit 7% override: close pinned at +7% is locked even though the
	// scheduled standard band is 5%.
	bars := map[string][]DailyBar{
		"SYM_OVR": {
			{Date: "2026-12-21", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-22", Open: 10600, High: 10700, Low: 10700, Close: 10700, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-23", Open: 10700, High: 11000, Low: 10700, Close: 10900, PrevClose: 10700, Volume: 1000, TradesCount: 10},
		},
	}
	fee := DefaultFeeModel()
	fee.DailyPriceLimitPct = 0.07
	req := BacktestRequest{
		StrategyID:        "mock_buy",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		FeeModel:          fee,
	}
	res, err := NewBacktestEngine(fee).Run(req, bars, &mockSingleSymbolStrategy{symbol: "SYM_OVR"})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if res.ExecutionAudit.PriceBandMode != "fee_model_override" {
		t.Errorf("band mode = %q, want fee_model_override", res.ExecutionAudit.PriceBandMode)
	}
	if res.ExecutionAudit.OrdersBlockedByUpperLock != 1 {
		t.Errorf("override upper-lock blocks = %d, want 1", res.ExecutionAudit.OrdersBlockedByUpperLock)
	}
	if len(res.Trades) != 1 || res.Trades[0].Date != "2026-12-23" {
		t.Errorf("expected buy on 2026-12-23, trades=%+v", res.Trades)
	}

	// Leveraged profile: +8% on 2026-12-22 is locked for a leveraged fund.
	levBars := map[string][]DailyBar{
		"SYM_LEV": {
			{Date: "2026-12-21", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-22", Open: 10600, High: 10800, Low: 10800, Close: 10800, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-23", Open: 10800, High: 11000, Low: 10800, Close: 10900, PrevClose: 10800, Volume: 1000, TradesCount: 10},
		},
	}
	levReq := BacktestRequest{
		StrategyID:        "mock_buy",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		InstrumentProfile: "leveraged",
		FeeModel:          DefaultFeeModel(),
	}
	levRes, err := NewBacktestEngine(levReq.FeeModel).Run(levReq, levBars, &mockSingleSymbolStrategy{symbol: "SYM_LEV"})
	if err != nil {
		t.Fatalf("leveraged run failed: %v", err)
	}
	if levRes.ExecutionAudit.InstrumentProfile != "leveraged" || levRes.ExecutionAudit.PriceBandMode != "dynamic_schedule" {
		t.Errorf("leveraged audit = %+v", levRes.ExecutionAudit)
	}
	if levRes.ExecutionAudit.OrdersBlockedByUpperLock != 1 {
		t.Errorf("leveraged upper-lock blocks = %d, want 1", levRes.ExecutionAudit.OrdersBlockedByUpperLock)
	}
	if len(levRes.Trades) != 1 || levRes.Trades[0].Date != "2026-12-23" {
		t.Errorf("leveraged expected buy on 2026-12-23, trades=%+v", levRes.Trades)
	}
}

func TestEngine_RegimeFilterBlocksOnlyEntries(t *testing.T) {
	bars := map[string][]DailyBar{
		"SYM_REG": {
			{Date: "2026-12-20", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-21", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-22", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
			{Date: "2026-12-23", Open: 10000, High: 10100, Low: 9900, Close: 10000, PrevClose: 10000, Volume: 1000, TradesCount: 10},
		},
	}
	req := BacktestRequest{
		StrategyID:        "mock_regime",
		InitialCapital:    100_000_000,
		MaxPositions:      1,
		EnforceLimitLocks: true,
		BlockedEntryDates: map[string]bool{"2026-12-21": true, "2026-12-23": true},
		FeeModel:          DefaultFeeModel(),
	}
	res, err := NewBacktestEngine(req.FeeModel).Run(req, bars, &mockSingleSymbolStrategy{symbol: "SYM_REG", sellHeld: true})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if res.ExecutionAudit.OrdersBlockedByRegime != 1 {
		t.Errorf("OrdersBlockedByRegime = %d, want 1", res.ExecutionAudit.OrdersBlockedByRegime)
	}
	// Entry blocked on 2026-12-21 -> executed on 2026-12-22 -> SELL still allowed on blocked date 2026-12-23.
	if len(res.Trades) != 2 || res.Trades[0].Date != "2026-12-22" || res.Trades[1].Date != "2026-12-23" {
		t.Errorf("unexpected trades: %+v", res.Trades)
	}
}
