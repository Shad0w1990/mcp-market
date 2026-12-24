package limits

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

func almost(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (±%v)", name, got, want, tol)
	}
}

func TestSchedule_BandPct(t *testing.T) {
	cases := []struct {
		date    string
		profile Profile
		want    float64
	}{
		{"2025-01-01", ProfileStandard, 0.03},
		{"2026-12-21", ProfileStandard, 0.03},
		{"2026-12-22", ProfileStandard, 0.05},
		{"2027-01-15", ProfileStandard, 0.05},
		{"2025-01-01", ProfileLeveraged, 0.04},
		{"2026-11-04", ProfileLeveraged, 0.04},
		{"2026-11-06", ProfileLeveraged, 0.04},
		{"2026-11-07", ProfileLeveraged, 0.06},
		{"2026-12-21", ProfileLeveraged, 0.06},
		{"2026-12-22", ProfileLeveraged, 0.08},
		{"2026-12-22T10:00:00+03:30", ProfileLeveraged, 0.08},
		{"2026-12-21T23:59:59Z", ProfileStandard, 0.03},
		{"", ProfileStandard, 0.03},
		{"not-a-date", ProfileStandard, 0.03},
		{"not-a-date", ProfileLeveraged, 0.04},
		{"2026/12/22", ProfileStandard, 0.05},
	}
	for _, tc := range cases {
		if got := BandPct(tc.date, tc.profile); got != tc.want {
			t.Errorf("BandPct(%q, %s) = %v, want %v", tc.date, tc.profile, got, tc.want)
		}
	}
	// UTC instant on the effective date uses the new band.
	tehran := time.FixedZone("IRST", 3*3600+30*60)
	if got := BandPctAt(time.Date(2026, 12, 22, 1, 0, 0, 0, tehran), ProfileLeveraged); got != 0.08 {
		t.Errorf("BandPctAt on effective date = %v, want 0.08", got)
	}
	if got := BandPctAt(time.Date(2026, 12, 21, 23, 0, 0, 0, tehran), ProfileStandard); got != 0.03 {
		t.Errorf("BandPctAt before effective date = %v, want 0.03", got)
	}
	if got := BandPctAt(time.Date(2026, 11, 7, 9, 0, 0, 0, tehran), ProfileLeveraged); got != 0.06 {
		t.Errorf("BandPctAt leveraged widening date = %v, want 0.06", got)
	}
	if got := BandPctAt(time.Date(2026, 11, 6, 23, 0, 0, 0, tehran), ProfileLeveraged); got != 0.04 {
		t.Errorf("BandPctAt leveraged before widening = %v, want 0.04", got)
	}
	if len(Schedule()) != 3 {
		t.Errorf("Schedule phases = %d, want 3", len(Schedule()))
	}
	if NormalizeProfile(" leveraged ") != ProfileLeveraged || NormalizeProfile("") != ProfileStandard || NormalizeProfile("اهرمی") != ProfileLeveraged {
		t.Errorf("NormalizeProfile failed")
	}
}

