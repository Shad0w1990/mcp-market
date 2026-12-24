package adjust

import (
	"math"
	"sort"
)

// Bar is one trading session in Rials and shares, decoupled from any provider.
type Bar struct {
	Date           string
	Open           float64
	High           float64
	Low            float64
	Close          float64
	LastTrade      float64
	YesterdayPrice float64
	Volume         int64
	Value          float64
}

// AppliedAction records what one corporate action did to the series.
type AppliedAction struct {
	CorporateAction
	PreActionClose         float64 `json:"pre_action_close_rial"`
	TheoreticalExPrice     float64 `json:"theoretical_ex_price_rial"`
	AdjustmentFactor       float64 `json:"adjustment_factor"`
	VolumeMultiplier       float64 `json:"volume_multiplier"`
	BarsAffected           int     `json:"bars_affected"`
	ExDateCloseRial        float64 `json:"ex_date_close_rial,omitempty"`
	ExDateVsTheoreticalPct float64 `json:"ex_date_vs_theoretical_pct,omitempty"`
}

// SkippedAction explains why a recorded action could not be applied.
type SkippedAction struct {
	Action CorporateAction `json:"action"`
	Reason string          `json:"reason"`
}

// GapFlag is a close-to-close move that exceeds the assumed band after
// recorded adjustments were applied.
type GapFlag struct {
	Date      string  `json:"date"`
	PrevClose float64 `json:"prev_close_rial"`
	Close     float64 `json:"close_rial"`
	ChangePct float64 `json:"change_pct"`
}

// ResultSummary is the audit trail returned alongside adjusted bars.
type ResultSummary struct {
	AppliedActions  []AppliedAction `json:"applied_actions"`
	SkippedActions  []SkippedAction `json:"skipped_actions,omitempty"`
	UnexplainedGaps []GapFlag       `json:"unexplained_gaps"`
	GapThresholdPct float64         `json:"gap_threshold_pct"`
	Note            string          `json:"note"`
}

