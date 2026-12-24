package limits

import "math"

// Censoring status labels for one daily return observation.
const (
	StatusObserved      = "observed"
	StatusUpperCensored = "upper_censored"
	StatusLowerCensored = "lower_censored"
	// StatusBeyondUpperBand / StatusBeyondLowerBand mark a move larger than the
	// scheduled band by more than the tolerance. That cannot be an ordinary
	// limit-locked session; it is usually an unadjusted corporate action, a
	// base-price reset or a data anomaly, so the full observed return is kept.
	StatusBeyondUpperBand = "beyond_upper_band"
	StatusBeyondLowerBand = "beyond_lower_band"
	StatusInvalid         = "invalid"
)

// Observation is one daily close-to-close return in percent together with the
// daily band that applied on that date and its censoring status.
//
// LowerPct and UpperPct are the censoring thresholds in percent: an
// upper-censored observation only tells us the true return was >= UpperPct; a
// lower-censored one only that it was <= LowerPct.
type Observation struct {
	Date      string  `json:"date,omitempty"`
	ReturnPct float64 `json:"return_pct"`
	LowerPct  float64 `json:"lower_pct"`
	UpperPct  float64 `json:"upper_pct"`
	BandPct   float64 `json:"band"` // decimal, e.g. 0.03
	Status    string  `json:"status"`
}

// Valid reports whether the observation carries usable prices.
func (o Observation) Valid() bool { return o.Status != StatusInvalid && o.Status != "" }

// ClassifyReturn compares a close-to-close return with the dynamic band for
// the date. A move within tolerancePct percentage points of the band counts as
// censored (the close was pinned at the limit). A move beyond band+tolerance
// is flagged as beyond-band (corporate action / base-price reset / data
// anomaly) and kept at its full observed magnitude.
func ClassifyReturn(date string, prevClose, close float64, profile Profile, tolerancePct float64) Observation {
	band := BandPct(date, profile)
	obs := Observation{
		Date:     date,
		BandPct:  band,
		LowerPct: -band * 100,
		UpperPct: band * 100,
		Status:   StatusInvalid,
	}
	if !positiveFinite(prevClose) || !positiveFinite(close) {
		return obs
	}
	if tolerancePct <= 0 {
		tolerancePct = DefaultTolerancePct
	}
	ret := (close/prevClose - 1) * 100
	obs.ReturnPct = ret
	switch {
	case ret >= obs.UpperPct-tolerancePct && ret <= obs.UpperPct+tolerancePct:
		obs.Status = StatusUpperCensored
	case ret <= obs.LowerPct+tolerancePct && ret >= obs.LowerPct-tolerancePct:
		obs.Status = StatusLowerCensored
	case ret > obs.UpperPct+tolerancePct:
		obs.Status = StatusBeyondUpperBand
	case ret < obs.LowerPct-tolerancePct:
		obs.Status = StatusBeyondLowerBand
	default:
		obs.Status = StatusObserved
	}
	return obs
}

// ClassifyWithLimits uses explicit exchange limit prices when both are
// positive and bracket prevClose; otherwise it falls back to the scheduled
// band for the date. This lets backtests honor tick-rounded or base-price
// adjusted limits supplied with a bar.
func ClassifyWithLimits(date string, prevClose, close, upperLimit, lowerLimit float64, profile Profile, tolerancePct float64) Observation {
	if tolerancePct <= 0 {
		tolerancePct = DefaultTolerancePct
	}
	if !positiveFinite(prevClose) || !positiveFinite(close) {
		obs := ClassifyReturn(date, prevClose, close, profile, tolerancePct)
		return obs
	}
	if positiveFinite(upperLimit) && positiveFinite(lowerLimit) && upperLimit > prevClose && lowerLimit < prevClose {
		band := BandPct(date, profile)
		obs := Observation{
			Date:      date,
			BandPct:   band,
			ReturnPct: (close/prevClose - 1) * 100,
			UpperPct:  (upperLimit/prevClose - 1) * 100,
			LowerPct:  (lowerLimit/prevClose - 1) * 100,
			Status:    StatusObserved,
		}
		priceTol := math.Max(0.01, prevClose*tolerancePct/100)
		switch {
		case close >= upperLimit-priceTol:
			obs.Status = StatusUpperCensored
		case close <= lowerLimit+priceTol:
			obs.Status = StatusLowerCensored
		}
		return obs
	}
	return ClassifyReturn(date, prevClose, close, profile, tolerancePct)
}

func positiveFinite(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