func TestClassifyReturn_DynamicBands(t *testing.T) {
	// +4% move: far beyond the 3% band before the change (flagged as a
	// beyond-band anomaly, not a lock), but an ordinary move under the 5%
	// stock band afterwards.
	before := ClassifyReturn("2026-12-21", 10000, 10400, ProfileStandard, 0)
	if before.Status != StatusBeyondUpperBand {
		t.Errorf("before change: status=%s want beyond_upper_band", before.Status)
	}
	after := ClassifyReturn("2026-12-22", 10000, 10400, ProfileStandard, 0)
	if after.Status != StatusObserved || after.BandPct != 0.05 {
		t.Errorf("after change standard: status=%s band=%v want observed/0.05", after.Status, after.BandPct)
	}
	// +3% is locked for a stock before the change (within 0.2pp tolerance).
	if o := ClassifyReturn("2026-12-21", 10000, 10300, ProfileStandard, 0); o.Status != StatusUpperCensored || o.UpperPct != 3 {
		t.Errorf("+3%% standard before change: %+v want upper_censored at 3", o)
	}
	// +5% is locked for a stock after the change.
	if o := ClassifyReturn("2026-12-22", 10000, 10500, ProfileStandard, 0); o.Status != StatusUpperCensored {
		t.Errorf("+5%% standard after change: status=%s want upper_censored", o.Status)
	}
	// Leveraged funds: ±4% until 2026-11-06, ±6% from 2026-11-07, ±8% from 2026-12-22.
	if o := ClassifyReturn("2026-11-06", 10000, 10400, ProfileLeveraged, 0); o.Status != StatusUpperCensored || o.UpperPct != 4 {
		t.Errorf("+4%% leveraged before 2026-11-07: %+v want upper_censored at 4", o)
	}
	if o := ClassifyReturn("2026-11-07", 10000, 10500, ProfileLeveraged, 0); o.Status != StatusObserved || o.BandPct != 0.06 {
		t.Errorf("+5%% leveraged on 2026-11-07: %+v want observed under 6%% band", o)
	}
	if o := ClassifyReturn("2026-11-07", 10000, 10600, ProfileLeveraged, 0); o.Status != StatusUpperCensored || o.UpperPct != 6 {
		t.Errorf("+6%% leveraged on 2026-11-07: %+v want upper_censored at 6", o)
	}
	if o := ClassifyReturn("2026-12-21", 10000, 10500, ProfileLeveraged, 0); o.Status != StatusObserved {
		t.Errorf("+5%% leveraged before 1 Dey 1405 should be observed under 6%% band: %s", o.Status)
	}
	if o := ClassifyReturn("2026-12-21", 10000, 10600, ProfileLeveraged, 0); o.Status != StatusUpperCensored || o.UpperPct != 6 {
		t.Errorf("+6%% leveraged before 1 Dey 1405: %+v want upper_censored at 6", o)
	}
	if o := ClassifyReturn("2026-12-22", 10000, 10800, ProfileLeveraged, 0); o.Status != StatusUpperCensored || o.UpperPct != 8 {
		t.Errorf("+8%% leveraged on 2026-12-22: %+v want upper_censored at 8", o)
	}
	// Lower lock: -2.9% is within 0.2pp of -3% -> lower censored; -2.5% is observed.
	if o := ClassifyReturn("2026-12-21", 10000, 9710, ProfileStandard, 0); o.Status != StatusLowerCensored || o.LowerPct != -3 {
		t.Errorf("-2.9%% before change: %+v want lower_censored at -3", o)
	}
	if o := ClassifyReturn("2026-12-21", 10000, 9750, ProfileStandard, 0); o.Status != StatusObserved {
		t.Errorf("-2.5%% before change: status=%s want observed", o.Status)
	}
	// Invalid inputs.
	if o := ClassifyReturn("2026-12-21", 0, 100, ProfileStandard, 0); o.Status != StatusInvalid || o.Valid() {
		t.Errorf("zero prev close should be invalid: %+v", o)
	}
	// A move far beyond the band cannot be an ordinary limit lock: it is
	// flagged as beyond-band and keeps its full observed return magnitude.
	if o := ClassifyReturn("2026-12-21", 10000, 12000, ProfileStandard, 0); o.Status != StatusBeyondUpperBand || !o.Valid() || math.Abs(o.ReturnPct-20) > 1e-9 {
		t.Errorf("+20%% anomaly: %+v want beyond_upper_band with return 20", o)
	}
	if o := ClassifyReturn("2026-12-21", 10000, 7000, ProfileStandard, 0); o.Status != StatusBeyondLowerBand || !o.Valid() || math.Abs(o.ReturnPct+30) > 1e-9 {
		t.Errorf("-30%% anomaly: %+v want beyond_lower_band with return -30", o)
	}
	// At the edge of tolerance it is still treated as a lock.
	if o := ClassifyReturn("2026-12-21", 10000, 10310, ProfileStandard, 0); o.Status != StatusUpperCensored {
		t.Errorf("+3.1%% should still be within tolerance of +3%%: %s", o.Status)
	}
	if o := ClassifyReturn("2026-12-21", 10000, 10330, ProfileStandard, 0); o.Status != StatusBeyondUpperBand {
		t.Errorf("+3.3%% should be beyond 3%%+0.2pp tolerance: %s", o.Status)
	}
	if DescribeObservation(Observation{Status: StatusBeyondUpperBand}) == "" || DescribeObservation(Observation{Status: StatusUpperCensored}) == "" {
		t.Errorf("diagnostic descriptions must not be empty")
	}
}

