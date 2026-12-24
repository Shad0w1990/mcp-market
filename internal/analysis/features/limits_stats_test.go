package features_test

import (
	"math"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
)

func bandBar(date string, prev, close, high, low float64) features.Bar {
	return features.Bar{Date: date, YesterdayPrice: prev, Close: close, High: high, Low: low}
}

func TestLimitTouchCount_DynamicBand(t *testing.T) {
	bars := []features.Bar{
		// +4% high before 1 Dey 1405: beyond the 3% band (+0.2pp tolerance) -> touch.
		bandBar("2026-12-21", 10000, 10200, 10400, 10000),
		// +4% high on/after 2026-12-22: inside the 5% stock band -> no touch.
		bandBar("2026-12-22", 10000, 10200, 10400, 10000),
		// +5% high after the change -> touch.
		bandBar("2026-12-22", 10000, 10400, 10500, 10000),
		// Data anomaly far beyond band before the change -> touch.
		bandBar("2026-12-21", 10000, 10200, 11000, 10000),
	}
	want := []bool{true, false, true, true}
	got := features.CalculateLimitTouchCount(bars, 1)
	if len(got) != len(bars) {
		t.Fatalf("len=%d want %d", len(got), len(bars))
	}
	for i, w := range want {
		if got[i] == nil {
			t.Fatalf("index %d is nil", i)
		}
		if (*got[i] > 0) != w {
			t.Errorf("index %d touch=%v want %v", i, *got[i] > 0, w)
		}
	}
	// Rolling window of 2 bars: values start at index n-1=1.
	roll := features.CalculateLimitTouchCount(bars, 2)
	if roll[0] != nil {
		t.Errorf("rolling index 0 should be nil during warmup, got %v", *roll[0])
	}
	wantRoll := []float64{1, 1, 2}
	for offset, w := range wantRoll {
		i := offset + 1
		if roll[i] == nil || *roll[i] != w {
			t.Errorf("rolling index %d = %v want %v", i, roll[i], w)
		}
	}
	if short := features.CalculateLimitTouchCount(bars[:1], 2); short[0] != nil {
		t.Errorf("insufficient bars should leave nil")
	}
}

func TestLimitLockCount_DynamicBand(t *testing.T) {
	bars := []features.Bar{
		bandBar("2026-12-21", 10000, 10300, 10300, 10200), // +3% locked under 3% band
		bandBar("2026-12-22", 10000, 10300, 10300, 10200), // +3% ordinary under 5% band
		bandBar("2026-12-22", 10000, 10500, 10500, 10400), // +5% locked under 5% band
		bandBar("2026-12-21", 10000, 9700, 9800, 9700),    // -3% locked lower
		bandBar("2026-12-22", 10000, 10400, 10400, 10300), // +4% ordinary under 5% band
		bandBar("2026-12-21", 10000, 10290, 10290, 10200), // +2.9% within 0.2pp tolerance of 3%
	}
	want := []float64{1, 0, 1, 1, 0, 1}
	got := features.CalculateLimitLockCount(bars, 1)
	for i, w := range want {
		if got[i] == nil || *got[i] != w {
			t.Errorf("index %d = %v want %v", i, got[i], w)
		}
	}
	// 3-bar rolling window [0..2]=2, [1..3]=2, [2..4]=2, [3..5]=2
	roll := features.CalculateLimitLockCount(bars, 3)
	for i := 2; i < len(bars); i++ {
		if roll[i] == nil || *roll[i] != 2 {
			t.Errorf("rolling index %d = %v want 2", i, roll[i])
		}
	}
	// Missing YesterdayPrice falls back to previous bar close.
	fallback := []features.Bar{
		{Date: "2026-12-21", Close: 10000},
		{Date: "2026-12-21", Close: 10300},
	}
	if v := features.CalculateLimitLockCount(fallback, 1); v[1] == nil || *v[1] != 1 {
		t.Errorf("previous-close fallback should detect lock: %v", v[1])
	}
}

func TestCensoredVolatility_CorrectsLimitBias(t *testing.T) {
	const n = 80
	bars := make([]features.Bar, 0, n+1)
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	price := 10000.0
	bars = append(bars, features.Bar{Date: start.Format("2006-01-02"), Close: price})
	returns := make([]float64, 0, n)
	for i := 1; i <= n; i++ {
		var r float64
		switch {
		case i%5 == 0:
			r = 0.03 // locked at upper 3% band
		case i%7 == 0:
			r = -0.03 // locked at lower 3% band
		default:
			r = 0.004 * math.Sin(float64(i))
		}
		raw := price * (1 + r)
		price = math.Round(raw*100) / 100
		bars = append(bars, features.Bar{
			Date:  start.AddDate(0, 0, i).Format("2006-01-02"),
			Close: price,
		})
		returns = append(returns, r)
	}
	// The feature uses Close-to-Close returns, so fill YesterdayPrice from series.
	for i := 1; i < len(bars); i++ {
		bars[i].YesterdayPrice = bars[i-1].Close
	}

	vals := features.CalculateCensoredVolatility(bars, 60)
	if len(vals) != len(bars) {
		t.Fatalf("len=%d want %d", len(vals), len(bars))
	}
	for i := 0; i < 60; i++ {
		if vals[i] != nil {
			t.Fatalf("index %d should be nil during warmup, got %v", i, *vals[i])
		}
	}
	if vals[60] == nil || vals[len(vals)-1] == nil {
		t.Fatalf("expected non-nil volatility after warmup")
	}
	// Ordinary annualized sample stdev of the last 60 close-to-close returns.
	window := returns[len(returns)-60:]
	mean := 0.0
	for _, r := range window {
		mean += r
	}
	mean /= float64(len(window))
	var ss float64
	for _, r := range window {
		d := r - mean
		ss += d * d
	}
	rawAnn := math.Sqrt(ss/float64(len(window)-1)) * 100 * math.Sqrt(252)
	last := *vals[len(vals)-1]
	if math.IsNaN(last) || math.IsInf(last, 0) || last <= 0 {
		t.Fatalf("invalid censored vol: %v", last)
	}
	if last <= rawAnn*1.02 {
		t.Errorf("censored vol %.3f should exceed raw annualized stdev %.3f when limit locks are frequent", last, rawAnn)
	}
	// Too-short input returns nils rather than panicking.
	if short := features.CalculateCensoredVolatility(bars[:30], 60); len(short) != 30 || short[0] != nil {
		t.Errorf("short input should yield nils")
	}
	// Registry exposes the feature with the documented warmup.
	reg := features.DefaultRegistry()
	def, ok := reg.Get("censored_vol_60")
	if !ok {
		t.Fatalf("censored_vol_60 not registered")
	}
	if def.WarmupBars != 61 {
		t.Errorf("warmup=%d want 61", def.WarmupBars)
	}
	if _, ok := reg.Get("limit_lock_count_20"); !ok {
		t.Errorf("limit_lock_count_20 not registered")
	}
}
