package events

import (
	"fmt"
	"strings"
	"time"
)

// Systemic risk level labels (descriptive preflight gate, not trading advice).
const (
	RiskLow      = "LOW"
	RiskModerate = "MODERATE"
	RiskElevated = "ELEVATED"
	RiskHigh     = "HIGH"
	RiskCritical = "CRITICAL"
)

// MacroAxisInput carries one macro indicator into the systemic risk gate
// without creating a package cycle between events and macro.
type MacroAxisInput struct {
	ID         string
	Name       string
	Value      float64
	ChangePct  float64
	Unit       string
	DataStatus string // "live", "stale", or "unavailable"
	Source     string
}

// SystemicRiskInput aggregates all available preflight signals.
type SystemicRiskInput struct {
	Now            time.Time
	Events         []EventCard
	EventLookback  time.Duration
	Breadth        *BreadthSnapshot
	ATH            *ATHReport
	MacroAxes      []MacroAxisInput
	FreeToNimaPct  *float64
}

// SystemicAxisReport documents the status and observation for one risk axis.
type SystemicAxisReport struct {
	Axis       string   `json:"axis"`
	Status     string   `json:"status"` // "observed", "stale", "unavailable"
	Level      string   `json:"level"`  // "LOW", "MODERATE", "ELEVATED", "HIGH", "UNKNOWN"
	Score      float64  `json:"score"`  // 0..100 descriptive contribution
	Summary    string   `json:"summary"`
	SourceNote string   `json:"source_note,omitempty"`
}

// SystemicRiskReport is the descriptive preflight gate output run before stock analysis.
type SystemicRiskReport struct {
	GeneratedAt       time.Time            `json:"generated_at"`
	RiskScore         float64              `json:"risk_score"` // 0..100 average across observed axes
	RiskLevel         string               `json:"risk_level"`
	HighRiskFlag      bool                 `json:"high_risk_flag"` // true when ELEVATED, HIGH, or CRITICAL
	Axes              []SystemicAxisReport `json:"axes"`
	ActiveEvents      []EventCard          `json:"active_events"`
	UnverifiedEvents  []EventCard          `json:"unverified_events"`
	DataGaps          []string             `json:"data_gaps"`
	PreflightNote     string               `json:"preflight_note"`
	StatutoryNote     string               `json:"statutory_note"`
}

