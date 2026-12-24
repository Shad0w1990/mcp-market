package events

import (
	"math"
	"testing"
)

func approx(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %v, want %v (tol %v)", name, got, want, tol)
	}
}

func syntheticSession() ([]BreadthItem, map[string]FlowInput) {
	items := []BreadthItem{
		{InsCode: "1", Symbol: "A", Sector: "S1", Class: ClassStock, Close: 970, Last: 970, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, TotalShares: 1000, Volume: 1000, Value: 970000},
		{InsCode: "2", Symbol: "B", Sector: "S1", Class: ClassStock, Close: 1030, Last: 1030, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, TotalShares: 2000, Volume: 5000, Value: 5000000},
		{InsCode: "3", Symbol: "C", Sector: "S1", Class: ClassStock, Close: 980, Last: 980, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, TotalShares: 3000, Volume: 2000, Value: 1960000},
		{InsCode: "4", Symbol: "D", Sector: "S2", Class: ClassStock, Close: 2020, Last: 0, YesterdayClose: 2000, LowerLimit: 1940, UpperLimit: 2060, TotalShares: 500, Volume: 0, Value: 0},
		{InsCode: "5", Symbol: "E", Sector: "S2", Class: ClassStock, Close: 2000, Last: 2000, YesterdayClose: 2000, LowerLimit: 1940, UpperLimit: 2060, TotalShares: 1000, Volume: 100, Value: 200000},
		{InsCode: "6", Symbol: "F", Sector: "S2", Class: ClassStock, Close: 485, Last: 485, YesterdayClose: 500, LowerLimit: 485, UpperLimit: 515, TotalShares: 2000, Volume: 300, Value: 145500},
		{InsCode: "7", Symbol: "G", Sector: "S3", Class: ClassStock, Close: 510, Last: 510, YesterdayClose: 500, LowerLimit: 485, UpperLimit: 515, TotalShares: 1000, Volume: 400, Value: 204000},
		{InsCode: "8", Symbol: "H", Sector: "S3", Class: ClassStock, Close: 490, Last: 490, YesterdayClose: 500, LowerLimit: 485, UpperLimit: 515, TotalShares: 1000, Volume: 400, Value: 196000},
		{InsCode: "9", Symbol: "I", Sector: "S3", Class: ClassStock, Close: 505, Last: 505, YesterdayClose: 500, LowerLimit: 485, UpperLimit: 515, TotalShares: 1000, Volume: 100, Value: 50500},
		{InsCode: "10", Symbol: "J", Sector: "", Class: ClassStock, Close: 95, Last: 0, YesterdayClose: 100, LowerLimit: 95, UpperLimit: 105, TotalShares: 100000, Volume: 0, Value: 0},
		{InsCode: "11", Symbol: "R", Sector: "S1", Class: ClassRight, Close: 300, Last: 300, YesterdayClose: 310, Volume: 10, Value: 3000},
		{InsCode: "12", Symbol: "FND", Sector: "S1", Class: ClassFund, Close: 10000, Last: 10000, YesterdayClose: 10010, Volume: 10, Value: 100000},
	}
	flows := map[string]FlowInput{
		"1":  {BuyRealShares: 100, SellRealShares: 400, BuyLegalShares: 500, SellLegalShares: 0},
		"2":  {BuyRealShares: 600, SellRealShares: 100, BuyLegalShares: 0, SellLegalShares: 300},
		"6":  {BuyRealShares: 50, SellRealShares: 50, BuyLegalShares: 20, SellLegalShares: 20},
		"11": {BuyRealShares: 999, SellRealShares: 0},
	}
	return items, flows
}

func TestClassifyBoard(t *testing.T) {
	cases := []struct {
		flow  int
		board string
		want  string
	}{
		{1, "N1", ClassStock},
		{1, "N2", ClassStock},
		{2, "Z1", ClassStock},
		{2, "1Z", ClassStock},
		{4, "P1", ClassStock},
		{4, "C1", ClassStock},
		{1, "G3", ClassRight},
		{1, "F3", ClassRight},
		{2, "U3", ClassRight},
		{1, "51", ClassFund},
		{2, "TS", ClassFund},
		{2, "I1", ClassBond},
		{3, "31", ClassDerivative},
		{9, "N1", ClassOther},
		{1, "", ClassOther},
	}
	for _, c := range cases {
		if got := ClassifyBoard(c.flow, c.board); got != c.want {
			t.Errorf("ClassifyBoard(%d,%q)=%q want %q", c.flow, c.board, got, c.want)
		}
	}
}

