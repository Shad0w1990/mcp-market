package events

import (
	"math"
	"strings"
	"time"
)

// Alignment labels compare an event card's expected direction with the
// direction actually observed in the session snapshot. Association only.
const (
	AlignmentConsistent  = "CONSISTENT"
	AlignmentOpposite    = "OPPOSITE"
	AlignmentMixed       = "MIXED"
	AlignmentNotAssessed = "NOT_ASSESSED"
)

// flatThresholdPct is the absolute move below which the observed direction is
// treated as flat/mixed. It is intentionally coarse and documented in notes.
const flatThresholdPct = 0.5

// SymbolReaction measures one affected symbol against its sector or market
// median PClosing change for the same session.
type SymbolReaction struct {
	Symbol                string  `json:"symbol"`
	InsCode               string  `json:"ins_code"`
	Sector                string  `json:"sector,omitempty"`
	ChangePct             float64 `json:"change_pct"`
	Benchmark             string  `json:"benchmark"`
	BenchmarkChangePct    float64 `json:"benchmark_change_pct"`
	AbnormalReturnPct     float64 `json:"abnormal_return_pct"`
	LastAtUpperLimit      bool    `json:"last_at_upper_limit"`
	LastAtLowerLimit      bool    `json:"last_at_lower_limit"`
	Volume                int64   `json:"volume"`
	ValueRial             float64 `json:"value_rial"`
	TurnoverShareOfMarket float64 `json:"turnover_share_pct"`
}

// EventImpactReport joins an event card with the measured market reaction.
type EventImpactReport struct {
	Event                  EventCard        `json:"event"`
	ComputedAt             time.Time        `json:"computed_at"`
	HoursSinceAnnouncement float64          `json:"hours_since_announcement"`
	MarketReaction         BreadthSnapshot  `json:"market_reaction"`
	EventSectors           []SectorSummary  `json:"event_sectors,omitempty"`
	MissingSectors         []string         `json:"missing_sectors,omitempty"`
	SymbolReactions        []SymbolReaction `json:"symbol_reactions,omitempty"`
	MissingSymbols         []string         `json:"missing_symbols,omitempty"`
	ObservedDirection      string           `json:"observed_direction"`
	ObservedMetric         string           `json:"observed_metric"`
	ObservedValuePct       float64          `json:"observed_value_pct"`
	ExpectedDirection      string           `json:"expected_direction"`
	ExpectedVsObserved     string           `json:"expected_vs_observed"`
	Notes                  []string         `json:"notes"`
}

func lookupSector(stats map[string]SectorSummary, name string) (SectorSummary, bool) {
	if stats == nil {
		return SectorSummary{}, false
	}
	key := strings.TrimSpace(name)
	if s, ok := stats[key]; ok {
		return s, true
	}
	for k, s := range stats {
		if strings.EqualFold(strings.TrimSpace(k), key) {
			return s, true
		}
	}
	return SectorSummary{}, false
}

func observedDirection(value float64) string {
	switch {
	case value >= flatThresholdPct:
		return DirectionPositive
	case value <= -flatThresholdPct:
		return DirectionNegative
	default:
		return DirectionMixed
	}
}

