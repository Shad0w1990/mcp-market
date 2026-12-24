package events

import (
	"math"
	"testing"
)

func TestComputeATHReport_NominalUSDAndDivergence(t *testing.T) {
	overall := make([]IndexPoint, 25)
	equalW := make([]IndexPoint, 25)
	usd := make(map[string]float64)

	for i := 0; i < 25; i++ {
		dt := "2026-11-" + string(rune('a'+i))
		overall[i] = IndexPoint{DateGregorian: dt, Close: 1000 + float64(i)*10, High: 1005 + float64(i)*10}
		equalW[i] = IndexPoint{DateGregorian: dt, Close: 500 + float64(i)*1, High: 502 + float64(i)*1}
		usd[dt] = 500000 + float64(i)*20000 // FX rises faster than index -> USD drawdown
	}
	// Make last close slightly below peak of bar 22
	overall[22].High = 1260
	overall[24].Close = 1240
	overall[24].High = 1245

	rep := ComputeATHReport(overall, equalW, usd, 5.0)
	if rep == nil {
		t.Fatal("expected non-nil ATHReport")
	}
	if rep.NominalATH != 1260 {
		t.Errorf("NominalATH = %v, want 1260", rep.NominalATH)
	}
	if !rep.NearATHAlert {
		t.Errorf("expected NearATHAlert=true for drawdown %v%%", rep.DrawdownFromATHPct)
	}
	if rep.USDAdjustedStatus != "computed" || rep.USDAdjustedDrawdown == nil || *rep.USDAdjustedDrawdown >= 0 {
		t.Errorf("expected negative USD drawdown with computed status, got status=%s dd=%v", rep.USDAdjustedStatus, rep.USDAdjustedDrawdown)
	}
	if rep.Divergence20DPctPts == nil || math.Abs(*rep.Divergence20DPctPts) <= 3.0 {
		t.Errorf("expected strong positive 20d divergence, got %v", rep.Divergence20DPctPts)
	}
}