func TestClassifyWithLimits(t *testing.T) {
	// Explicit tick-rounded limits: prev 3330, band 3% would be 3429.9/3230.1,
	// exchange limits 3430/3230. Close 3430 is upper locked, 3230 lower locked.
	prev := 3330.0
	if o := ClassifyWithLimits("2026-12-21", prev, 3430, 3430, 3230, ProfileStandard, 0); o.Status != StatusUpperCensored {
		t.Errorf("close at upper limit: %+v want upper_censored", o)
	}
	if o := ClassifyWithLimits("2026-12-21", prev, 3230, 3430, 3230, ProfileStandard, 0); o.Status != StatusLowerCensored {
		t.Errorf("close at lower limit: %+v want lower_censored", o)
	}
	if o := ClassifyWithLimits("2026-12-21", prev, 3330, 3430, 3230, ProfileStandard, 0); o.Status != StatusObserved {
		t.Errorf("close unchanged: %+v want observed", o)
	}
	// Explicit thresholds used for the Tobit bounds.
	if o := ClassifyWithLimits("2026-12-21", 10000, 10450, 10450, 9550, ProfileStandard, 0); o.Status != StatusUpperCensored {
		t.Errorf("explicit widened limit: %+v want upper_censored", o)
	}
	almost(t, "explicit upper threshold pct", ClassifyWithLimits("2026-12-21", 10000, 10450, 10450, 9550, ProfileStandard, 0).UpperPct, 4.5, 1e-9)
	// Missing limits fall back to the scheduled band.
	if o := ClassifyWithLimits("2026-12-21", 10000, 10300, 0, 0, ProfileStandard, 0); o.Status != StatusUpperCensored || o.UpperPct != 3 {
		t.Errorf("fallback limits: %+v want upper_censored at scheduled 3", o)
	}
}

func TestTobitFit_RecoversLatentMoments(t *testing.T) {
	// Latent daily returns N(mu=0.05%, sigma=2.0%), censored at the ±3% band.
	const (
		n     = 4000
		mu    = 0.05
		sigma = 2.0
		band  = 3.0
	)
	rng := rand.New(rand.NewSource(20261220))
	obs := make([]Observation, 0, n)
	for i := 0; i < n; i++ {
		r := mu + sigma*rng.NormFloat64()
		switch {
		case r >= band:
			obs = append(obs, Observation{ReturnPct: band, LowerPct: -band, UpperPct: band, BandPct: 0.03, Status: StatusUpperCensored})
		case r <= -band:
			obs = append(obs, Observation{ReturnPct: -band, LowerPct: -band, UpperPct: band, BandPct: 0.03, Status: StatusLowerCensored})
		default:
			obs = append(obs, Observation{ReturnPct: r, LowerPct: -band, UpperPct: band, BandPct: 0.03, Status: StatusObserved})
		}
	}
	st := TobitFit(obs)
	if !st.Converged {
		t.Fatalf("Tobit EM did not converge: %+v", st)
	}
	if st.UpperCensored == 0 || st.LowerCensored == 0 || st.Uncensored == 0 {
		t.Fatalf("test data should contain both censored sides: %+v", st)
	}
	almost(t, "Tobit mean", st.TobitMeanPct, mu, 0.12)
	almost(t, "Tobit stdev", st.TobitStdDevPct, sigma, 0.12)
	// Raw sample stdev is biased downward by censoring.
	if st.RawStdDevPct >= st.TobitStdDevPct-0.15 {
		t.Errorf("raw stdev %v should be materially below Tobit stdev %v", st.RawStdDevPct, st.TobitStdDevPct)
	}
	if st.Observations != n || st.CensoredSharePct <= 0 {
		t.Errorf("unexpected counts: %+v", st)
	}
}

