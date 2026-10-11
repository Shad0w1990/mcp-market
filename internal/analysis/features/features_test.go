package features_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
)

func generateSyntheticBars(n int) []features.Bar {
	bars := make([]features.Bar, n)
	baseTime := time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)
	basePrice := 1000.0

	for i := 0; i < n; i++ {
		// Linear uptrend with periodic oscillation
		price := basePrice + float64(i)*10.0 + math.Sin(float64(i))*5.0
		high := price + 15.0
		low := price - 12.0
		vol := int64(100000 + (i%5)*20000)
		val := price * float64(vol)

		bars[i] = features.Bar{
			Date:                baseTime.AddDate(0, 0, i).Format("2006-01-02"),
			DateShamsi:          fmt.Sprintf("1402/10/%02d", i+1),
			Time:                baseTime.AddDate(0, 0, i),
			Open:                price - 2.0,
			High:                high,
			Low:                 low,
			Close:               price,
			LastTrade:           price + 1.0,
			YesterdayPrice:      price - 10.0,
			Volume:              vol,
			Value:               val,
			TradesCount:         500,
			SharesCount:         1000000000,
			IndividualBuyVol:    vol * 7 / 10,
			IndividualBuyCount:  200,
			IndividualSellVol:   vol * 3 / 10,
			IndividualSellCount: 150,
			InstitBuyVol:        vol * 3 / 10,
			InstitBuyCount:      20,
			InstitSellVol:       vol * 7 / 10,
			InstitSellCount:     30,
		}
	}
	return bars
}

func TestDefaultRegistryInitialization(t *testing.T) {
	reg := features.DefaultRegistry()
	if reg == nil {
		t.Fatal("expected non-nil default registry")
	}

	list := reg.List()
	if len(list) < 20 {
		t.Fatalf("expected at least 20 registered Stage 1 features, got %d", len(list))
	}

	expectedIDs := []string{
		"sma_20", "sma_50", "sma_200",
		"ema_12", "ema_26",
		"wma_20", "reg_slope_20",
		"roc_10", "roc_20",
		"rsi_14", "stoch_k_14_3", "stoch_d_14_3", "cci_20", "williams_r_14",
		"atr_14", "realized_vol_20", "bb_percent_b_20", "bb_bandwidth_20",
		"vol_sma_20", "vol_ratio_20", "vol_zscore_20",
		"obv", "turnover_ratio", "amihud_20",
		"net_individual_volume", "net_individual_value", "buyer_power_ratio",
	}

	for _, id := range expectedIDs {
		def, ok := reg.Get(id)
		if !ok {
			t.Errorf("expected feature %s to be registered", id)
			continue
		}
		if def.Compute == nil {
			t.Errorf("feature %s has nil Compute function", id)
		}
	}
}

func TestDynamicFeatureResolution(t *testing.T) {
	reg := features.NewDefaultRegistry()

	// sma_35 is not in standard list, should be generated dynamically
	def, ok := reg.ResolveOrGenerate("sma_35")
	if !ok {
		t.Fatal("expected sma_35 to be resolved dynamically")
	}
	if def.ID != "sma_35" || def.WarmupBars != 35 {
		t.Errorf("unexpected dynamic feature def: %+v", def)
	}

	// Dynamic roc_5
	defRoc, okRoc := reg.ResolveOrGenerate("roc_5")
	if !okRoc || defRoc.WarmupBars != 6 {
		t.Errorf("expected dynamic roc_5, got ok=%v, def=%+v", okRoc, defRoc)
	}

	// Invalid dynamic feature
	_, okInvalid := reg.ResolveOrGenerate("invalid_dynamic_99")
	if okInvalid {
		t.Error("expected invalid feature pattern to fail resolution")
	}
}