func TestComputeBreadth_SyntheticSession(t *testing.T) {
	items, flows := syntheticSession()
	snap := ComputeBreadth(items, flows)
	b := snap.Breadth

	if b.UniverseCount != 10 {
		t.Fatalf("universe=%d want 10", b.UniverseCount)
	}
	if b.ActiveCount != 10 || b.TradedCount != 8 || b.NoTradeCount != 2 {
		t.Errorf("active/traded/notrade=%d/%d/%d want 10/8/2", b.ActiveCount, b.TradedCount, b.NoTradeCount)
	}
	if b.Advancing != 4 || b.Declining != 5 || b.Unchanged != 1 {
		t.Errorf("adv/dec/unch=%d/%d/%d want 4/5/1", b.Advancing, b.Declining, b.Unchanged)
	}
	approx(t, "advancing_pct", b.AdvancingPct, 40, 0.01)
	approx(t, "declining_pct", b.DecliningPct, 50, 0.01)
	approx(t, "unchanged_pct", b.UnchangedPct, 10, 0.01)
	if b.ClosedAtUpperLimit != 1 || b.ClosedAtLowerLimit != 2 {
		t.Errorf("locks upper/lower=%d/%d want 1/2", b.ClosedAtUpperLimit, b.ClosedAtLowerLimit)
	}
	approx(t, "equal_weight", b.EqualWeightChangePct, -0.8, 0.001)
	approx(t, "median", b.MedianChangePct, -1, 0.001)
	approx(t, "cap_weighted", b.CapWeightedChangePct, -2.46, 0.01)
	approx(t, "turnover", b.EquityTurnoverRial, 8726000, 0.5)

	if snap.ExcludedByClass[ClassRight] != 1 || snap.ExcludedByClass[ClassFund] != 1 {
		t.Errorf("excluded=%v want right=1 fund=1", snap.ExcludedByClass)
	}

	if snap.Flows == nil {
		t.Fatal("expected flows summary")
	}
	f := snap.Flows
	if f.CoveredSymbols != 3 {
		t.Errorf("covered=%d want 3", f.CoveredSymbols)
	}
	if f.RealNetShares != 200 {
		t.Errorf("real_net_shares=%d want 200", f.RealNetShares)
	}
	approx(t, "real_net_value", f.RealNetValueRial, 224000, 0.5)
	if f.LegalNetShares != 200 {
		t.Errorf("legal_net_shares=%d want 200", f.LegalNetShares)
	}
	approx(t, "legal_net_value", f.LegalNetValueRial, 176000, 0.5)
	if f.SymbolsRealNetBuy != 1 || f.SymbolsRealNetSell != 1 || f.SymbolsRealNetZero != 1 {
		t.Errorf("flow symbol counts=%d/%d/%d want 1/1/1", f.SymbolsRealNetBuy, f.SymbolsRealNetSell, f.SymbolsRealNetZero)
	}

	if snap.SectorCount != 3 {
		t.Fatalf("sector_count=%d want 3", snap.SectorCount)
	}
	if snap.SectorWeakest[0].Sector != "S1" || snap.SectorWeakest[1].Sector != "S2" || snap.SectorWeakest[2].Sector != "S3" {
		t.Errorf("weakest order=%v", []string{snap.SectorWeakest[0].Sector, snap.SectorWeakest[1].Sector, snap.SectorWeakest[2].Sector})
	}
	approx(t, "S1 median", snap.SectorWeakest[0].MedianChangePct, -2, 0.001)
	if snap.SectorWeakest[0].ClosedAtLower != 1 || snap.SectorWeakest[0].ClosedAtUpper != 1 {
		t.Errorf("S1 locks lower/upper=%d/%d want 1/1", snap.SectorWeakest[0].ClosedAtLower, snap.SectorWeakest[0].ClosedAtUpper)
	}
	if snap.SectorStrongest[0].Sector != "S3" {
		t.Errorf("strongest[0]=%s want S3", snap.SectorStrongest[0].Sector)
	}
	approx(t, "selling pressure", snap.SellingPressure, 50.83, 0.1)
	if snap.PressureLabel != PressureElevated {
		t.Errorf("label=%s want ELEVATED", snap.PressureLabel)
	}
}

