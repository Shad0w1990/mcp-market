package limits

import (
	"math"
	"sort"
)

// ReturnStats summarizes daily returns before and after correcting for
// censoring at the daily price band. All values are in percent.
type ReturnStats struct {
	Observations     int     `json:"observations"`
	Uncensored       int     `json:"uncensored"`
	UpperCensored    int     `json:"upper_censored"`
	LowerCensored    int     `json:"lower_censored"`
	BeyondBand       int     `json:"beyond_band"`
	RawMeanPct       float64 `json:"raw_mean_pct"`
	RawStdDevPct     float64 `json:"raw_std_dev_pct"`
	TobitMeanPct     float64 `json:"tobit_mean_pct"`
	TobitStdDevPct   float64 `json:"tobit_std_dev_pct"`
	CensoredSharePct float64 `json:"censored_share_pct"`
	Iterations       int     `json:"iterations"`
	Converged        bool    `json:"converged"`
	Note             string  `json:"note,omitempty"`
}

// TobitFit fits a normal distribution to daily returns where some observations
// are only known to be at or beyond a daily price band (right-censored for
// upper locks, left-censored for lower locks), using the EM algorithm.
//
// RawStdDevPct is the ordinary sample standard deviation (N-1) of observed
// returns; TobitStdDevPct is the maximum-likelihood estimate (population form,
// divide by N) and is normally larger when limit locks are frequent. With no
// censoring both means match and TobitStdDevPct is the population stdev.
func TobitFit(obs []Observation) ReturnStats {
	var stats ReturnStats
	valid := make([]Observation, 0, len(obs))
	var sumRaw float64
	upper, lower, uncensored, beyond := 0, 0, 0, 0
	for _, o := range obs {
		if !o.Valid() || math.IsNaN(o.ReturnPct) || math.IsInf(o.ReturnPct, 0) {
			continue
		}
		valid = append(valid, o)
		sumRaw += o.ReturnPct
		switch o.Status {
		case StatusUpperCensored:
			upper++
		case StatusLowerCensored:
			lower++
		case StatusBeyondUpperBand, StatusBeyondLowerBand:
			uncensored++
			beyond++
		default:
			uncensored++
		}
	}
	n := len(valid)
	if n == 0 {
		stats.Note = "no valid return observations"
		return stats
	}
	stats.Observations = n
	stats.Uncensored = uncensored
	stats.UpperCensored = upper
	stats.LowerCensored = lower
	stats.BeyondBand = beyond

	rawMean := sumRaw / float64(n)
	var rawSS float64
	for _, o := range valid {
		d := o.ReturnPct - rawMean
		rawSS += d * d
	}
	stats.RawMeanPct = rawMean
	if n > 1 {
		stats.RawStdDevPct = math.Sqrt(rawSS / float64(n-1))
	}
	stats.CensoredSharePct = float64(upper+lower) / float64(n) * 100

	// No censoring: the MLE is the ordinary mean and population stdev.
	if upper == 0 && lower == 0 {
		stats.TobitMeanPct = rawMean
		stats.TobitStdDevPct = math.Sqrt(rawSS / float64(n))
		stats.Converged = true
		return stats
	}

	// No uncensored observation at all: the likelihood increases without bound
	// as the mean runs away (one-sided) or the variance grows (both tails), so
	// there is no finite Tobit MLE. Report raw values and flag it.
	if uncensored == 0 {
		stats.TobitMeanPct = rawMean
		stats.TobitStdDevPct = stats.RawStdDevPct
		stats.Note = "no uncensored observations; Tobit MLE is not finite and raw values are reported"
		return stats
	}

	// Initialize from raw moments. A zero or tiny raw stdev (e.g. every day
	// pinned at the band) is floored so EM can move.
	mu := rawMean
	sigma := stats.RawStdDevPct
	if sigma < 0.05 {
		sigma = 1.0
	}

	const (
		maxIter = 1000
		tol     = 1e-8
	)
	iterations := 0
	converged := false
	for iter := 0; iter < maxIter; iter++ {
		iterations = iter + 1
		var sumEx, sumEx2 float64
		for _, o := range valid {
			var ex, variance float64
			switch o.Status {
			case StatusUpperCensored:
				alpha := (o.UpperPct - mu) / sigma
				lambda := millsUpper(alpha)
				ex = mu + sigma*lambda
				variance = sigma * sigma * (1 + alpha*lambda - lambda*lambda)
			case StatusLowerCensored:
				beta := (o.LowerPct - mu) / sigma
				lambda := millsUpper(-beta) // φ(β)/Φ(β)
				ex = mu - sigma*lambda
				variance = sigma * sigma * (1 - beta*lambda - lambda*lambda)
			default:
				ex = o.ReturnPct
				variance = 0
			}
			if variance < 0 || math.IsNaN(variance) {
				variance = 0
			}
			sumEx += ex
			sumEx2 += variance + ex*ex
		}
		newMu := sumEx / float64(n)
		newVar := sumEx2/float64(n) - newMu*newMu
		if newVar < 1e-10 || math.IsNaN(newVar) {
			newVar = 1e-10
		}
		newSigma := math.Sqrt(newVar)
		dMu := math.Abs(newMu - mu)
		dSigma := math.Abs(newSigma - sigma)
		mu, sigma = newMu, newSigma
		if dMu < tol && dSigma < tol {
			converged = true
			break
		}
	}
	stats.TobitMeanPct = mu
	stats.TobitStdDevPct = sigma
	stats.Iterations = iterations
	stats.Converged = converged
	if !converged {
		stats.Note = "Tobit EM reached its iteration limit; estimate may be approximate"
	}
	return stats
}