func TestFeatureComputationsAndWarmup(t *testing.T) {
	bars := generateSyntheticBars(60)
	reg := features.DefaultRegistry()

	tests := []struct {
		id         string
		warmupBars int
	}{
		{"sma_20", 20},
		{"wma_20", 20},
		{"reg_slope_20", 20},
		{"roc_10", 11},
		{"rsi_14", 15},
		{"cci_20", 20},
		{"williams_r_14", 14},
		{"atr_14", 15},
		{"realized_vol_20", 21},
		{"vol_sma_20", 20},
		{"vol_zscore_20", 20},
		{"buyer_power_ratio", 1},
		// Stage 2 to 5 Advanced Features
		{"dema_20", 39},
		{"hma_20", 23},
		{"kama_20", 20},
		{"donchian_mid_20", 20},
		{"keltner_mid_20", 21},
		{"ichimoku_tenkan", 9},
		{"supertrend_10_3", 11},
		{"parabolic_sar", 2},
		{"aroon_osc_25", 25},
		{"ppo_12_26", 26},
		{"stoch_rsi_14", 29},
		{"ulcer_index_14", 14},
		{"rolling_mdd_20", 20},
		{"parkinson_vol_20", 20},
		{"garman_klass_vol_20", 20},
		{"cmf_20", 20},
		{"mfi_14", 15},
		{"ad_line", 1},
		{"force_index_13", 13},
		{"last_to_close_spread", 1},
		{"return_skewness_20", 21},
		{"return_kurtosis_20", 21},
		{"return_autocorr_20", 22},
		{"limit_touch_count_20", 20},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			values, err := reg.Compute(tt.id, bars)
			if err != nil {
				t.Fatalf("unexpected error computing %s: %v", tt.id, err)
			}
			if len(values) != len(bars) {
				t.Fatalf("length mismatch: got %d, expected %d", len(values), len(bars))
			}

			// In warmup phase, values must be nil
			for i := 0; i < tt.warmupBars-1; i++ {
				if values[i] != nil {
					t.Errorf("[%s] expected nil at index %d during warmup, got %v", tt.id, i, *values[i])
				}
			}

			// After warmup, values should be populated
			for i := tt.warmupBars; i < len(bars); i++ {
				if values[i] == nil {
					t.Errorf("[%s] expected non-nil at index %d after warmup", tt.id, i)
				} else if math.IsNaN(*values[i]) || math.IsInf(*values[i], 0) {
					t.Errorf("[%s] received NaN or Inf at index %d: %v", tt.id, i, *values[i])
				}
			}
		})
	}
}

func TestPointInTimeMonotonicity(t *testing.T) {
	// Point-in-time invariant: adding new future bars must NEVER change historical computed values
	bars50 := generateSyntheticBars(50)
	bars60 := generateSyntheticBars(60)

	reg := features.DefaultRegistry()
	featuresToTest := []string{
		"sma_20", "wma_20", "reg_slope_20", "rsi_14", "atr_14", "realized_vol_20", "vol_zscore_20", "buyer_power_ratio",
		"hma_20", "kama_20", "ichimoku_tenkan", "supertrend_10_3", "parabolic_sar", "cmf_20", "mfi_14",
		"last_to_close_spread", "return_skewness_20",
	}

	for _, id := range featuresToTest {
		t.Run(id, func(t *testing.T) {
			res50, err := reg.Compute(id, bars50)
			if err != nil {
				t.Fatal(err)
			}
			res60, err := reg.Compute(id, bars60)
			if err != nil {
				t.Fatal(err)
			}

			for i := 0; i < 50; i++ {
				v50 := res50[i]
				v60 := res60[i]

				if (v50 == nil) != (v60 == nil) {
					t.Fatalf("[%s] nil mismatch at index %d: v50=%v, v60=%v", id, i, v50, v60)
				}
				if v50 != nil && v60 != nil {
					diff := math.Abs(*v50 - *v60)
					if diff > 1e-9 {
						t.Fatalf("[%s] future leakage detected at index %d! Past value changed from %v to %v (diff=%v)",
							id, i, *v50, *v60, diff)
					}
				}
			}
		})
	}
}

func TestBuyerPowerRatioCalculation(t *testing.T) {
	bars := []features.Bar{
		{
			Close:               1000,
			IndividualBuyVol:    1000,
			IndividualBuyCount:  10,  // per capita buy = 100
			IndividualSellVol:   500,
			IndividualSellCount: 10,  // per capita sell = 50
		},
	}

	reg := features.DefaultRegistry()
	res, err := reg.Compute("buyer_power_ratio", bars)
	if err != nil {
		t.Fatal(err)
	}

	if len(res) != 1 || res[0] == nil {
		t.Fatal("expected non-nil buyer power ratio")
	}

	expected := 2.0 // 100 / 50 = 2.0
	if math.Abs(*res[0]-expected) > 1e-9 {
		t.Fatalf("expected buyer power ratio %v, got %v", expected, *res[0])
	}
}
