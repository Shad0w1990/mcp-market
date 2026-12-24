package macro

import (
	"fmt"
	"math"
	"testing"
)

func TestComputeFactorSensitivity(t *testing.T) {
	asset := make(map[string]float64)
	factor := make(map[string]float64)
	ap, fp := 1000.0, 500000.0
	for i := 0; i < 25; i++ {
		dt := fmt.Sprintf("2026-11-%02d", i+1)
		r := 0.01
		if i%2 == 0 {
			r = -0.005
		}
		if i > 0 {
			fp *= 1 + r
			ap *= 1 + 1.5*r
		}
		asset[dt] = ap
		factor[dt] = fp
	}

	got := ComputeFactorSensitivity(asset, factor, []int{20, 60})
	if len(got) != 2 {
		t.Fatalf("expected 2 windows, got %d", len(got))
	}
	if got[0].Status != "computed" || got[0].Beta == nil || got[0].Corr == nil {
		t.Fatalf("expected computed 20d sensitivity, got %+v", got[0])
	}
	if math.Abs(*got[0].Beta-1.5) > 0.02 {
		t.Errorf("20d beta = %v, want ~1.5", *got[0].Beta)
	}
	if math.Abs(*got[0].Corr-1.0) > 0.01 {
		t.Errorf("20d corr = %v, want ~1.0", *got[0].Corr)
	}
	if got[1].Status != "insufficient_overlap" {
		t.Errorf("expected 60d insufficient_overlap, got %s", got[1].Status)
	}
}
