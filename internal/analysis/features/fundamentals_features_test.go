package features_test

import (
	"math"
	"testing"

	"mcp-market/internal/analysis/features"
)

func ptr(v float64) *float64 {
	return &v
}

func TestFundamentalFeaturesRegistryAndComputation(t *testing.T) {
	reg := features.DefaultRegistry()

	featureIDs := []string{
		"pb_raw", "pe_raw", "roe", "roa", "gross_margin", "operating_margin", "net_margin",
		"debt_to_assets", "debt_to_equity", "financial_leverage", "interest_coverage",
		"current_ratio", "quick_ratio", "cash_ratio", "asset_turnover",
		"accruals_ratio", "cash_to_net_income", "yoy_revenue_growth", "yoy_net_income_growth",
	}

	for _, id := range featureIDs {
		def, ok := reg.Get(id)
		if !ok {
			t.Errorf("feature %s not found in default registry", id)
			continue
		}
		if def.Category != features.CategoryFundamental {
			t.Errorf("feature %s category = %s, want %s", id, def.Category, features.CategoryFundamental)
		}
	}

	// Bar 0: Valid fresh fundamentals
	// Bar 1: Stale fundamentals (must evaluate to nil)
	// Bar 2: Nil fundamentals (must evaluate to nil)
	bars := []features.Bar{
		{
			Symbol: "فولاد",
			Close:  5000.0,
			Fundamentals: &features.BarFundamentals{
				IsStale:            false,
				PeriodMonths:       12,
				ReportAgeDays:      45,
				BookValuePerShare:  ptr(1000.0), // P/B = 5000 / 1000 = 5.0
				EPS:                ptr(500.0),  // P/E = 5000 / 500 = 10.0
				ROE:                ptr(25.5),
				ROA:                ptr(14.2),
				GrossMargin:        ptr(35.0),
				OperatingMargin:    ptr(28.0),
				NetMargin:          ptr(22.0),
				DebtToAssets:       ptr(0.45),
				DebtToEquity:       ptr(0.82),
				FinancialLeverage:  ptr(1.82),
				InterestCoverage:   ptr(12.5),
				CurrentRatio:       ptr(1.8),
				QuickRatio:         ptr(1.2),
				CashRatio:          ptr(0.4),
				AssetTurnover:      ptr(0.75),
				AccrualsRatio:      ptr(0.03),
				CashToNetIncome:    ptr(1.15),
				YoYRevenueGrowth:   ptr(42.0),
				YoYNetIncomeGrowth: ptr(38.0),
			},
		},
		{
			Symbol: "فولاد",
			Close:  5100.0,
			Fundamentals: &features.BarFundamentals{
				IsStale:           true,
				ReportAgeDays:     220,
				BookValuePerShare: ptr(1000.0),
				EPS:               ptr(500.0),
				ROE:               ptr(25.5),
			},
		},
		{
			Symbol:       "فولاد",
			Close:        5200.0,
			Fundamentals: nil,
		},
	}

	// 1. Check P/B computation
	pbVals, err := reg.Compute("pb_raw", bars)
	if err != nil {
		t.Fatal(err)
	}
	if pbVals[0] == nil || math.Abs(*pbVals[0]-5.0) > 1e-4 {
		t.Errorf("pb_raw[0] = %v, want 5.0", pbVals[0])
	}
	if pbVals[1] != nil {
		t.Errorf("pb_raw[1] on stale bar must be nil, got %v", *pbVals[1])
	}
	if pbVals[2] != nil {
		t.Errorf("pb_raw[2] on nil fundamentals must be nil, got %v", *pbVals[2])
	}

	// 2. Check P/E computation
	peVals, err := reg.Compute("pe_raw", bars)
	if err != nil {
		t.Fatal(err)
	}
	if peVals[0] == nil || math.Abs(*peVals[0]-10.0) > 1e-4 {
		t.Errorf("pe_raw[0] = %v, want 10.0", peVals[0])
	}
	if peVals[1] != nil {
		t.Errorf("pe_raw[1] on stale bar must be nil, got %v", *peVals[1])
	}
	if peVals[2] != nil {
		t.Errorf("pe_raw[2] on nil fundamentals must be nil, got %v", *peVals[2])
	}

	// 3. Check all other fundamental features
	for _, id := range featureIDs {
		vals, err := reg.Compute(id, bars)
		if err != nil {
			t.Fatalf("Compute(%s) error: %v", id, err)
		}
		if vals[0] == nil {
			t.Errorf("feature %s[0] expected non-nil value", id)
		}
		if vals[1] != nil {
			t.Errorf("feature %s[1] expected nil on stale bar, got %v", id, *vals[1])
		}
		if vals[2] != nil {
			t.Errorf("feature %s[2] expected nil on nil bar, got %v", id, *vals[2])
		}
	}
}
