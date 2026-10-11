package screener

import (
	"os"
	"path/filepath"
	"testing"
)

func sampleUniverse() []SymbolData {
	return []SymbolData{
		{
			Symbol:         "فولاد",
			InsCode:        "46348559193224090",
			CompanyName:    "فولاد مبارکه اصفهان",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      5120,
			ClosePrice:     5100,
			YesterdayPrice: 5000,
			PriceChangePct: 2.4,
			CloseChangePct: 2.0,
			Volume:         150000000,
			Value:          765000000000, // 765B Rials
			TradesCount:    18500,
			Metrics: map[string]float64{
				"pe_ratio":           6.2,
				"roe_pct":            28.5,
				"buyer_power_ratio":  1.65,
				"rsi_14":             42.0,
				"macd_hist":          12.5,
				"volume_ratio":       2.4,
				"individual_net_vol": 45000000,
			},
		},
		{
			Symbol:         "فملی",
			InsCode:        "35425587644337450",
			CompanyName:    "ملی صنایع مس ایران",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  false,
			LastPrice:      7400,
			ClosePrice:     7350,
			YesterdayPrice: 7300,
			PriceChangePct: 1.37,
			CloseChangePct: 0.68,
			Volume:         85000000,
			Value:          624750000000, // 624B Rials
			TradesCount:    12000,
			Metrics: map[string]float64{
				"pe_ratio":           7.8,
				"roe_pct":            32.0,
				"buyer_power_ratio":  1.35,
				"rsi_14":             38.5,
				"macd_hist":          8.2,
				"volume_ratio":       1.8,
				"individual_net_vol": 20000000,
			},
		},
		{
			Symbol:         "خودرو",
			InsCode:        "65883838195688438",
			CompanyName:    "ایران خودرو",
			Status:         "A",
			IsSuspended:    false,
			IsLockedQueue:  true, // Locked queue
			LastPrice:      3200,
			ClosePrice:     3200,
			YesterdayPrice: 3100,
			PriceChangePct: 3.23,
			CloseChangePct: 3.23,
			Volume:         5000000,
			Value:          16000000000, // 16B Rials
			TradesCount:    500,
			Metrics: map[string]float64{
				"pe_ratio":           -15.0,
				"roe_pct":            -8.0,
				"buyer_power_ratio":  0.85,
				"rsi_14":             55.0,
				"macd_hist":          -5.0,
				"volume_ratio":       0.4,
				"individual_net_vol": -2500000,
			},
		},
		{
			Symbol:         "شستا",
			InsCode:        "2400322364771558",
			CompanyName:    "سرمایه‌گذاری تامین اجتماعی",
			Status:         "ممنوع-متوقف",
			IsSuspended:    true, // Suspended
			LastPrice:      1420,
			ClosePrice:     1420,
			YesterdayPrice: 1420,
			PriceChangePct: 0.0,
			CloseChangePct: 0.0,
			Volume:         0,
			Value:          0,
			TradesCount:    0,
			Metrics: map[string]float64{
				"pe_ratio":           5.5,
				"roe_pct":            18.0,
				"buyer_power_ratio":  1.1,
				"rsi_14":             48.0,
				"macd_hist":          0.0,
				"volume_ratio":       0.0,
				"individual_net_vol": 0,
			},
		},
		{
			Symbol:          "تست_وارم‌آپ",
			InsCode:         "99999999999999999",
			CompanyName:     "شرکت تازه وارد",
			Status:          "A",
			IsSuspended:     false,
			IsLockedQueue:   false,
			LastPrice:       1000,
			ClosePrice:      1000,
			YesterdayPrice:  1000,
			Volume:          1000000,
			Value:           1000000000,
			TradesCount:     100,
			MissingOrWarmup: []string{"rsi_14", "pe_ratio"},
			Metrics: map[string]float64{
				"buyer_power_ratio": 1.0,
			},
		},
	}
}

