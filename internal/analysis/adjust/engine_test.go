package adjust

import (
	"math"
	"strings"
	"testing"
	"time"
)

func approxT(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %v want %v (tol %v)", name, got, want, tol)
	}
}

func testCard(now time.Time) CorporateAction {
	return CorporateAction{
		Symbol: "فولاد", InsCode: "35700344742885862",
		ExDate: "2026-12-15", Kind: KindCapitalIncrease, IncreasePct: 100,
		SourceNote: "test assembly approval",
	}
}

func TestCorporateAction_Validate(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	valid := func() CorporateAction {
		a := testCard(now)
		return a
	}
	a := valid()
	if err := a.NormalizeAndValidate(now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.ID == "" || a.ID[:4] != "act_" || a.RecordedAt.IsZero() {
		t.Errorf("ID/RecordedAt not set: %+v", a)
	}
	// Deterministic ID.
	b := valid()
	if err := b.NormalizeAndValidate(now); err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Errorf("ID not deterministic: %s vs %s", a.ID, b.ID)
	}

	cases := []struct {
		name   string
		mutate func(x *CorporateAction)
		want   string
	}{
		{"no symbol", func(x *CorporateAction) { x.Symbol = ""; x.InsCode = "" }, "at least one of symbol or ins_code"},
		{"bad ex date", func(x *CorporateAction) { x.ExDate = "1405/09/24" }, "YYYY-MM-DD"},
		{"far future", func(x *CorporateAction) { x.ExDate = "2028-01-01" }, "more than a year"},
		{"inc not positive", func(x *CorporateAction) { x.IncreasePct = 0 }, "increase_pct greater than zero"},
		{"inc with dps", func(x *CorporateAction) { x.CashDividendRial = 100 }, "use kind=combined"},
		{"div no amount", func(x *CorporateAction) { x.Kind = KindCashDividend; x.IncreasePct = 0 }, "requires cash_dividend_rial"},
		{"div with inc", func(x *CorporateAction) { x.Kind = KindCashDividend; x.CashDividendRial = 100 }, "must not carry increase_pct"},
		{"combined missing div", func(x *CorporateAction) { x.Kind = KindCombined }, "combined requires both"},
		{"bad kind", func(x *CorporateAction) { x.Kind = "split" }, "kind must be"},
		{"negative", func(x *CorporateAction) { x.SubscriptionPriceRial = -1 }, "must be non-negative"},
		{"no source", func(x *CorporateAction) { x.SourceNote = "" }, "at least one of source_url or source_note"},
		{"bad url", func(x *CorporateAction) { x.SourceURL = "codal.ir/x" }, "http(s) URL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x := valid()
			tc.mutate(&x)
			err := x.NormalizeAndValidate(now)
			if err == nil || !contains(err.Error(), tc.want) {
				t.Errorf("err=%v want containing %q", err, tc.want)
			}
		})
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func bar(date string, close float64, volume int64) Bar {
	return Bar{Date: date, Open: close, High: close, Low: close, Close: close, LastTrade: close, Volume: volume, Value: close * float64(volume)}
}

func TestApply_BonusCapitalIncrease100Pct(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	a := testCard(now)
	a.ExDate = "2026-12-13"
	_ = a.NormalizeAndValidate(now)
	// Ex-date 2026-12-13 is bars[3] after sorting.
	bars := []Bar{
		bar("2026-12-13", 5000, 1000),
		bar("2026-12-10", 10000, 1000),
		bar("2026-12-11", 10100, 2000),
		bar("2026-12-12", 10200, 3000),
		bar("2026-12-14", 5050, 1500),
	}

	raw := Apply(bars, nil, DefaultGapThresholdPct)
	out := Apply(bars, []CorporateAction{a}, DefaultGapThresholdPct)
	if len(out.Bars) != 5 {
		t.Fatalf("bars=%d", len(out.Bars))
	}
	if out.Bars[0].Date != "2026-12-10" {
		t.Fatalf("bars not sorted ascending: %s", out.Bars[0].Date)
	}
	// Before ex-date: halved prices, doubled volume.
	for i, wantClose := range []float64{5000, 5050, 5100} {
		approxT(t, "close", out.Bars[i].Close, wantClose, 0.001)
		approxT(t, "open", out.Bars[i].Open, wantClose, 0.001)
		approxT(t, "high", out.Bars[i].High, wantClose, 0.001)
		approxT(t, "low", out.Bars[i].Low, wantClose, 0.001)
	}
	if out.Bars[0].Volume != 2000 || out.Bars[1].Volume != 4000 || out.Bars[2].Volume != 6000 {
		t.Errorf("volumes=%d,%d,%d want 2000,4000,6000", out.Bars[0].Volume, out.Bars[1].Volume, out.Bars[2].Volume)
	}
	approxT(t, "preserved value", out.Bars[0].Close*float64(out.Bars[0].Volume), 10_000_000, 0.001)
	// On/after ex-date unchanged.
	approxT(t, "ex close", out.Bars[3].Close, 5000, 0.001)
	if out.Bars[3].Volume != 1000 {
		t.Errorf("ex volume changed: %d", out.Bars[3].Volume)
	}
	approxT(t, "next close", out.Bars[4].Close, 5050, 0.001)
	// YesterdayPrice chained on adjusted series.
	approxT(t, "yesterday ex", out.Bars[3].YesterdayPrice, 5100, 0.001)
	approxT(t, "yesterday ex+1", out.Bars[4].YesterdayPrice, 5000, 0.001)

	if len(out.Summary.AppliedActions) != 1 {
		t.Fatalf("applied=%d", len(out.Summary.AppliedActions))
	}
	ap := out.Summary.AppliedActions[0]
	approxT(t, "factor", ap.AdjustmentFactor, 0.5, 1e-9)
	approxT(t, "theoretical", ap.TheoreticalExPrice, 5100, 0.01)
	approxT(t, "pre close", ap.PreActionClose, 10200, 0.01)
	if ap.BarsAffected != 3 {
		t.Errorf("bars affected=%d want 3", ap.BarsAffected)
	}
	approxT(t, "ex close vs theoretical", ap.ExDateVsTheoreticalPct, -1.96, 0.01)
	if len(out.Summary.UnexplainedGaps) != 0 {
		t.Errorf("adjusted series should be continuous, gaps=%+v", out.Summary.UnexplainedGaps)
	}

	// Without the action, the same series shows the corporate-action gap.
	gaps := raw.Summary.UnexplainedGaps
	if len(gaps) != 1 || gaps[0].Date != "2026-12-13" {
		t.Fatalf("raw gaps=%+v want one on ex-date", gaps)
	}
	approxT(t, "raw gap pct", gaps[0].ChangePct, -50.98, 0.01)
}

func TestApply_CashDividendAndCombined(t *testing.T) {
	// Cash dividend: pre close 10000, DPS 1000 -> factor 0.9.
	div := CorporateAction{ID: "a1", ExDate: "2026-12-12", Kind: KindCashDividend, CashDividendRial: 1000}
	bars := []Bar{bar("2026-12-11", 10000, 500), bar("2026-12-12", 9000, 400)}
	out := Apply(bars, []CorporateAction{div}, 10)
	approxT(t, "div adjusted close", out.Bars[0].Close, 9000, 0.001)
	approxT(t, "div yesterday", out.Bars[1].YesterdayPrice, 9000, 0.001)
	if len(out.Summary.UnexplainedGaps) != 0 || len(out.Summary.AppliedActions) != 1 {
		t.Errorf("unexpected summary: %+v", out.Summary)
	}
	approxT(t, "div factor", out.Summary.AppliedActions[0].AdjustmentFactor, 0.9, 1e-9)

	// Combined: pre 10000, +20% at 1000, DPS 500 -> factor 9700/12000.
	comb := CorporateAction{ID: "a2", ExDate: "2026-12-12", Kind: KindCombined, IncreasePct: 20, SubscriptionPriceRial: 1000, CashDividendRial: 500}
	combBars := []Bar{bar("2026-12-11", 10000, 500), bar("2026-12-12", 8080, 400)}
	out2 := Apply(combBars, []CorporateAction{comb}, 10)
	wantM := 9700.0 / 12000.0
	approxT(t, "combined factor", out2.Summary.AppliedActions[0].AdjustmentFactor, wantM, 1e-9)
	approxT(t, "combined adjusted close", out2.Bars[0].Close, 10000*wantM, 0.001)
	approxT(t, "combined theoretical", out2.Summary.AppliedActions[0].TheoreticalExPrice, 10000*wantM, 0.01)
	if len(out2.Summary.UnexplainedGaps) != 0 {
		t.Errorf("combined series should be continuous: %+v", out2.Summary.UnexplainedGaps)
	}
}

func TestApply_MultipleActionsChain(t *testing.T) {
	a1 := CorporateAction{ID: "a1", ExDate: "2026-12-11", Kind: KindCapitalIncrease, IncreasePct: 100}
	a2 := CorporateAction{ID: "a2", ExDate: "2026-12-12", Kind: KindCashDividend, CashDividendRial: 1000}
	bars := []Bar{
		bar("2026-12-12", 4100, 1000),
		bar("2026-12-10", 10000, 1000),
		bar("2026-12-11", 5000, 2000),
	}
	out := Apply(bars, []CorporateAction{a2, a1}, 10)
	if len(out.Summary.AppliedActions) != 2 {
		t.Fatalf("applied=%d", len(out.Summary.AppliedActions))
	}
	// a1: pre 10000, 100% bonus -> 0.5. a2: pre raw 5000, DPS 1000 -> 0.8.
	approxT(t, "d1 close", out.Bars[0].Close, 4000, 0.001)
	approxT(t, "d2 close", out.Bars[1].Close, 4000, 0.001)
	approxT(t, "d3 close", out.Bars[2].Close, 4100, 0.001)
	approxT(t, "d2 yesterday", out.Bars[1].YesterdayPrice, 4000, 0.001)
	approxT(t, "d3 yesterday", out.Bars[2].YesterdayPrice, 4000, 0.001)
	if out.Bars[0].Volume != 2500 { // 1000 / (0.5*0.8)
		t.Errorf("d1 volume=%d want 2500", out.Bars[0].Volume)
	}
	if len(out.Summary.UnexplainedGaps) != 0 {
		t.Errorf("chained series should be continuous: %+v", out.Summary.UnexplainedGaps)
	}
}

func TestApply_SkippedActions(t *testing.T) {
	bars := []Bar{bar("2026-12-10", 10000, 100), bar("2026-12-11", 10100, 100), bar("2026-12-12", 10200, 100)}
	actions := []CorporateAction{
		{ID: "before", ExDate: "2026-12-01", Kind: KindCashDividend, CashDividendRial: 500},
		{ID: "after", ExDate: "2026-12-20", Kind: KindCashDividend, CashDividendRial: 500},
		{ID: "huge", ExDate: "2026-12-12", Kind: KindCashDividend, CashDividendRial: 20000},
	}
	out := Apply(bars, actions, 10)
	if len(out.Summary.AppliedActions) != 0 {
		t.Fatalf("no action should apply: %+v", out.Summary.AppliedActions)
	}
	if len(out.Summary.SkippedActions) != 3 {
		t.Fatalf("skipped=%d want 3", len(out.Summary.SkippedActions))
	}
	for _, s := range out.Summary.SkippedActions {
		switch s.Action.ID {
		case "before":
			if !contains(s.Reason, "before the first loaded bar") {
				t.Errorf("before reason=%s", s.Reason)
			}
		case "after":
			if !contains(s.Reason, "after the last loaded bar") {
				t.Errorf("after reason=%s", s.Reason)
			}
		case "huge":
			if !contains(s.Reason, "non-positive price") {
				t.Errorf("huge reason=%s", s.Reason)
			}
		}
	}
	// Prices untouched when nothing applied.
	approxT(t, "unchanged", out.Bars[0].Close, 10000, 0)
}

func TestDetectGaps(t *testing.T) {
	bars := []Bar{
		bar("2026-12-10", 1000, 10),
		bar("2026-12-11", 960, 10),  // -4% normal
		bar("2026-12-12", 900, 10),  // -6.25% normal
		bar("2026-12-13", 5000, 10), // +455% anomaly
	}
	gaps := DetectGaps(bars, 10)
	if len(gaps) != 1 || gaps[0].Date != "2026-12-13" {
		t.Fatalf("gaps=%+v", gaps)
	}
	if DetectGaps(bars, 0)[0].Date != "2026-12-13" {
		t.Errorf("zero threshold should fall back to default")
	}
	if len(DetectGaps(nil, 10)) != 0 {
		t.Errorf("nil bars should yield no gaps")
	}
}

func TestActionStore(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	path := t.TempDir() + "/corporate_actions.json"
	st, err := NewActionStore(path)
	if err != nil {
		t.Fatal(err)
	}
	a := testCard(now)
	if err := a.NormalizeAndValidate(now); err != nil {
		t.Fatal(err)
	}
	stored, existed, err := st.Add(a)
	if err != nil || existed || stored.ID != a.ID {
		t.Fatalf("add: existed=%v err=%v", existed, err)
	}
	if _, existed, _ := st.Add(a); !existed {
		t.Errorf("re-add should report existed")
	}
	b := testCard(now)
	b.Kind = KindCashDividend
	b.IncreasePct = 0
	b.CashDividendRial = 500
	b.ExDate = "2026-12-10"
	if err := b.NormalizeAndValidate(now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Add(b); err != nil {
		t.Fatal(err)
	}

	fs := st.ForSymbol("فولاد", "")
	if len(fs) != 2 || fs[0].ExDate != "2026-12-10" || fs[1].ExDate != "2026-12-15" {
		t.Errorf("ForSymbol order/content wrong: %+v", fs)
	}
	if byIns := st.ForSymbol("", "35700344742885862"); len(byIns) != 2 {
		t.Errorf("ForSymbol by ins code=%d want 2", len(byIns))
	}
	if none := st.ForSymbol("فملی", ""); len(none) != 0 {
		t.Errorf("unrelated symbol matched: %+v", none)
	}
	if lst := st.List("فولاد", 1); len(lst) != 1 || lst[0].ExDate != "2026-12-15" {
		t.Errorf("List newest first failed: %+v", lst)
	}
	if all := st.List("", 0); len(all) != 2 {
		t.Errorf("List all=%d want 2", len(all))
	}
	reloaded, err := NewActionStore(path)
	if err != nil || len(reloaded.List("", 0)) != 2 {
		t.Errorf("persist/reload failed: err=%v n=%d", err, len(reloaded.List("", 0)))
	}
	if _, err := NewActionStore(""); err == nil {
		t.Errorf("empty path should error")
	}
}
