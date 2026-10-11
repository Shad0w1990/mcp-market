package research

import (
	"errors"
	"fmt"
	"sort"

	"mcp-market/internal/analysis/backtest"
)

// WalkForwardConfig specifies window sizes and financial constraints for Walk-Forward analysis.
type WalkForwardConfig struct {
	TrainWindowDays int               `json:"train_window_days"` // In-Sample optimization/calibration window (e.g. 60 days)
	TestWindowDays  int               `json:"test_window_days"`  // Out-of-Sample validation window (e.g. 20 days)
	StepDays        int               `json:"step_days"`         // Rolling step (e.g. 20 days)
	FeeModel        backtest.FeeModel `json:"fee_model"`
	InitialCapital  float64           `json:"initial_capital"`
	MaxPositions    int               `json:"max_positions"`
}

// DefaultWalkForwardConfig returns standard TSE parameters for 3-month rolling walk-forward analysis.
func DefaultWalkForwardConfig() WalkForwardConfig {
	return WalkForwardConfig{
		TrainWindowDays: 60,
		TestWindowDays:  20,
		StepDays:        20,
		FeeModel:        backtest.DefaultFeeModel(),
		InitialCapital:  1_000_000_000,
		MaxPositions:    5,
	}
}

// WalkForwardWindowResult records comparative In-Sample vs Out-of-Sample metrics for a specific window.
type WalkForwardWindowResult struct {
	WindowIndex        int                         `json:"window_index"`
	TrainStartDate     string                      `json:"train_start_date"`
	TrainEndDate       string                      `json:"train_end_date"`
	TestStartDate      string                      `json:"test_start_date"`
	TestEndDate        string                      `json:"test_end_date"`
	TrainMetrics       backtest.PerformanceMetrics `json:"train_metrics"`
	TestMetrics        backtest.PerformanceMetrics `json:"test_metrics"`
	DegradationRatio   float64                     `json:"degradation_ratio"` // Test Sharpe / Train Sharpe
	OutSampleReturnPct float64                     `json:"out_sample_return_pct"`
	BenchmarkReturnPct float64                     `json:"benchmark_return_pct"`
	ExcessReturnPct    float64                     `json:"excess_return_pct"`
}

// WalkForwardResult encapsulates the comprehensive multi-window Walk-Forward verification report.
type WalkForwardResult struct {
	HypothesisID              string                    `json:"hypothesis_id"`
	HypothesisTitle           string                    `json:"hypothesis_title"`
	Config                    WalkForwardConfig         `json:"config"`
	Windows                   []WalkForwardWindowResult `json:"windows"`
	OverallTrainSharpe        float64                   `json:"overall_train_sharpe"`
	OverallTestSharpe         float64                   `json:"overall_test_sharpe"`
	OverallTestReturnPct      float64                   `json:"overall_test_return_pct"`
	OverallBenchmarkReturnPct float64                   `json:"overall_benchmark_return_pct"`
	OverallExcessReturnPct    float64                   `json:"overall_excess_return_pct"`
	EfficiencyRatio           float64                   `json:"efficiency_ratio"` // Walk-Forward Efficiency (WFE)
	StabilityScore            float64                   `json:"stability_score"`  // Consistency ratio (0.0 to 1.0)
	OverfittingRisk           string                    `json:"overfitting_risk"` // "LOW", "MODERATE", "HIGH"
	DriftWarning              bool                      `json:"drift_warning"`
	StatutoryDisclaimer       string                    `json:"statutory_disclaimer"`
}

const StatutoryResearchDisclaimer = "کلیه تحلیل‌های پیشرو (Walk-Forward Optimization)، ضرایب پایداری و نسبت‌های کارایی صرفاً ابزارهای پژوهشی جهت بررسی عدم برازش بیش‌ازحد (Overfitting) در استراتژی‌های کمی بوده و به هیچ وجه تضمین‌کننده سودآوری آتی یا توصیه سرمایه‌گذاری تلقی نمی‌شوند. فعال‌سازی نهایی استراتژی در محیط واقعی منحصراً نیازمند تأیید دستی و رسمی مالک سیستم است."