// AdjustmentResult carries the back-adjusted series and its audit trail.
type AdjustmentResult struct {
	Bars    []Bar
	Summary ResultSummary
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// DetectGaps flags days whose close-to-close change exceeds thresholdPct on
// the given (already adjusted) series. Gaps may reflect an unrecorded
// corporate action, a resumption after suspension, or a data anomaly.
func DetectGaps(bars []Bar, thresholdPct float64) []GapFlag {
	gaps := []GapFlag{}
	if thresholdPct <= 0 {
		thresholdPct = DefaultGapThresholdPct
	}
	for i := 1; i < len(bars); i++ {
		prev := bars[i-1].Close
		cur := bars[i].Close
		if prev <= 0 || cur <= 0 {
			continue
		}
		change := (cur/prev - 1) * 100
		if math.Abs(change) > thresholdPct {
			gaps = append(gaps, GapFlag{
				Date:      bars[i].Date,
				PrevClose: round2(prev),
				Close:     round2(cur),
				ChangePct: round2(change),
			})
		}
	}
	return gaps
}

// Apply back-adjusts bars for the given corporate actions.
//
// Conventions:
//   - ExDate is the first session trading on the adjusted basis; bars strictly
//     before it are scaled by the adjustment factor m, bars on or after it are
//     left untouched.
//   - m = (P - DPS + r*S) / (P * (1 + r)) where P is the raw close of the last
//     bar before the ex-date, r = IncreasePct/100, S = SubscriptionPriceRial,
//     and DPS = CashDividendRial. This makes the ex-date theoretical price
//     P*m continuous with the adjusted history.
//   - Open, high, low, close, and last trade are multiplied by m; volume is
//     divided by m so traded value is preserved.
//   - After scaling, each bar's YesterdayPrice is reset to the adjusted close
//     of the previous bar, so the reported previous close matches the series.
//   - Actions whose ex-date lies outside the loaded window are reported as
//     skipped, never guessed. Anything left unexplained shows up as a gap.
func Apply(bars []Bar, actions []CorporateAction, gapThresholdPct float64) AdjustmentResult {
	if gapThresholdPct <= 0 {
		gapThresholdPct = DefaultGapThresholdPct
	}
	res := AdjustmentResult{
		Bars: append([]Bar(nil), bars...),
		Summary: ResultSummary{
			AppliedActions:  []AppliedAction{},
			SkippedActions:  []SkippedAction{},
			UnexplainedGaps: []GapFlag{},
			GapThresholdPct: gapThresholdPct,
		},
	}
	sort.SliceStable(res.Bars, func(i, j int) bool { return res.Bars[i].Date < res.Bars[j].Date })
	if len(res.Bars) == 0 {
		res.Summary.Note = "No bars supplied; nothing to adjust."
		return res
	}

	raw := append([]Bar(nil), res.Bars...)
	acts := append([]CorporateAction(nil), actions...)
	sort.SliceStable(acts, func(i, j int) bool {
		if acts[i].ExDate != acts[j].ExDate {
			return acts[i].ExDate < acts[j].ExDate
		}
		return acts[i].ID < acts[j].ID
	})

	type factorAt struct {
		idx    int
		factor float64
	}
	var factors []factorAt
	firstDate := raw[0].Date
	lastDate := raw[len(raw)-1].Date

	for _, a := range acts {
		if a.ExDate <= firstDate {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "ex_date is at or before the first loaded bar; no earlier bar in this window needs adjustment (load more history if you need older prices adjusted)",
			})
			continue
		}
		if a.ExDate > lastDate {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "ex_date is after the last loaded bar; the action is not effective in this window yet",
			})
			continue
		}
		idx := sort.Search(len(raw), func(i int) bool { return raw[i].Date >= a.ExDate })
		if idx <= 0 || idx >= len(raw) {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "no trading bar immediately before the ex-date inside the loaded window",
			})
			continue
		}
		pre := raw[idx-1].Close
		if pre <= 0 || math.IsNaN(pre) || math.IsInf(pre, 0) {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "pre-action close is missing or non-positive",
			})
			continue
		}
		r := a.IncreasePct / 100
		num := pre - a.CashDividendRial + r*a.SubscriptionPriceRial
		den := pre * (1 + r)
		if den <= 0 {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "invalid increase percentage",
			})
			continue
		}
		m := num / den
		if m <= 0 || math.IsNaN(m) || math.IsInf(m, 0) {
			res.Summary.SkippedActions = append(res.Summary.SkippedActions, SkippedAction{
				Action: a,
				Reason: "dividend or subscription terms imply a non-positive price; check the recorded amounts",
			})
			continue
		}
		theoretical := pre * m
		exClose := raw[idx].Close
		applied := AppliedAction{
			CorporateAction:        a,
			PreActionClose:         round2(pre),
			TheoreticalExPrice:     round2(theoretical),
			AdjustmentFactor:       m,
			VolumeMultiplier:       1 / m,
			BarsAffected:           idx,
			ExDateCloseRial:        round2(exClose),
			ExDateVsTheoreticalPct: round2((exClose/theoretical - 1) * 100),
		}
		res.Summary.AppliedActions = append(res.Summary.AppliedActions, applied)
		factors = append(factors, factorAt{idx: idx, factor: m})
	}

	for j := range res.Bars {
		mult := 1.0
		for _, f := range factors {
			if j < f.idx {
				mult *= f.factor
			}
		}
		if mult == 1.0 {
			continue
		}
		b := &res.Bars[j]
		b.Open *= mult
		b.High *= mult
		b.Low *= mult
		b.Close *= mult
		b.LastTrade *= mult
		b.Volume = int64(math.Round(float64(b.Volume) / mult))
	}
	for j := 1; j < len(res.Bars); j++ {
		res.Bars[j].YesterdayPrice = res.Bars[j-1].Close
	}

	res.Summary.UnexplainedGaps = DetectGaps(res.Bars, gapThresholdPct)
	res.Summary.Note = "Prices strictly before each ex-date are scaled by the theoretical ex-price factor (P - DPS + r*S) / (P * (1 + r)); volume is divided by the same factor so traded value is preserved. Bars on or after the ex-date are unchanged. Ex-date close versus theoretical is diagnostic only. Remaining gaps may be unrecorded corporate actions, resumption after suspension, or data anomalies."
	return res
}
