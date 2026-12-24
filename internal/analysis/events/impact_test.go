package events

import (
	"testing"
	"time"
)

func impactCard(now time.Time, scope string, sectors, symbols []string, expected string) EventCard {
	return EventCard{
		ID:                "evt_test",
		Title:             "رویداد آزمایشی",
		Category:          CatGeopoliticalStress,
		AnnouncedAt:       now.Add(-3 * time.Hour),
		Scope:             scope,
		Sectors:           sectors,
		Symbols:           symbols,
		ExpectedDirection: expected,
		SourceName:        "test",
		Verification:      VerificationReported,
	}
}

func TestComputeImpact_MarketScope(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	items, flows := syntheticSession()
	snap := ComputeBreadth(items, flows)

	card := impactCard(now, ScopeMarket, nil, nil, DirectionNegative)
	rep := ComputeImpact(card, items, snap, now)

	if rep.HoursSinceAnnouncement != 3 {
		t.Errorf("hours=%v want 3", rep.HoursSinceAnnouncement)
	}
	if rep.ObservedMetric != "market_median_change_pct" {
		t.Errorf("metric=%s", rep.ObservedMetric)
	}
	approx(t, "observed", rep.ObservedValuePct, -1, 0.001)
	if rep.ObservedDirection != DirectionNegative {
		t.Errorf("observed direction=%s want negative", rep.ObservedDirection)
	}
	if rep.ExpectedVsObserved != AlignmentConsistent {
		t.Errorf("alignment=%s want CONSISTENT", rep.ExpectedVsObserved)
	}
	if len(rep.Notes) == 0 {
		t.Errorf("expected explanatory notes")
	}

	card.ExpectedDirection = DirectionPositive
	if got := ComputeImpact(card, items, snap, now).ExpectedVsObserved; got != AlignmentOpposite {
		t.Errorf("alignment=%s want OPPOSITE", got)
	}
	card.ExpectedDirection = DirectionMixed
	if got := ComputeImpact(card, items, snap, now).ExpectedVsObserved; got != AlignmentMixed {
		t.Errorf("alignment=%s want MIXED", got)
	}
	card.ExpectedDirection = DirectionUnknown
	if got := ComputeImpact(card, items, snap, now).ExpectedVsObserved; got != AlignmentNotAssessed {
		t.Errorf("alignment=%s want NOT_ASSESSED", got)
	}
}

func TestComputeImpact_SectorScope(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	items, flows := syntheticSession()
	snap := ComputeBreadth(items, flows)

	card := impactCard(now, ScopeSector, []string{"S1", "s3", "ناموجود"}, nil, DirectionNegative)
	rep := ComputeImpact(card, items, snap, now)

	if len(rep.EventSectors) != 2 {
		t.Fatalf("event sectors=%d want 2", len(rep.EventSectors))
	}
	if len(rep.MissingSectors) != 1 || rep.MissingSectors[0] != "ناموجود" {
		t.Errorf("missing sectors=%v", rep.MissingSectors)
	}
	if rep.ObservedMetric != "event_sectors_mean_median_change_pct" {
		t.Errorf("metric=%s", rep.ObservedMetric)
	}
	// S1 median -2, S3 median +1 -> mean -0.5
	approx(t, "observed", rep.ObservedValuePct, -0.5, 0.001)
	if rep.ObservedDirection != DirectionNegative {
		t.Errorf("observed direction=%s want negative", rep.ObservedDirection)
	}
	if rep.ExpectedVsObserved != AlignmentConsistent {
		t.Errorf("alignment=%s want CONSISTENT", rep.ExpectedVsObserved)
	}
}

func TestComputeImpact_SymbolScope(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	items, flows := syntheticSession()
	snap := ComputeBreadth(items, flows)

	card := impactCard(now, ScopeSymbols, nil, []string{"B", "A", "10", "ZZZ"}, DirectionNegative)
	rep := ComputeImpact(card, items, snap, now)

	if len(rep.SymbolReactions) != 3 {
		t.Fatalf("symbol reactions=%d want 3: %+v", len(rep.SymbolReactions), rep.SymbolReactions)
	}
	if len(rep.MissingSymbols) != 1 || rep.MissingSymbols[0] != "ZZZ" {
		t.Errorf("missing symbols=%v", rep.MissingSymbols)
	}

	bySym := map[string]SymbolReaction{}
	for _, r := range rep.SymbolReactions {
		bySym[r.Symbol] = r
	}

	b := bySym["B"]
	approx(t, "B change", b.ChangePct, 3, 0.001)
	if b.Benchmark != "sector_median" {
		t.Errorf("B benchmark=%s want sector_median", b.Benchmark)
	}
	approx(t, "B benchmark", b.BenchmarkChangePct, -2, 0.001)
	approx(t, "B AR", b.AbnormalReturnPct, 5, 0.001)
	if !b.LastAtUpperLimit || b.LastAtLowerLimit {
		t.Errorf("B lock flags upper=%v lower=%v want true/false", b.LastAtUpperLimit, b.LastAtLowerLimit)
	}
	approx(t, "B turnover share", b.TurnoverShareOfMarket, 57.3, 0.01)

	a := bySym["A"]
	approx(t, "A AR", a.AbnormalReturnPct, -1, 0.001)
	if !a.LastAtLowerLimit || a.LastAtUpperLimit {
		t.Errorf("A lock flags upper=%v lower=%v want false/true", a.LastAtUpperLimit, a.LastAtLowerLimit)
	}

	// InsCode match; sector empty means market-median benchmark.
	j := bySym["J"]
	approx(t, "J change", j.ChangePct, -5, 0.001)
	if j.Benchmark != "market_median" {
		t.Errorf("J benchmark=%s want market_median", j.Benchmark)
	}
	approx(t, "J benchmark", j.BenchmarkChangePct, -1, 0.001)
	approx(t, "J AR", j.AbnormalReturnPct, -4, 0.001)

	// Mean AR = (5 - 1 - 4) / 3 = 0 -> flat -> MIXED
	approx(t, "observed", rep.ObservedValuePct, 0, 0.001)
	if rep.ObservedDirection != DirectionMixed {
		t.Errorf("observed direction=%s want mixed", rep.ObservedDirection)
	}
	if rep.ExpectedVsObserved != AlignmentMixed {
		t.Errorf("alignment=%s want MIXED", rep.ExpectedVsObserved)
	}
}

func TestComputeImpact_EmptySnapshot(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	snap := ComputeBreadth(nil, nil)
	card := impactCard(now, ScopeSymbols, nil, []string{"A"}, DirectionNegative)
	rep := ComputeImpact(card, nil, snap, now)
	if rep.ObservedDirection != "unknown" || rep.ExpectedVsObserved != AlignmentNotAssessed {
		t.Errorf("empty snapshot: direction=%s alignment=%s", rep.ObservedDirection, rep.ExpectedVsObserved)
	}
	if rep.MarketReaction.Breadth.ActiveCount != 0 {
		t.Errorf("expected empty market reaction")
	}
}