func TestTobitFit_UncensoredMatchesMoments(t *testing.T) {
	obs := []Observation{
		{ReturnPct: -1.0, LowerPct: -3, UpperPct: 3, Status: StatusObserved},
		{ReturnPct: 0.5, LowerPct: -3, UpperPct: 3, Status: StatusObserved},
		{ReturnPct: 2.0, LowerPct: -3, UpperPct: 3, Status: StatusObserved},
		{ReturnPct: -0.5, LowerPct: -3, UpperPct: 3, Status: StatusObserved},
	}
	st := TobitFit(obs)
	if !st.Converged || st.UpperCensored != 0 || st.LowerCensored != 0 {
		t.Fatalf("uncensored fit: %+v", st)
	}
	almost(t, "mean", st.TobitMeanPct, 0.25, 1e-9)
	// population stdev of [-1, 0.5, 2, -0.5]: variance = 5.25/4 = 1.3125
	almost(t, "stdev", st.TobitStdDevPct, math.Sqrt(1.3125), 1e-9)
	almost(t, "raw mean", st.RawMeanPct, 0.25, 1e-9)
	// sample stdev (N-1): variance = 5.25/3 = 1.75
	almost(t, "raw sample stdev", st.RawStdDevPct, math.Sqrt(1.75), 1e-9)
}

func TestTobitFit_EdgeCases(t *testing.T) {
	if st := TobitFit(nil); st.Observations != 0 || st.Converged || st.Note == "" {
		t.Errorf("empty input: %+v", st)
	}
	// Invalid observations are ignored.
	obs := []Observation{
		{ReturnPct: 0, Status: StatusInvalid},
		{ReturnPct: 1, Status: StatusObserved},
	}
	if st := TobitFit(obs); st.Observations != 1 {
		t.Errorf("invalid obs counted: %+v", st)
	}
	// All same-side censored: no finite MLE, fallback noted.
	allUpper := []Observation{
		{ReturnPct: 3, UpperPct: 3, LowerPct: -3, Status: StatusUpperCensored},
		{ReturnPct: 3, UpperPct: 3, LowerPct: -3, Status: StatusUpperCensored},
	}
	st := TobitFit(allUpper)
	if st.Note == "" || st.TobitMeanPct == 0 {
		t.Errorf("all-censored edge: %+v", st)
	}
	// Every observation censored (both tails or one side): likelihood has no
	// finite maximum, so raw values are reported with an explanatory note.
	both := []Observation{
		{ReturnPct: 3, UpperPct: 3, LowerPct: -3, Status: StatusUpperCensored},
		{ReturnPct: 3, UpperPct: 3, LowerPct: -3, Status: StatusUpperCensored},
		{ReturnPct: -3, UpperPct: 3, LowerPct: -3, Status: StatusLowerCensored},
		{ReturnPct: -3, UpperPct: 3, LowerPct: -3, Status: StatusLowerCensored},
	}
	st = TobitFit(both)
	if st.Converged || st.Note == "" || st.TobitMeanPct != 0 || st.TobitStdDevPct != st.RawStdDevPct {
		t.Errorf("all-censored both sides should fall back with a note: %+v", st)
	}
}

func TestTobitFit_BeyondBandKeptAtFullMagnitude(t *testing.T) {
	// Three ordinary returns plus one huge beyond-band move (+20% at a 3% band,
	// e.g. an unadjusted capital increase). The huge move must be kept as an
	// observed return, not collapsed to the band threshold.
	obs := []Observation{
		{ReturnPct: 0.5, LowerPct: -3, UpperPct: 3, BandPct: 0.03, Status: StatusObserved},
		{ReturnPct: -0.5, LowerPct: -3, UpperPct: 3, BandPct: 0.03, Status: StatusObserved},
		{ReturnPct: 0.0, LowerPct: -3, UpperPct: 3, BandPct: 0.03, Status: StatusObserved},
		{ReturnPct: 20.0, LowerPct: -3, UpperPct: 3, BandPct: 0.03, Status: StatusBeyondUpperBand},
	}
	st := TobitFit(obs)
	if !st.Converged {
		t.Fatalf("Tobit did not converge: %+v", st)
	}
	if st.UpperCensored != 0 || st.LowerCensored != 0 || st.Uncensored != 4 {
		t.Fatalf("beyond-band must be treated as uncensored observed: %+v", st)
	}
	// Raw and Tobit stats coincide when nothing is censored.
	wantMean := 5.0
	if math.Abs(st.TobitMeanPct-wantMean) > 1e-9 {
		t.Errorf("mean = %v, want %v", st.TobitMeanPct, wantMean)
	}
	if st.TobitStdDevPct < 8.0 {
		t.Errorf("stdev = %v, should reflect the +20%% tail", st.TobitStdDevPct)
	}
}

