package macro

import (
	"math"
	"sort"
)

// WindowSensitivity captures rolling return correlation and beta of an asset
// relative to a macro factor over one lookback window of overlapping observations.
type WindowSensitivity struct {
	WindowDays int      `json:"window_days"`
	SampleObs  int      `json:"sample_obs"`
	Status     string   `json:"status"` // "computed" or "insufficient_overlap"
	Beta       *float64 `json:"beta,omitempty"`
	Corr       *float64 `json:"correlation,omitempty"`
	StartDate  string   `json:"start_date,omitempty"`
	EndDate    string   `json:"end_date,omitempty"`
}

// ComputeFactorSensitivity aligns daily closing prices by YYYY-MM-DD date,
// computes simple daily returns on shared consecutive dates, and evaluates
// beta and Pearson correlation for each requested window (e.g. 20, 60).
func ComputeFactorSensitivity(assetPrices, factorPrices map[string]float64, windows []int) []WindowSensitivity {
	if len(windows) == 0 {
		windows = []int{20, 60}
	}

	var dates []string
	for d, ap := range assetPrices {
		if ap <= 0 {
			continue
		}
		if fp, ok := factorPrices[d]; ok && fp > 0 {
			dates = append(dates, d)
		}
	}
	sort.Strings(dates)

	type retPoint struct {
		date string
		aRet float64
		fRet float64
	}
	rets := make([]retPoint, 0, len(dates))
	for i := 1; i < len(dates); i++ {
		dPrev, dCurr := dates[i-1], dates[i]
		a0, a1 := assetPrices[dPrev], assetPrices[dCurr]
		f0, f1 := factorPrices[dPrev], factorPrices[dCurr]
		if a0 <= 0 || f0 <= 0 {
			continue
		}
		rets = append(rets, retPoint{
			date: dCurr,
			aRet: (a1 - a0) / a0,
			fRet: (f1 - f0) / f0,
		})
	}

	out := make([]WindowSensitivity, 0, len(windows))
	for _, w := range windows {
		ws := WindowSensitivity{
			WindowDays: w,
			Status:     "insufficient_overlap",
		}
		if w <= 1 || len(rets) < w {
			ws.SampleObs = len(rets)
			out = append(out, ws)
			continue
		}
		slice := rets[len(rets)-w:]
		var sumA, sumF float64
		for _, p := range slice {
			sumA += p.aRet
			sumF += p.fRet
		}
		meanA := sumA / float64(w)
		meanF := sumF / float64(w)

		var cov, varA, varF float64
		for _, p := range slice {
			da := p.aRet - meanA
			df := p.fRet - meanF
			cov += da * df
			varA += da * da
			varF += df * df
		}

		ws.SampleObs = w
		ws.StartDate = slice[0].date
		ws.EndDate = slice[len(slice)-1].date
		if varF <= 1e-18 || varA <= 1e-18 {
			out = append(out, ws)
			continue
		}
		beta := math.Round((cov/varF)*10000) / 10000
		corr := math.Round((cov/math.Sqrt(varA*varF))*10000) / 10000
		ws.Beta = &beta
		ws.Corr = &corr
		ws.Status = "computed"
		out = append(out, ws)
	}
	return out
}