// ComputeImpact joins a recorded event card with a same-session breadth
// snapshot and the raw stock items behind it. It is strictly descriptive:
// abnormal returns are simple cross-sectional differences from the sector
// (or market) median PClosing change, and alignment only says whether the
// session moved in the direction the card expected. No causality is claimed.
func ComputeImpact(card EventCard, items []BreadthItem, snap BreadthSnapshot, now time.Time) EventImpactReport {
	rep := EventImpactReport{
		Event:             card,
		ComputedAt:        now.UTC(),
		MarketReaction:    snap,
		EventSectors:      []SectorSummary{},
		MissingSectors:    []string{},
		SymbolReactions:   []SymbolReaction{},
		MissingSymbols:    []string{},
		ExpectedDirection: card.ExpectedDirection,
		Notes:             []string{},
	}
	rep.HoursSinceAnnouncement = round2(now.Sub(card.AnnouncedAt).Hours())

	// Sector focus.
	for _, name := range card.Sectors {
		if s, ok := lookupSector(snap.SectorStats, name); ok {
			rep.EventSectors = append(rep.EventSectors, s)
		} else {
			rep.MissingSectors = append(rep.MissingSectors, name)
		}
	}

	// Symbol focus.
	if len(card.Symbols) > 0 {
		bySymbol := make(map[string]BreadthItem, len(items))
		byInsCode := make(map[string]BreadthItem, len(items))
		for _, it := range items {
			if (it.Class == ClassStock || it.Class == "") && it.Close > 0 && it.YesterdayClose > 0 {
				bySymbol[strings.TrimSpace(it.Symbol)] = it
				byInsCode[strings.TrimSpace(it.InsCode)] = it
			}
		}
		for _, token := range card.Symbols {
			key := strings.TrimSpace(token)
			it, ok := bySymbol[key]
			if !ok {
				it, ok = byInsCode[key]
			}
			if !ok {
				rep.MissingSymbols = append(rep.MissingSymbols, token)
				continue
			}
			change := (it.Close/it.YesterdayClose - 1) * 100
			benchmark := "market_median"
			benchmarkPct := snap.Breadth.MedianChangePct
			if _, ok := lookupSector(snap.SectorStats, it.Sector); ok {
				st, _ := lookupSector(snap.SectorStats, it.Sector)
				benchmark = "sector_median"
				benchmarkPct = st.MedianChangePct
			}
			traded := it.Volume > 0
			atUpper := traded && it.UpperLimit > 0 && it.Last > 0 && it.Last >= it.UpperLimit-0.5
			atLower := traded && it.LowerLimit > 0 && it.Last > 0 && it.Last <= it.LowerLimit+0.5
			if atUpper && atLower {
				atLower = false
			}
			share := 0.0
			if snap.Breadth.EquityTurnoverRial > 0 {
				share = it.Value / snap.Breadth.EquityTurnoverRial * 100
			}
			rep.SymbolReactions = append(rep.SymbolReactions, SymbolReaction{
				Symbol:                it.Symbol,
				InsCode:               it.InsCode,
				Sector:                it.Sector,
				ChangePct:             round2(change),
				Benchmark:             benchmark,
				BenchmarkChangePct:    round2(benchmarkPct),
				AbnormalReturnPct:     round2(change - benchmarkPct),
				LastAtUpperLimit:      atUpper,
				LastAtLowerLimit:      atLower,
				Volume:                it.Volume,
				ValueRial:             math.Round(it.Value),
				TurnoverShareOfMarket: round2(share),
			})
		}
	}

	// Observed direction depends on the card scope.
	switch card.Scope {
	case ScopeMarket:
		rep.ObservedMetric = "market_median_change_pct"
		rep.ObservedValuePct = snap.Breadth.MedianChangePct
	case ScopeSector:
		if len(rep.EventSectors) > 0 {
			var sum float64
			for _, s := range rep.EventSectors {
				sum += s.MedianChangePct
			}
			rep.ObservedMetric = "event_sectors_mean_median_change_pct"
			rep.ObservedValuePct = round2(sum / float64(len(rep.EventSectors)))
		} else {
			rep.ObservedMetric = "market_median_change_pct_fallback"
			rep.ObservedValuePct = snap.Breadth.MedianChangePct
			rep.Notes = append(rep.Notes, "None of the card's sectors had enough active stocks for a sector median; market median was used instead.")
		}
	case ScopeSymbols:
		if len(rep.SymbolReactions) > 0 {
			var sum float64
			for _, s := range rep.SymbolReactions {
				sum += s.AbnormalReturnPct
			}
			rep.ObservedMetric = "symbols_mean_abnormal_return_pct"
			rep.ObservedValuePct = round2(sum / float64(len(rep.SymbolReactions)))
		} else {
			rep.ObservedMetric = "market_median_change_pct_fallback"
			rep.ObservedValuePct = snap.Breadth.MedianChangePct
			rep.Notes = append(rep.Notes, "None of the card's symbols were found in the active stock snapshot; market median was used instead.")
		}
	}
	if snap.Breadth.ActiveCount == 0 {
		rep.ObservedMetric = "unavailable"
		rep.ObservedValuePct = 0
		rep.ObservedDirection = "unknown"
		rep.ExpectedVsObserved = AlignmentNotAssessed
	} else {
		rep.ObservedDirection = observedDirection(rep.ObservedValuePct)
		switch card.ExpectedDirection {
		case DirectionUnknown:
			rep.ExpectedVsObserved = AlignmentNotAssessed
		case DirectionMixed:
			rep.ExpectedVsObserved = AlignmentMixed
		default:
			switch {
			case rep.ObservedDirection == DirectionMixed:
				rep.ExpectedVsObserved = AlignmentMixed
			case card.ExpectedDirection == rep.ObservedDirection:
				rep.ExpectedVsObserved = AlignmentConsistent
			default:
				rep.ExpectedVsObserved = AlignmentOpposite
			}
		}
	}

	rep.Notes = append(rep.Notes,
		"Event fields (title, source, verification, expected direction) are recorded by the user or agent and are not independently verified by this tool.",
		"Observed reaction uses PClosing versus previous PClosing from the TSETMC market watch; abnormal return is the symbol's change minus its sector median change (or market median when the sector has fewer than 3 active stocks).",
		"Observed direction treats absolute moves below 0.5 percent as flat/mixed; alignment describes association in this snapshot only and does not establish that the event caused the move.",
	)
	return rep
}