func TestBuildCensoringReport_ScheduleAndLists(t *testing.T) {
	obs := []Observation{
		ClassifyReturn("2026-12-18", 10000, 10300, ProfileStandard, 0), // upper locked at 3%
		ClassifyReturn("2026-12-21", 10300, 9991, ProfileStandard, 0),  // -3.0% lower locked at 3%
		ClassifyReturn("2026-12-22", 9991, 10440, ProfileStandard, 0),  // +4.5%: observed under 5% band
		ClassifyReturn("2026-12-22", 10440, 10700, ProfileStandard, 0), // +2.49%: observed
		{ReturnPct: 20, Date: "2026-12-23", UpperPct: 5, LowerPct: -5, BandPct: 0.05, Status: StatusBeyondUpperBand},
		{Status: StatusInvalid, Date: "2026-12-24"},
	}
	rep := BuildCensoringReport(ProfileStandard, obs)
	if rep.Profile != "standard" || rep.ScheduleChangeDate != "2026-12-22" {
		t.Errorf("report header: %+v", rep)
	}
	if rep.LatestDate != "2026-12-23" || rep.LatestBandPct != 5 {
		t.Errorf("latest date/band = %s/%v want 2026-12-23/5", rep.LatestDate, rep.LatestBandPct)
	}
	if rep.Observations != 5 || rep.UpperCensored != 1 || rep.LowerCensored != 1 || rep.BeyondBand != 1 || rep.Uncensored != 3 {
		t.Errorf("counts: %+v", rep.ReturnStats)
	}
	// Most recent first and only the censored dates listed.
	if len(rep.CensoredDates) != 2 || rep.CensoredDates[0] != "2026-12-21" || rep.CensoredDates[1] != "2026-12-18" {
		t.Errorf("censored dates = %v", rep.CensoredDates)
	}
	if len(rep.BeyondBandDates) != 1 || rep.BeyondBandDates[0] != "2026-12-23" {
		t.Errorf("beyond-band dates = %v", rep.BeyondBandDates)
	}
	if rep.CensoredSharePct <= 0 || rep.Interpretation == "" {
		t.Errorf("missing share/interpretation: %+v", rep)
	}
	// Leveraged profile after the schedule change reports 8% latest band; on
	// 2026-11-07..2026-12-21 it reports 6%.
	levRep := BuildCensoringReport(ProfileLeveraged, []Observation{
		ClassifyReturn("2026-12-22", 10000, 10800, ProfileLeveraged, 0),
	})
	if levRep.Profile != "leveraged" || levRep.LatestBandPct != 8 || levRep.UpperCensored != 1 {
		t.Errorf("leveraged report: %+v", levRep)
	}
	midRep := BuildCensoringReport(ProfileLeveraged, []Observation{
		ClassifyReturn("2026-11-07", 10000, 10600, ProfileLeveraged, 0),
	})
	if midRep.LatestBandPct != 6 || midRep.UpperCensored != 1 {
		t.Errorf("leveraged mid-schedule report: %+v", midRep)
	}
	// Empty input stays safe.
	if empty := BuildCensoringReport(ProfileStandard, nil); empty.Observations != 0 || empty.LatestBandPct != 0 {
		t.Errorf("empty report: %+v", empty)
	}
}

func TestMillsUpper_KnownValues(t *testing.T) {
	// φ(0)/(1-Φ(0)) = sqrt(2/π) ≈ 0.79788456
	almost(t, "mills(0)", millsUpper(0), math.Sqrt(2/math.Pi), 1e-9)
	// φ(3)/(1-Φ(3)) ≈ 3.283098
	almost(t, "mills(3)", millsUpper(3), 3.283098, 1e-5)
	// Large argument uses the asymptotic branch and stays continuous around 8.
	almost(t, "mills(8-)", millsUpper(7.999999), millsUpper(8.000001), 1e-3)
	if got := millsUpper(50); math.Abs(got-50.02) > 0.01 {
		t.Errorf("mills(50) = %v, want about 50.02", got)
	}
	// Very negative argument tends to zero.
	if got := millsUpper(-50); got < 0 || got > 1e-300 {
		t.Errorf("mills(-50) = %v, want ~0", got)
	}
}