func TestEngine_Filtering(t *testing.T) {
	engine := NewEngine()
	universe := sampleUniverse()

	t.Run("Excludes suspended and locked queue", func(t *testing.T) {
		cfg := ScreenerConfig{
			Name:                "تست توقف و صف",
			ExcludeSuspended:    true,
			ExcludeLockedQueues: true,
		}

		res, err := engine.Screen(universe, cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Universe is 5. شستا (suspended) and خودرو (locked queue) must be excluded.
		if res.TotalUniverseCount != 5 {
			t.Errorf("expected total 5, got %d", res.TotalUniverseCount)
		}
		if res.PassedCount != 3 {
			t.Errorf("expected 3 passed, got %d", res.PassedCount)
		}

		// Check exclusion reasons
		excludedSymbols := make(map[string]bool)
		for _, ex := range res.Excluded {
			excludedSymbols[ex.Symbol] = true
			if len(ex.Reasons) == 0 {
				t.Errorf("expected explicit reasons for %s", ex.Symbol)
			}
		}

		if !excludedSymbols["شستا"] {
			t.Errorf("expected شستا to be excluded")
		}
		if !excludedSymbols["خودرو"] {
			t.Errorf("expected خودرو to be excluded")
		}
	})

	t.Run("Filter by MinTradeValue and numerical operator", func(t *testing.T) {
		cfg := ScreenerConfig{
			Name:          "تست ارزش معاملات و P/E",
			MinTradeValue: 50000000000, // 50B Rials
			Filters: []FilterCriterion{
				{Field: "pe_ratio", Operator: OpBetween, Value: 5.0, Value2: 8.0},
			},
		}

		res, err := engine.Screen(universe, cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Only فولاد (6.2) and فملی (7.8) have value >= 50B and P/E between 5 and 8
		if res.PassedCount != 2 {
			t.Fatalf("expected 2 passed, got %d", res.PassedCount)
		}

		passedSymbols := map[string]bool{
			res.Results[0].Symbol: true,
			res.Results[1].Symbol: true,
		}
		if !passedSymbols["فولاد"] || !passedSymbols["فملی"] {
			t.Errorf("expected فولاد and فملی to pass, got %v", passedSymbols)
		}
	})

	t.Run("Missing or warmup metric exclusion", func(t *testing.T) {
		cfg := ScreenerConfig{
			Name: "تست فیلتر RSI",
			Filters: []FilterCriterion{
				{Field: "rsi_14", Operator: OpGT, Value: 30.0},
			},
		}

		res, err := engine.Screen(universe, cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// تست_وارم‌آپ has rsi_14 in MissingOrWarmup, must be excluded
		found := false
		for _, ex := range res.Excluded {
			if ex.Symbol == "تست_وارم‌آپ" {
				found = true
				if len(ex.Reasons) == 0 {
					t.Errorf("expected reason for warmup exclusion")
				}
			}
		}
		if !found {
			t.Errorf("expected تست_وارم‌آپ to be in excluded list")
		}
	})
}

func TestEngine_Ranking(t *testing.T) {
	engine := NewEngine()
	universe := sampleUniverse()

	t.Run("Multi-factor ranking with HigherIsBetter and LowerIsBetter", func(t *testing.T) {
		cfg := ScreenerConfig{
			Name:             "تست رتبه‌بندی ارزشی",
			ExcludeSuspended: true,
			Filters: []FilterCriterion{
				{Field: "pe_ratio", Operator: OpGT, Value: 0.0}, // Exclude negative P/E (خودرو)
			},
			Ranking: []RankingFactor{
				{Field: "roe_pct", Weight: 2.0, HigherIsBetter: true},
				{Field: "pe_ratio", Weight: 1.0, HigherIsBetter: false}, // Lower P/E gets higher score
			},
		}

		res, err := engine.Screen(universe, cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if res.PassedCount < 2 {
			t.Fatalf("expected at least 2 passed, got %d", res.PassedCount)
		}

		// Check rank 1 has highest composite score
		top := res.Results[0]
		if top.Rank != 1 {
			t.Errorf("expected top rank to be 1, got %d", top.Rank)
		}
		if top.CompositeScore <= 0 {
			t.Errorf("expected positive composite score, got %f", top.CompositeScore)
		}

		// Check breakdown transparency
		if len(top.FactorScores) != 2 {
			t.Errorf("expected 2 factor score breakdowns, got %d", len(top.FactorScores))
		}
		roeDetail, ok := top.FactorScores["roe_pct"]
		if !ok || roeDetail.Normalized < 0 || roeDetail.Normalized > 1.0 {
			t.Errorf("invalid roeDetail: %+v", roeDetail)
		}
	})

	t.Run("Determinism assertion", func(t *testing.T) {
		cfg := ScreenerConfig{
			Name: "تست قطعیت",
			Ranking: []RankingFactor{
				{Field: "buyer_power_ratio", Weight: 1.5, HigherIsBetter: true},
				{Field: "value", Weight: 1.0, HigherIsBetter: true},
			},
		}

		res1, err1 := engine.Screen(universe, cfg)
		res2, err2 := engine.Screen(universe, cfg)
		if err1 != nil || err2 != nil {
			t.Fatalf("unexpected errors: %v, %v", err1, err2)
		}

		if len(res1.Results) != len(res2.Results) {
			t.Fatalf("mismatched results length: %d vs %d", len(res1.Results), len(res2.Results))
		}

		for i := range res1.Results {
			r1 := res1.Results[i]
			r2 := res2.Results[i]
			if r1.Rank != r2.Rank || r1.Symbol != r2.Symbol || r1.CompositeScore != r2.CompositeScore {
				t.Fatalf("non-deterministic output at index %d: %+v vs %+v", i, r1, r2)
			}
		}
	})
}

func TestPresetStore_CRUD(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "screener_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store, err := NewPresetStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init PresetStore: %v", err)
	}

	// 1. Initial load should have 4 built-ins
	presets := store.List()
	if len(presets) < 4 {
		t.Fatalf("expected at least 4 built-in presets, got %d", len(presets))
	}

	// 2. Cannot delete built-in preset
	err = store.Delete("builtin_buyer_power_liquidity")
	if err == nil {
		t.Errorf("expected error deleting built-in preset, got nil")
	}

	// 3. Save a custom preset
	custom := Preset{
		Name:        "پریست سفارشی کاربر",
		Description: "تست فیلتر شخصی",
		Config: ScreenerConfig{
			Name:          "فیلتر شخصی",
			MinTradeValue: 1000000000,
			Filters: []FilterCriterion{
				{Field: "rsi_14", Operator: OpLT, Value: 30.0},
			},
		},
	}

	saved, err := store.Save(custom)
	if err != nil {
		t.Fatalf("failed to save custom preset: %v", err)
	}
	if saved.ID == "" || saved.IsBuiltin {
		t.Errorf("expected valid non-builtin ID, got %+v", saved)
	}

	// 4. Verify file was created on disk
	fp := filepath.Join(tempDir, "screener_presets.json")
	if _, err := os.Stat(fp); os.IsNotExist(err) {
		t.Fatalf("expected presets file to exist on disk at %s", fp)
	}

	// 5. Reload in new store instance
	store2, err := NewPresetStore(tempDir)
	if err != nil {
		t.Fatalf("failed to reload store: %v", err)
	}
	reloaded, found := store2.Get(saved.ID)
	if !found {
		t.Fatalf("expected to find saved preset after reload")
	}
	if reloaded.Name != custom.Name {
		t.Errorf("expected name %s, got %s", custom.Name, reloaded.Name)
	}

	// 6. Delete custom preset
	if err := store2.Delete(saved.ID); err != nil {
		t.Fatalf("failed to delete custom preset: %v", err)
	}
	_, foundAfterDelete := store2.Get(saved.ID)
	if foundAfterDelete {
		t.Errorf("expected preset to be deleted")
	}
}
