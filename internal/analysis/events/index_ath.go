package events

import (
	"math"
)

// IndexPoint is one daily observation of a market index, decoupled from providers.
type IndexPoint struct {
	DateGregorian string
	DateShamsi    string
	Close         float64
	High          float64
}

// ATHReport summarizes nominal and optional USD-adjusted all-time-high proximity
// plus divergence against the equal-weighted index.
type ATHReport struct {
	CurrentValue          float64  `json:"current_value"`
	CurrentDate           string   `json:"current_date"`
	CurrentDateShamsi     string   `json:"current_date_shamsi,omitempty"`
	Samples               int      `json:"samples"`
	NominalATH            float64  `json:"nominal_ath"`
	NominalATHDate        string   `json:"nominal_ath_date"`
	NominalATHDateShamsi  string   `json:"nominal_ath_date_shamsi,omitempty"`
	DrawdownFromATHPct    float64  `json:"drawdown_from_ath_pct"`
	NearATHAlert          bool     `json:"near_ath_alert"`
	NearATHThresholdPct   float64  `json:"near_ath_threshold_pct"`
	USDAdjustedStatus     string   `json:"usd_adjusted_status"` // "computed" or "unavailable"
	USDAdjustedCurrent    *float64 `json:"usd_adjusted_current,omitempty"`
	USDAdjustedATH        *float64 `json:"usd_adjusted_ath,omitempty"`
	USDAdjustedATHDate    string   `json:"usd_adjusted_ath_date,omitempty"`
	USDAdjustedDrawdown   *float64 `json:"usd_adjusted_drawdown_pct,omitempty"`
	USDOverlapSamples     int      `json:"usd_overlap_samples,omitempty"`
	Overall20DReturnPct   *float64 `json:"overall_20d_return_pct,omitempty"`
	EqualWeight20DRetPct  *float64 `json:"equal_weight_20d_return_pct,omitempty"`
	Divergence20DPctPts   *float64 `json:"divergence_20d_pct_pts,omitempty"`
	Overall60DReturnPct   *float64 `json:"overall_60d_return_pct,omitempty"`
	EqualWeight60DRetPct  *float64 `json:"equal_weight_60d_return_pct,omitempty"`
	Divergence60DPctPts   *float64 `json:"divergence_60d_pct_pts,omitempty"`
	DescriptiveNote       string   `json:"descriptive_note,omitempty"`
}

// ComputeATHReport evaluates nominal ATH proximity, optional USD-adjusted ATH
// over overlapping dates (usdByDate maps YYYY-MM-DD -> IRR per USD), and
// 20/60-session divergence versus equal-weighted index history.
// Inputs are expected ascending by date.
func ComputeATHReport(overall []IndexPoint, equalWeighted []IndexPoint, usdByDate map[string]float64, nearThresholdPct float64) *ATHReport {
	if len(overall) == 0 {
		return nil
	}
	if nearThresholdPct <= 0 {
		nearThresholdPct = 5.0
	}

	last := overall[len(overall)-1]
	athVal := 0.0
	athDate := ""
	athShamsi := ""
	for _, p := range overall {
		peak := p.High
		if peak <= 0 {
			peak = p.Close
		}
		if peak > athVal {
			athVal = peak
			athDate = p.DateGregorian
			athShamsi = p.DateShamsi
		}
	}

	dd := 0.0
	if athVal > 0 {
		dd = round2(((last.Close - athVal) / athVal) * 100.0)
	}
	nearATH := athVal > 0 && math.Abs(dd) <= nearThresholdPct && last.Close <= athVal*1.0001 || (athVal > 0 && last.Close >= athVal)

	rep := &ATHReport{
		CurrentValue:         round2(last.Close),
		CurrentDate:          last.DateGregorian,
		CurrentDateShamsi:    last.DateShamsi,
		Samples:              len(overall),
		NominalATH:           round2(athVal),
		NominalATHDate:       athDate,
		NominalATHDateShamsi: athShamsi,
		DrawdownFromATHPct:   dd,
		NearATHAlert:         nearATH,
		NearATHThresholdPct:  nearThresholdPct,
		USDAdjustedStatus:    "unavailable",
	}

	if len(usdByDate) > 0 {
		var curUSD, athUSD float64
		var athUSDDate string
		overlap := 0
		for _, p := range overall {
			fx, ok := usdByDate[p.DateGregorian]
			if !ok || fx <= 0 || p.Close <= 0 {
				continue
			}
			valUSD := p.Close / fx
			overlap++
			curUSD = valUSD
			if valUSD > athUSD {
				athUSD = valUSD
				athUSDDate = p.DateGregorian
			}
		}
		if overlap >= 2 && athUSD > 0 && curUSD > 0 {
			c := round2(curUSD)
			a := round2(athUSD)
			d := round2(((curUSD - athUSD) / athUSD) * 100.0)
			rep.USDAdjustedStatus = "computed"
			rep.USDAdjustedCurrent = &c
			rep.USDAdjustedATH = &a
			rep.USDAdjustedATHDate = athUSDDate
			rep.USDAdjustedDrawdown = &d
			rep.USDOverlapSamples = overlap
		}
	}

	if r20, ok := trailingReturn(overall, 20); ok {
		rep.Overall20DReturnPct = &r20
		if ew20, okEW := trailingReturn(equalWeighted, 20); okEW {
			rep.EqualWeight20DRetPct = &ew20
			div := round2(r20 - ew20)
			rep.Divergence20DPctPts = &div
		}
	}
	if r60, ok := trailingReturn(overall, 60); ok {
		rep.Overall60DReturnPct = &r60
		if ew60, okEW := trailingReturn(equalWeighted, 60); okEW {
			rep.EqualWeight60DRetPct = &ew60
			div := round2(r60 - ew60)
			rep.Divergence60DPctPts = &div
		}
	}

	switch {
	case nearATH && rep.Divergence20DPctPts != nil && *rep.Divergence20DPctPts > 3.0:
		rep.DescriptiveNote = "Index is near its nominal ATH while large-caps outperformed equal-weight over 20 sessions (narrow breadth alert, descriptive only)."
	case nearATH:
		rep.DescriptiveNote = "Index is within the configured proximity threshold of its nominal ATH (descriptive alert only)."
	default:
		rep.DescriptiveNote = "Index is below its nominal ATH proximity zone (descriptive only)."
	}
	return rep
}

func trailingReturn(series []IndexPoint, lookback int) (float64, bool) {
	if lookback <= 0 || len(series) <= lookback {
		return 0, false
	}
	prev := series[len(series)-1-lookback].Close
	curr := series[len(series)-1].Close
	if prev <= 0 || curr <= 0 {
		return 0, false
	}
	return round2(((curr - prev) / prev) * 100.0), true
}
