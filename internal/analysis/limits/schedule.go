// Package limits models the dynamic daily price fluctuation bands of the
// Tehran exchange and the censoring they impose on observed daily returns.
//
// Schedule (subject to official exchange notices; the pre-2026-12-22 phases
// are calibrated against TSETMC daily high/low clustering):
//   - stocks: ±3% until 2026-12-21 inclusive, then ±5% from 2026-12-22 (1 Dey 1405)
//   - leveraged funds: ±4% until 2026-11-06 inclusive, ±6% from 2026-11-07
//     through 2026-12-21, then ±8% from 2026-12-22 (1 Dey 1405)
//
// When a symbol closes (or trades) at its daily band, the observed return is
// censored: the true equilibrium return is only known to lie at or beyond the
// band. Ordinary mean/stdev of raw returns understate volatility and bias
// autocorrelation; this package classifies those observations and provides a
// Tobit (censored normal) maximum-likelihood estimate.
package limits

import (
	"strings"
	"time"
)

// Profile distinguishes instruments with different daily bands.
type Profile string

const (
	// ProfileStandard covers ordinary stocks and non-leveraged instruments.
	ProfileStandard Profile = "standard"
	// ProfileLeveraged covers leveraged funds.
	ProfileLeveraged Profile = "leveraged"
)

// Schedule dates (inclusive boundaries).
const (
	// BandScheduleDate is 1 Dey 1405 in the Gregorian calendar: stocks widen
	// from ±3% to ±5% and leveraged funds from ±6% to ±8% on this date.
	BandScheduleDate = "2026-12-22"
	// LeveragedWidenDate is the first session on which اهرم (the benchmark
	// leveraged fund) traded with a ±6% band instead of ±4%, as observed in
	// TSETMC daily high/low limits (2026-11-04 high was +4.00%; 2026-11-07 high
	// was +6.00%). Treat as empirical calibration pending an official circular.
	LeveragedWidenDate = "2026-11-07"

	StandardBandBefore = 0.03
	StandardBandAfter  = 0.05
	LeveragedBandEarly = 0.04
	LeveragedBandMid   = 0.06
	LeveragedBandAfter = 0.08
)

// DefaultTolerancePct is the percentage-point tolerance used when deciding
// whether a close is at the band. It absorbs Rial/tick rounding and exchange
// base-price adjustments (e.g. a 2.98% computed move at a ±3% band still
// counts as locked).
const DefaultTolerancePct = 0.20

// Phase describes one period of the band schedule.
type Phase struct {
	From         string  `json:"from"` // YYYY-MM-DD inclusive; empty = since listing
	To           string  `json:"to"`   // YYYY-MM-DD inclusive; empty = open ended
	StandardPct  float64 `json:"standard_pct"`
	LeveragedPct float64 `json:"leveraged_pct"`
	Basis        string  `json:"basis"`
}

// Schedule returns the documented daily band phases.
func Schedule() []Phase {
	return []Phase{
		{
			From:         "",
			To:           "2026-11-06",
			StandardPct:  StandardBandBefore,
			LeveragedPct: LeveragedBandEarly,
			Basis:        "stocks ±3%; leveraged funds ±4% (observed up to 2026-11-04)",
		},
		{
			From:         LeveragedWidenDate,
			To:           "2026-12-21",
			StandardPct:  StandardBandBefore,
			LeveragedPct: LeveragedBandMid,
			Basis:        "stocks ±3%; leveraged funds ±6% (observed from 2026-11-07; first session after 2026-11-04 was 2026-11-07)",
		},
		{
			From:         BandScheduleDate,
			To:           "",
			StandardPct:  StandardBandAfter,
			LeveragedPct: LeveragedBandAfter,
			Basis:        "from 1 Dey 1405 (2026-12-22): stocks ±5%, leveraged funds ±8%",
		},
	}
}

// NormalizeProfile maps free-form input onto a known profile. Unknown or empty
// values fall back to ProfileStandard so behavior is conservative.
func NormalizeProfile(p Profile) Profile {
	switch strings.ToLower(strings.TrimSpace(string(p))) {
	case string(ProfileLeveraged), "leveraged_fund", "leveraged-fund", "leveraged fund", "اهرمی", "صندوق_اهرمی":
		return ProfileLeveraged
	default:
		return ProfileStandard
	}
}

// BandPct returns the decimal daily band (0.03 = ±3%) for a Gregorian date in
// YYYY-MM-DD (an RFC3339 timestamp is also accepted; only the date part is
// used). Dates that cannot be parsed are treated as before the schedule changes
// (3% stocks / 4% leveraged) so callers never silently widen a band on bad input.
func BandPct(date string, profile Profile) float64 {
	t, ok := parseDate(date)
	if !ok {
		if NormalizeProfile(profile) == ProfileLeveraged {
			return LeveragedBandEarly
		}
		return StandardBandBefore
	}
	return BandPctAt(t, NormalizeProfile(profile))
}

// BandPctAt returns the decimal daily band for a calendar date; the date is
// read in the timestamp's own location (Tehran session dates stay on their
// local day rather than shifting to UTC).
func BandPctAt(t time.Time, profile Profile) float64 {
	g := t.Format("2006-01-02")
	if NormalizeProfile(profile) == ProfileLeveraged {
		switch {
		case g < LeveragedWidenDate:
			return LeveragedBandEarly
		case g < BandScheduleDate:
			return LeveragedBandMid
		default:
			return LeveragedBandAfter
		}
	}
	if g < BandScheduleDate {
		return StandardBandBefore
	}
	return StandardBandAfter
}

func parseDate(date string) (time.Time, bool) {
	s := strings.TrimSpace(date)
	if len(s) >= 10 {
		s = s[:10]
	}
	s = strings.ReplaceAll(s, "/", "-")
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