// AssessSystemicRisk combines geopolitical/policy event cards, macro axes
// (with explicit freshness checks), index ATH proximity, and market breadth
// selling pressure into a single descriptive preflight report.
// Reported-only (unverified) events never escalate the risk score on their own,
// and stale/offline macro baselines are flagged in DataGaps rather than scored.
func AssessSystemicRisk(in SystemicRiskInput) SystemicRiskReport {
	now := in.Now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	lookback := in.EventLookback
	if lookback <= 0 {
		lookback = 7 * 24 * time.Hour
	}
	cutoff := now.Add(-lookback)

	var (
		axes             []SystemicAxisReport
		dataGaps         []string
		activeEvents     []EventCard
		unverifiedEvents []EventCard
		geoVerified      int
		policyVerified   int
		observedSum      float64
		observedCount    int
	)

	addObserved := func(ax SystemicAxisReport) {
		axes = append(axes, ax)
		if ax.Status == "observed" {
			observedSum += ax.Score
			observedCount++
		}
	}

	// 1. Events: geopolitical and fiscal/budget/FX/rate policy
	for _, ev := range in.Events {
		if ev.AnnouncedAt.Before(cutoff) {
			continue
		}
		if ev.Verification == VerificationReported {
			unverifiedEvents = append(unverifiedEvents, ev)
			continue
		}
		activeEvents = append(activeEvents, ev)
		switch ev.Category {
		case CatGeopoliticalStress:
			geoVerified++
		case CatFiscalBudgetPolicy, CatFXPolicy, CatInterestRateShift, CatEnergyRationing:
			policyVerified++
		}
	}
	if activeEvents == nil {
		activeEvents = []EventCard{}
	}
	if unverifiedEvents == nil {
		unverifiedEvents = []EventCard{}
	}

	geoScore := 15.0
	if geoVerified > 0 {
		geoScore = 65.0 + float64(minInt(geoVerified-1, 2))*15.0
	}
	geoNote := fmt.Sprintf("%d corroborated/official geopolitical event(s) in lookback window", geoVerified)
	if len(unverifiedEvents) > 0 {
		geoNote += fmt.Sprintf("; %d reported-only unverified event(s) excluded from score", len(unverifiedEvents))
	}
	addObserved(SystemicAxisReport{
		Axis:       "geopolitical_stress",
		Status:     "observed",
		Level:      scoreToRiskLevel(geoScore),
		Score:      geoScore,
		Summary:    geoNote,
		SourceNote: "local_event_store",
	})

	polScore := 20.0
	if policyVerified > 0 {
		polScore = 55.0 + float64(minInt(policyVerified-1, 2))*15.0
	}
	addObserved(SystemicAxisReport{
		Axis:       "fiscal_and_policy",
		Status:     "observed",
		Level:      scoreToRiskLevel(polScore),
		Score:      polScore,
		Summary:    fmt.Sprintf("%d corroborated/official policy/budget/FX/rate event(s) in lookback window", policyVerified),
		SourceNote: "local_event_store",
	})

	// 2. Macro axes: inflation, interest rate, FX (strictly refuse stale baselines in score)
	macroByID := make(map[string]MacroAxisInput, len(in.MacroAxes))
	for _, m := range in.MacroAxes {
		macroByID[strings.ToUpper(strings.TrimSpace(m.ID))] = m
	}

	evalMacroAxis := func(axisName, id string, scorer func(MacroAxisInput) (float64, string)) {
		m, ok := macroByID[id]
		if !ok || m.DataStatus == "unavailable" {
			dataGaps = append(dataGaps, id+" is unavailable")
			addObserved(SystemicAxisReport{
				Axis:    axisName,
				Status:  "unavailable",
				Level:   "UNKNOWN",
				Summary: id + " is unavailable; excluded from systemic score.",
			})
			return
		}
		if m.DataStatus != "live" && m.DataStatus != "manual" {
			dataGaps = append(dataGaps, id+" is stale/offline_baseline ("+m.Source+")")
			addObserved(SystemicAxisReport{
				Axis:       axisName,
				Status:     "stale",
				Level:      "UNKNOWN",
				Summary:    fmt.Sprintf("%s uses non-live baseline (%.2f %s); excluded from systemic score.", id, m.Value, m.Unit),
				SourceNote: m.Source,
			})
			return
		}
		sc, msg := scorer(m)
		srcNote := m.Source
		if m.DataStatus == "manual" {
			msg += " [manual override]"
			srcNote += " (manual)"
		}
		addObserved(SystemicAxisReport{
			Axis:       axisName,
			Status:     "observed",
			Level:      scoreToRiskLevel(sc),
			Score:      round2(sc),
			Summary:    msg,
			SourceNote: srcNote,
		})
	}

	evalMacroAxis("inflation_cpi", "INFLATION_CPI", func(m MacroAxisInput) (float64, string) {
		// Annualized CPI is a slow macro background indicator.
		sc := 25.0
		switch {
		case m.Value >= 40:
			sc = 80
		case m.Value >= 30:
			sc = 60
		case m.Value >= 20:
			sc = 40
		}
		return sc, fmt.Sprintf("Annual CPI %.2f%% (lagged macro indicator)", m.Value)
	})

	evalMacroAxis("interest_rate", "INTERBANK_RATE", func(m MacroAxisInput) (float64, string) {
		sc := 25.0
		switch {
		case m.Value >= 25:
			sc = 75
		case m.Value >= 22:
			sc = 55
		case m.Value >= 18:
			sc = 40
		}
		return sc, fmt.Sprintf("Interbank rate %.2f%% annual", m.Value)
	})

	evalMacroAxis("fx_usd_free", "USD_FREE", func(m MacroAxisInput) (float64, string) {
		absChg := m.ChangePct
		if absChg < 0 {
			absChg = -absChg
		}
		sc := 20.0
		switch {
		case absChg >= 3.0:
			sc = 80
		case absChg >= 1.5:
			sc = 55
		case absChg >= 0.7:
			sc = 35
		}
		msg := fmt.Sprintf("USD_FREE %.0f %s (daily move %.2f%%)", m.Value, m.Unit, m.ChangePct)
		if in.FreeToNimaPct != nil {
			msg += fmt.Sprintf("; USD_FREE vs USD_NIMA spread %.2f%%", *in.FreeToNimaPct)
			if *in.FreeToNimaPct >= 25 && sc < 55 {
				sc = 55
			}
		}
		return sc, msg
	})

	// 3. Index proximity to ATH
	if in.ATH == nil {
		dataGaps = append(dataGaps, "index_ath_history is unavailable")
		addObserved(SystemicAxisReport{
			Axis:    "index_ath_proximity",
			Status:  "unavailable",
			Level:   "UNKNOWN",
			Summary: "Index history unavailable; ATH distance excluded from systemic score.",
		})
	} else {
		sc := 20.0
		if in.ATH.NearATHAlert {
			sc = 55.0
			if in.ATH.Divergence20DPctPts != nil && *in.ATH.Divergence20DPctPts > 3.0 {
				sc = 70.0
			}
		} else if in.ATH.DrawdownFromATHPct <= -15.0 {
			sc = 60.0
		}
		msg := fmt.Sprintf("Drawdown from nominal ATH: %.2f%% (near_ath_alert=%t)", in.ATH.DrawdownFromATHPct, in.ATH.NearATHAlert)
		if in.ATH.USDAdjustedStatus == "computed" && in.ATH.USDAdjustedDrawdown != nil {
			msg += fmt.Sprintf("; USD-adjusted drawdown: %.2f%%", *in.ATH.USDAdjustedDrawdown)
		} else {
			dataGaps = append(dataGaps, "usd_adjusted_ath is unavailable (missing overlapping live USD history)")
		}
		addObserved(SystemicAxisReport{
			Axis:       "index_ath_proximity",
			Status:     "observed",
			Level:      scoreToRiskLevel(sc),
			Score:      round2(sc),
			Summary:    msg,
			SourceNote: "tsetmc.com/GetIndexB2History",
		})
	}

	// 4. Market breadth & selling pressure
	if in.Breadth == nil {
		dataGaps = append(dataGaps, "market_breadth is unavailable")
		addObserved(SystemicAxisReport{
			Axis:    "market_breadth_pressure",
			Status:  "unavailable",
			Level:   "UNKNOWN",
			Summary: "TSETMC market watch unavailable; session selling pressure excluded.",
		})
	} else {
		sc := in.Breadth.SellingPressure
		msg := fmt.Sprintf("Selling pressure %.1f/100 (%s); %.1f%% closed at lower limit, %.1f%% at upper limit",
			sc, in.Breadth.PressureLabel, in.Breadth.Breadth.LowerLimitPct, in.Breadth.Breadth.UpperLimitPct)
		addObserved(SystemicAxisReport{
			Axis:       "market_breadth_pressure",
			Status:     "observed",
			Level:      scoreToRiskLevel(sc),
			Score:      round2(sc),
			Summary:    msg,
			SourceNote: "tsetmc.com/GetMarketWatch",
		})
	}

	overallScore := 0.0
	if observedCount > 0 {
		overallScore = round2(observedSum / float64(observedCount))
	}
	level := scoreToRiskLevel(overallScore)
	if observedCount == 0 {
		level = "UNKNOWN"
	}
	highRisk := level == RiskElevated || level == RiskHigh || level == RiskCritical

	note := "Systemic risk is contained across observed axes; proceed with standard single-symbol analysis while noting any data_gaps."
	if highRisk {
		note = "Elevated systemic risk detected: present this descriptive risk report first (including unverified events and data_gaps) before proceeding to technical, fundamental, or ranking analysis."
	}

	if dataGaps == nil {
		dataGaps = []string{}
	}

	return SystemicRiskReport{
		GeneratedAt:      now,
		RiskScore:        overallScore,
		RiskLevel:        level,
		HighRiskFlag:     highRisk,
		Axes:             axes,
		ActiveEvents:     activeEvents,
		UnverifiedEvents: unverifiedEvents,
		DataGaps:         dataGaps,
		PreflightNote:    note,
		StatutoryNote:    "Descriptive preflight risk context only; raw technical/fundamental indicators remain unaltered and no trading signals or advice are produced.",
	}
}

func scoreToRiskLevel(score float64) string {
	switch {
	case score >= 80:
		return RiskCritical
	case score >= 65:
		return RiskHigh
	case score >= 45:
		return RiskElevated
	case score >= 25:
		return RiskModerate
	default:
		return RiskLow
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