func TestComputeBreadth_CalmLowerThanHeavySelloff(t *testing.T) {
	calm := []BreadthItem{
		{InsCode: "1", Class: ClassStock, Close: 1010, Last: 1010, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 101000},
		{InsCode: "2", Class: ClassStock, Close: 1005, Last: 1005, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 100500},
		{InsCode: "3", Class: ClassStock, Close: 1020, Last: 1020, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 102000},
		{InsCode: "4", Class: ClassStock, Close: 990, Last: 990, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 99000},
	}
	shock := []BreadthItem{
		{InsCode: "1", Class: ClassStock, Close: 970, Last: 970, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 97000},
		{InsCode: "2", Class: ClassStock, Close: 970, Last: 970, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 97000},
		{InsCode: "3", Class: ClassStock, Close: 970, Last: 970, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 97000},
		{InsCode: "4", Class: ClassStock, Close: 980, Last: 980, YesterdayClose: 1000, LowerLimit: 970, UpperLimit: 1030, Volume: 100, Value: 98000},
	}
	c := ComputeBreadth(calm, nil)
	s := ComputeBreadth(shock, nil)
	if !(c.SellingPressure < s.SellingPressure) {
		t.Fatalf("expected calm (%v) < shock (%v)", c.SellingPressure, s.SellingPressure)
	}
	if c.SellingPressure > 25 {
		t.Errorf("calm score=%v expected LOW", c.SellingPressure)
	}
	if s.SellingPressure < 75 || s.PressureLabel != PressureSevere {
		t.Errorf("shock score=%v label=%s expected SEVERE", s.SellingPressure, s.PressureLabel)
	}
	if c.Flows != nil {
		t.Errorf("expected nil flows when none supplied")
	}
}

func TestComputeBreadth_Empty(t *testing.T) {
	snap := ComputeBreadth(nil, nil)
	if snap.Breadth.ActiveCount != 0 || snap.PressureLabel != "UNKNOWN" {
		t.Errorf("empty snapshot: active=%d label=%s", snap.Breadth.ActiveCount, snap.PressureLabel)
	}
	if snap.SectorWeakest == nil || snap.SectorStrongest == nil {
		t.Errorf("sector slices must be non-nil")
	}
}

func TestClassifyFundAndFundFlows(t *testing.T) {
	items := []BreadthItem{
		{InsCode: "s1", Symbol: "STK1", Sector: "فلزات", Class: ClassStock, Close: 1000, Last: 1000, YesterdayClose: 1000, Volume: 100, Value: 100000},
		{InsCode: "s2", Symbol: "STK2", Sector: "فلزات", Class: ClassStock, Close: 1000, Last: 1000, YesterdayClose: 1000, Volume: 100, Value: 100000},
		{InsCode: "s3", Symbol: "STK3", Sector: "فلزات", Class: ClassStock, Close: 1000, Last: 1000, YesterdayClose: 1000, Volume: 100, Value: 100000},
		{InsCode: "f1", Symbol: "کامیاب", CompanyName: "صندوق درآمد ثابت کامیاب", Class: ClassFund, Close: 10000, Last: 10000, YesterdayClose: 9990, Volume: 50, Value: 500000, NAV: 9900},
		{InsCode: "f2", Symbol: "عیار", CompanyName: "صندوق پشتوانه طلا عیار", Class: ClassFund, Close: 20000, Last: 21000, YesterdayClose: 19500, Volume: 40, Value: 800000, NAV: 20000},
		{InsCode: "f3", Symbol: "اهرم", CompanyName: "صندوق سهامی اهرمی کاریزما", Class: ClassFund, Close: 30000, Last: 30000, YesterdayClose: 29000, Volume: 20, Value: 600000, NAV: 0},
		{InsCode: "f4", Symbol: "متوازن", CompanyName: "صندوق مختلط متوازن", Class: ClassFund, Close: 1000, Last: 1000, YesterdayClose: 1000, Volume: 10, Value: 10000},
	}
	flows := map[string]FlowInput{
		"s1": {BuyRealShares: 100, SellRealShares: 20, BuyRealCount: 2, SellRealCount: 2},
		"f1": {BuyRealShares: 10, SellRealShares: 30},
		"f2": {BuyRealShares: 25, SellRealShares: 5},
	}
	snap := ComputeBreadth(items, flows)
	if len(snap.FundFlows) != 4 {
		t.Fatalf("fund_flows buckets=%d want 4: %+v", len(snap.FundFlows), snap.FundFlows)
	}
	approx(t, "fixed_income net", snap.FundFlows[FundFixedIncome].RealNetValueRial, -200000, 0.5)
	approx(t, "fixed_income flow/turn", snap.FundFlows[FundFixedIncome].FlowToTurnoverPct, -40, 0.01)
	approx(t, "gold net", snap.FundFlows[FundGold].RealNetValueRial, 400000, 0.5)
	approx(t, "gold nav spread", snap.FundFlows[FundGold].AvgNAVSpreadPct, 5.0, 0.01)
	if _, ok := snap.FundFlows[FundLeveraged]; !ok {
		t.Errorf("expected leveraged fund bucket")
	}
	if _, ok := snap.FundFlows[FundOther]; !ok {
		t.Errorf("expected other_fund bucket for mixed fund")
	}
	sec := snap.SectorStats["فلزات"]
	approx(t, "sector turnover share", sec.TurnoverSharePct, 100, 0.01)
	approx(t, "sector real net", sec.RealNetValueRial, 80000, 0.5)
	approx(t, "sector buyer power", sec.BuyerPowerRatio, 5.0, 0.01)
}