// WalkForwardRunner executes rolling In-Sample vs Out-of-Sample tests.
type WalkForwardRunner struct {
	engine *backtest.BacktestEngine
}

// NewWalkForwardRunner constructs a WalkForwardRunner.
func NewWalkForwardRunner(feeModel backtest.FeeModel) *WalkForwardRunner {
	return &WalkForwardRunner{
		engine: backtest.NewBacktestEngine(feeModel),
	}
}

// Run executes the complete Walk-Forward analysis across chronological market bars.
func (r *WalkForwardRunner) Run(
	cfg WalkForwardConfig,
	hypothesis *ResearchHypothesis,
	universe map[string][]backtest.DailyBar,
	strat backtest.Strategy,
) (*WalkForwardResult, error) {
	if cfg.TrainWindowDays <= 0 {
		cfg.TrainWindowDays = 60
	}
	if cfg.TestWindowDays <= 0 {
		cfg.TestWindowDays = 20
	}
	if cfg.StepDays <= 0 {
		cfg.StepDays = 20
	}
	if cfg.InitialCapital <= 0 {
		cfg.InitialCapital = 1_000_000_000
	}
	if cfg.MaxPositions <= 0 {
		cfg.MaxPositions = 5
	}

	// 1. Gather all unique chronological dates
	dateSet := make(map[string]bool)
	for _, bars := range universe {
		for _, b := range bars {
			dateSet[b.Date] = true
		}
	}

	var allDates []string
	for d := range dateSet {
		allDates = append(allDates, d)
	}
	sort.Strings(allDates)

	totalDays := len(allDates)
	minRequired := cfg.TrainWindowDays + cfg.TestWindowDays
	if totalDays < minRequired {
		return nil, fmt.Errorf("insufficient total trading dates for walk-forward (minimum %d days required, got %d)", minRequired, totalDays)
	}

	var windows []WalkForwardWindowResult
	windowIdx := 0

	var sumTrainSharpe, sumTestSharpe float64
	var sumTestReturn, sumBmReturn float64
	positiveExcessCount := 0

	// 2. Iterate sliding windows
	for startIdx := 0; startIdx+cfg.TrainWindowDays+cfg.TestWindowDays <= totalDays; startIdx += cfg.StepDays {
		windowIdx++

		trainStart := allDates[startIdx]
		trainEnd := allDates[startIdx+cfg.TrainWindowDays-1]

		testStart := allDates[startIdx+cfg.TrainWindowDays]
		testEnd := allDates[startIdx+cfg.TrainWindowDays+cfg.TestWindowDays-1]

		// Execute In-Sample (Train) backtest
		trainReq := backtest.BacktestRequest{
			StrategyID:        strat.ID(),
			InitialCapital:    cfg.InitialCapital,
			StartDate:         trainStart,
			EndDate:           trainEnd,
			FeeModel:          cfg.FeeModel,
			MaxPositions:      cfg.MaxPositions,
			AllocationPct:     1.0 / float64(cfg.MaxPositions),
			EnforceLimitLocks: true,
			EnforceSuspension: true,
			Parameters:        hypothesis.Parameters,
		}

		trainRes, err := r.engine.Run(trainReq, universe, strat)
		if err != nil {
			return nil, fmt.Errorf("train window %d failed: %w", windowIdx, err)
		}

		// Execute Out-of-Sample (Test) backtest
		testReq := backtest.BacktestRequest{
			StrategyID:        strat.ID(),
			InitialCapital:    cfg.InitialCapital,
			StartDate:         testStart,
			EndDate:           testEnd,
			FeeModel:          cfg.FeeModel,
			MaxPositions:      cfg.MaxPositions,
			AllocationPct:     1.0 / float64(cfg.MaxPositions),
			EnforceLimitLocks: true,
			EnforceSuspension: true,
			Parameters:        hypothesis.Parameters,
		}

		testRes, err := r.engine.Run(testReq, universe, strat)
		if err != nil {
			return nil, fmt.Errorf("test window %d failed: %w", windowIdx, err)
		}

		// Calculate Degradation Ratio (Test Sharpe / Train Sharpe)
		degRatio := 1.0
		if trainRes.Metrics.SharpeRatio > 0.05 {
			degRatio = testRes.Metrics.SharpeRatio / trainRes.Metrics.SharpeRatio
		} else if testRes.Metrics.SharpeRatio <= 0 {
			degRatio = 0.0
		}

		excessRet := testRes.Metrics.TotalReturnPct - testRes.Metrics.BenchmarkReturnPct
		if excessRet > 0 {
			positiveExcessCount++
		}

		sumTrainSharpe += trainRes.Metrics.SharpeRatio
		sumTestSharpe += testRes.Metrics.SharpeRatio
		sumTestReturn += testRes.Metrics.TotalReturnPct
		sumBmReturn += testRes.Metrics.BenchmarkReturnPct

		windows = append(windows, WalkForwardWindowResult{
			WindowIndex:        windowIdx,
			TrainStartDate:     trainStart,
			TrainEndDate:       trainEnd,
			TestStartDate:      testStart,
			TestEndDate:        testEnd,
			TrainMetrics:       trainRes.Metrics,
			TestMetrics:        testRes.Metrics,
			DegradationRatio:   degRatio,
			OutSampleReturnPct: testRes.Metrics.TotalReturnPct,
			BenchmarkReturnPct: testRes.Metrics.BenchmarkReturnPct,
			ExcessReturnPct:    excessRet,
		})
	}

	if len(windows) == 0 {
		return nil, errors.New("zero walk-forward windows were generated")
	}

	numW := float64(len(windows))
	overallTrainSharpe := sumTrainSharpe / numW
	overallTestSharpe := sumTestSharpe / numW
	overallTestReturn := sumTestReturn / numW
	overallBmReturn := sumBmReturn / numW
	overallExcess := overallTestReturn - overallBmReturn

	// Walk-Forward Efficiency (WFE = Out-of-Sample Return / In-Sample Return)
	wfe := 1.0
	if overallTrainSharpe > 0.05 {
		wfe = overallTestSharpe / overallTrainSharpe
	}

	stability := float64(positiveExcessCount) / numW

	// Overfitting Risk Classification
	overfittingRisk := "LOW"
	if wfe < 0.25 || stability < 0.40 {
		overfittingRisk = "HIGH"
	} else if wfe < 0.50 || stability < 0.60 {
		overfittingRisk = "MODERATE"
	}

	// Drift warning if latest window had negative degradation and negative excess
	driftWarning := false
	if len(windows) > 0 {
		lastW := windows[len(windows)-1]
		if lastW.ExcessReturnPct < -2.0 && lastW.DegradationRatio < 0.2 {
			driftWarning = true
		}
	}

	return &WalkForwardResult{
		HypothesisID:              hypothesis.ID,
		HypothesisTitle:           hypothesis.Title,
		Config:                    cfg,
		Windows:                   windows,
		OverallTrainSharpe:        overallTrainSharpe,
		OverallTestSharpe:         overallTestSharpe,
		OverallTestReturnPct:      overallTestReturn,
		OverallBenchmarkReturnPct: overallBmReturn,
		OverallExcessReturnPct:    overallExcess,
		EfficiencyRatio:           wfe,
		StabilityScore:            stability,
		OverfittingRisk:           overfittingRisk,
		DriftWarning:              driftWarning,
		StatutoryDisclaimer:       StatutoryResearchDisclaimer,
	}, nil
}
