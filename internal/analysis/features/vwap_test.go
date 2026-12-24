package features_test

import (
	"math"
	"testing"

	"mcp-market/internal/analysis/features"
)

func TestCalculateRollingVWAP(t *testing.T) {
	bars := []features.Bar{
		{High: 110, Low: 90, Close: 100, Volume: 10, Value: 1050}, // explicit Value
		{High: 130, Low: 110, Close: 120, Volume: 30, Value: 0},   // fallback TP=120 -> 3600
		{High: 200, Low: 100, Close: 150, Volume: 0, Value: 9999}, // ignored (zero volume)
	}
	out := features.CalculateRollingVWAP(bars, 2)
	if out[0] != nil {
		t.Fatalf("expected nil during warmup at idx 0")
	}
	// idx 1: (1050 + 3600) / (10 + 30) = 116.25
	if out[1] == nil || math.Abs(*out[1]-116.25) > 1e-6 {
		t.Fatalf("idx 1 got %v want 116.25", out[1])
	}
	// idx 2: (3600 + 0) / (30 + 0) = 120
	if out[2] == nil || math.Abs(*out[2]-120.0) > 1e-6 {
		t.Fatalf("idx 2 got %v want 120", out[2])
	}
}