// millsUpper returns φ(a) / (1 - Φ(a)), the inverse Mills ratio for the upper
// tail, with a series expansion for large positive a to avoid 0/0.
func millsUpper(a float64) float64 {
	if a > 8 {
		inv := 1.0 / a
		inv2 := inv * inv
		return a + inv*(1+inv2*(-2+inv2*(10-inv2*74)))
	}
	tail := 0.5 * math.Erfc(a/math.Sqrt2)
	if tail <= 1e-300 {
		return a + 1.0/a
	}
	pdf := math.Exp(-0.5*a*a) / math.Sqrt(2*math.Pi)
	return pdf / tail
}

// DescribeObservation returns a Persian diagnostic label for one classified
// return observation.
func DescribeObservation(o Observation) string {
	switch o.Status {
	case StatusUpperCensored:
		return "بسته‌شدن در سقف دامنه مجاز روز (سانسور از بالا)"
	case StatusLowerCensored:
		return "بسته‌شدن در کف دامنه مجاز روز (سانسور از پایین)"
	case StatusBeyondUpperBand:
		return "جهش مثبت بزرگ‌تر از دامنه مجاز روز (احتمال افزایش سرمایه تعدیل‌نشده یا ناسازگاری داده)"
	case StatusBeyondLowerBand:
		return "ریزش بزرگ‌تر از دامنه مجاز روز (احتمال افزایش سرمایه تعدیل‌نشده یا ناسازگاری داده)"
	case StatusObserved:
		return "بازده عادی درون دامنه"
	default:
		return "داده نامعتبر"
	}
}

// CensoringReport is a ready-to-serialize diagnostic block for analysis tools:
// the applicable daily-band schedule plus raw and censoring-corrected return
// statistics for the loaded history window. Dates lists are ordered most
// recent first and capped at maxReportedDates.
type CensoringReport struct {
	Profile            string  `json:"profile"`
	ScheduleChangeDate string  `json:"schedule_change_date"`
	LatestDate         string  `json:"latest_date,omitempty"`
	LatestBandPct      float64 `json:"latest_band_pct"`
	ReturnStats
	CensoredDates   []string `json:"censored_dates,omitempty"`
	BeyondBandDates []string `json:"beyond_band_dates,omitempty"`
	Interpretation  string   `json:"interpretation"`
}

const maxReportedDates = 10

// BuildCensoringReport classifies/aggregates observations into a compact
// report. CensoredDates lists limit-locked sessions (upper or lower), while
// BeyondBandDates lists moves too large for the scheduled band (possible
// unadjusted corporate action, base-price reset or data anomaly).
func BuildCensoringReport(profile Profile, obs []Observation) CensoringReport {
	p := NormalizeProfile(profile)
	rep := CensoringReport{
		Profile:            string(p),
		ScheduleChangeDate: BandScheduleDate,
		ReturnStats:        TobitFit(obs),
	}
	// Order most recent first regardless of input order; dates are YYYY-MM-DD.
	sorted := make([]Observation, len(obs))
	copy(sorted, obs)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date > sorted[j].Date })
	for _, o := range sorted {
		if !o.Valid() {
			continue
		}
		if rep.LatestDate == "" {
			rep.LatestDate = o.Date
			rep.LatestBandPct = BandPct(o.Date, p) * 100
		}
		if o.Date == "" {
			continue
		}
		switch o.Status {
		case StatusUpperCensored, StatusLowerCensored:
			if len(rep.CensoredDates) < maxReportedDates {
				rep.CensoredDates = append(rep.CensoredDates, o.Date)
			}
		case StatusBeyondUpperBand, StatusBeyondLowerBand:
			if len(rep.BeyondBandDates) < maxReportedDates {
				rep.BeyondBandDates = append(rep.BeyondBandDates, o.Date)
			}
		}
	}
	rep.Interpretation = "raw_std_dev_pct is the ordinary sample standard deviation of close-to-close returns; tobit_std_dev_pct is a censored-normal MLE that treats closes pinned at the date- and instrument-specific daily band (stocks ±3% until 2026-12-21 then ±5%; leveraged funds ±4% until 2026-11-06, ±6% until 2026-12-21, then ±8% from 2026-12-22) as censored. Beyond-band moves are kept at full observed magnitude and may signal unadjusted corporate actions."
	return rep
}
