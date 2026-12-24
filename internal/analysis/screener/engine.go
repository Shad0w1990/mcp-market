package screener

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	DefaultStatutoryDisclaimer = "کلیه محاسبات غربالگری و رتبه‌بندی صرفاً تحلیلی، گذشته‌نگر و بر مبنای معیارهای عددی صریح کاربر بوده و به هیچ عنوان سیگنال خرید/فروش، هدف قیمتی یا توصیه سرمایه‌گذاری محسوب نمی‌شوند."
)

// Engine executes deterministic screening and transparent multi-factor ranking.
type Engine struct{}

// NewEngine creates a new screener engine instance.
func NewEngine() *Engine {
	return &Engine{}
}

// Screen evaluates a target universe against filter criteria and generates ranked results.
func (e *Engine) Screen(universe []SymbolData, cfg ScreenerConfig) (*ScreeningResult, error) {
	now := time.Now().UTC()
	var passed []SymbolData
	var excluded []ExcludedSymbol

	// 1. Filtering & Exclusion Pass
	for _, sym := range universe {
		var reasons []string

		// Check suspension rule
		if cfg.ExcludeSuspended {
			if sym.IsSuspended || isStatusSuspended(sym.Status) {
				reasons = append(reasons, fmt.Sprintf("نماد در وضعیت متوقف یا ممنوع معامله قرار دارد (وضعیت: %s)", sym.Status))
			}
		}

		// Check locked queue rule
		if cfg.ExcludeLockedQueues && sym.IsLockedQueue {
			reasons = append(reasons, "نماد دارای صف قفل خرید یا فروش فاقد حجم معامله است")
		}

		// Check minimum liquidity / trade value
		if cfg.MinTradeValue > 0 && sym.Value < cfg.MinTradeValue {
			reasons = append(reasons, fmt.Sprintf("ارزش معاملات (%.0f ریال) کمتر از حداقل آستانه تعیین‌شده (%.0f ریال) است", sym.Value, cfg.MinTradeValue))
		}

		// Evaluate individual filter criteria
		for _, filter := range cfg.Filters {
			field := strings.ToLower(strings.TrimSpace(filter.Field))
			if field == "" {
				continue
			}

			// Check if field is listed as warmup or missing
			if isFieldMissingOrWarmup(sym.MissingOrWarmup, field) {
				reasons = append(reasons, fmt.Sprintf("معیار «%s» به دلیل عدم تکمیل دوره محاسباتی (Warmup) یا نبود داده منبع در دسترس نیست", filter.Field))
				continue
			}

			// Extract value
			numVal, strVal, exists := extractMetricValue(sym, field)
			if !exists {
				reasons = append(reasons, fmt.Sprintf("معیار «%s» برای نماد مقداردهی نشده است", filter.Field))
				continue
			}

			// Check operator
			if filter.StringValue != "" || strVal != "" {
				// String comparison
				target := strings.ToLower(strings.TrimSpace(filter.StringValue))
				actual := strings.ToLower(strings.TrimSpace(strVal))
				match := false
				if filter.Operator == OpEQ && actual == target {
					match = true
				} else if filter.Operator == OpNEQ && actual != target {
					match = true
				}
				if !match {
					reasons = append(reasons, fmt.Sprintf("معیار متنی %s (مقدار: «%s») با شرط «%s %s» تطابق ندارد", filter.Field, strVal, filter.Operator, filter.StringValue))
				}
			} else {
				// Numerical comparison
				if math.IsNaN(numVal) || math.IsInf(numVal, 0) {
					reasons = append(reasons, fmt.Sprintf("معیار عددی «%s» نامعتبر است (NaN/Inf)", filter.Field))
					continue
				}

				pass := evaluateNumericalFilter(numVal, filter)
				if !pass {
					if filter.Operator == OpBetween {
						reasons = append(reasons, fmt.Sprintf("معیار %s (مقدار: %.2f) در بازه [%.2f, %.2f] قرار نگرفت", filter.Field, numVal, filter.Value, filter.Value2))
					} else {
						reasons = append(reasons, fmt.Sprintf("معیار %s (مقدار: %.2f) شرط %s %.2f را ارضا نکرد", filter.Field, numVal, filter.Operator, filter.Value))
					}
				}
			}
		}

		if len(reasons) > 0 {
			excluded = append(excluded, ExcludedSymbol{
				Symbol:      sym.Symbol,
				CompanyName: sym.CompanyName,
				Reasons:     reasons,
			})
		} else {
			passed = append(passed, sym)
		}
	}

	// 2. Ranking Pass
	ranked := e.rankSymbols(passed, cfg.Ranking, cfg.Normalization)
	if cfg.TopN > 0 && len(ranked) > cfg.TopN {
		ranked = ranked[:cfg.TopN]
	}

	return &ScreeningResult{
		Timestamp:           now,
		TotalUniverseCount:  len(universe),
		PassedCount:         len(passed),
		ExcludedCount:       len(excluded),
		Results:             ranked,
		Excluded:            excluded,
		ConfigUsed:          cfg,
		StatutoryDisclaimer: DefaultStatutoryDisclaimer,
	}, nil
}

// rankSymbols computes factor normalization (minmax, winsorized 5-95%, or percentile rank)
// and composite scores over each symbol's available (non-missing) factors.
func (e *Engine) rankSymbols(passed []SymbolData, factors []RankingFactor, normMode string) []RankedSymbol {
	if len(passed) == 0 {
		return []RankedSymbol{}
	}

	mode := strings.ToLower(strings.TrimSpace(normMode))
	if mode == "" {
		mode = "minmax"
	}

	// If no ranking factors specified, fallback to ranking by trade value descending
	activeFactors := factors
	if len(activeFactors) == 0 {
		activeFactors = []RankingFactor{
			{Field: "value", Weight: 1.0, HigherIsBetter: true},
		}
	}

	// Prepare data storage per symbol
	type intermediateScore struct {
		sym            SymbolData
		factorDetails  map[string]FactorScoreDetail
		missingFactors []string
		availableW     float64
		composite      float64
	}

	intermediates := make([]intermediateScore, len(passed))
	for i, s := range passed {
		intermediates[i] = intermediateScore{
			sym:           s,
			factorDetails: make(map[string]FactorScoreDetail),
		}
	}

	configuredTotalW := 0.0
	for _, factor := range activeFactors {
		field := strings.ToLower(strings.TrimSpace(factor.Field))
		weight := math.Abs(factor.Weight)
		if field == "" || weight == 0 {
			continue
		}
		configuredTotalW += weight

		validIdx := make([]int, 0, len(intermediates))
		validVals := make([]float64, 0, len(intermediates))
		rawByIdx := make([]float64, len(intermediates))
		hasVal := make([]bool, len(intermediates))

		for i := range intermediates {
			if isFieldMissingOrWarmup(intermediates[i].sym.MissingOrWarmup, field) {
				continue
			}
			v, _, exists := extractMetricValue(intermediates[i].sym, field)
			if !exists || math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			rawByIdx[i] = v
			hasVal[i] = true
			validIdx = append(validIdx, i)
			validVals = append(validVals, v)
		}

		// Record missing factors without inventing a fake 0.0 score.
		for i := range intermediates {
			if !hasVal[i] {
				intermediates[i].missingFactors = append(intermediates[i].missingFactors, field)
			}
		}
		if len(validIdx) == 0 {
			continue
		}

		sorted := append([]float64(nil), validVals...)
		sort.Float64s(sorted)

		minVal := sorted[0]
		maxVal := sorted[len(sorted)-1]
		if mode == "winsorized" && len(sorted) >= 4 {
			minVal = linearQuantile(sorted, 0.05)
			maxVal = linearQuantile(sorted, 0.95)
		}

		for _, i := range validIdx {
			val := rawByIdx[i]
			var normalized float64
			switch {
			case maxVal == minVal:
				normalized = 0.5
			case mode == "percentile":
				normalized = percentileRank(sorted, val)
				if !factor.HigherIsBetter {
					normalized = 1.0 - normalized
				}
			default:
				clipped := val
				if mode == "winsorized" {
					if clipped < minVal {
						clipped = minVal
					} else if clipped > maxVal {
						clipped = maxVal
					}
				}
				ratio := (clipped - minVal) / (maxVal - minVal)
				if factor.HigherIsBetter {
					normalized = ratio
				} else {
					normalized = 1.0 - ratio
				}
			}

			if normalized < 0.0 {
				normalized = 0.0
			} else if normalized > 1.0 {
				normalized = 1.0
			}

			weightedScore := normalized * weight
			intermediates[i].availableW += weight
			intermediates[i].factorDetails[field] = FactorScoreDetail{
				Field:          field,
				RawValue:       val,
				Normalized:     normalized,
				Weight:         weight,
				WeightedScore:  weightedScore,
				HigherIsBetter: factor.HigherIsBetter,
			}
		}
	}

	if configuredTotalW == 0 {
		configuredTotalW = 1.0
	}

	// Calculate final composite score over available weights (missing factors excluded).
	for i := range intermediates {
		if intermediates[i].availableW <= 0 {
			intermediates[i].composite = 0
			continue
		}
		sumWeighted := 0.0
		for _, det := range intermediates[i].factorDetails {
			sumWeighted += det.WeightedScore
		}
		intermediates[i].composite = sumWeighted / intermediates[i].availableW
	}

	// Deterministic Sort:
	// 1. Composite score descending
	// 2. Trade value descending
	// 3. Symbol ascending (alphabetical tie-breaker)
	sort.Slice(intermediates, func(i, j int) bool {
		if math.Abs(intermediates[i].composite-intermediates[j].composite) > 1e-9 {
			return intermediates[i].composite > intermediates[j].composite
		}
		if intermediates[i].sym.Value != intermediates[j].sym.Value {
			return intermediates[i].sym.Value > intermediates[j].sym.Value
		}
		return intermediates[i].sym.Symbol < intermediates[j].sym.Symbol
	})

	// Build ranked outputs
	results := make([]RankedSymbol, len(intermediates))
	for rankIdx, item := range intermediates {
		rawSnap := make(map[string]float64)
		for k, v := range item.sym.Metrics {
			rawSnap[k] = v
		}
		rawSnap["last_price"] = item.sym.LastPrice
		rawSnap["close_price"] = item.sym.ClosePrice
		rawSnap["yesterday_price"] = item.sym.YesterdayPrice
		rawSnap["price_change_pct"] = item.sym.PriceChangePct
		rawSnap["close_change_pct"] = item.sym.CloseChangePct
		rawSnap["volume"] = float64(item.sym.Volume)
		rawSnap["value"] = item.sym.Value
		rawSnap["trades_count"] = float64(item.sym.TradesCount)

		coverage := math.Round((item.availableW/configuredTotalW)*10000) / 10000
		results[rankIdx] = RankedSymbol{
			Rank:           rankIdx + 1,
			Symbol:         item.sym.Symbol,
			InsCode:        item.sym.InsCode,
			CompanyName:    item.sym.CompanyName,
			Status:         item.sym.Status,
			LastPrice:      item.sym.LastPrice,
			PriceChangePct: item.sym.PriceChangePct,
			TradeValue:     item.sym.Value,
			CompositeScore: math.Round(item.composite*10000) / 10000,
			FactorCoverage: coverage,
			MissingFactors: item.missingFactors,
			FactorScores:   item.factorDetails,
			RawMetrics:     rawSnap,
		}
	}

	return results
}

func linearQuantile(sorted []float64, q float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 || q <= 0 {
		return sorted[0]
	}
	if q >= 1 {
		return sorted[n-1]
	}
	pos := q * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (pos-float64(lo))*(sorted[hi]-sorted[lo])
}

func percentileRank(sorted []float64, val float64) float64 {
	n := len(sorted)
	if n <= 1 {
		return 0.5
	}
	less := 0
	equal := 0
	for _, x := range sorted {
		if x < val {
			less++
		} else if x == val {
			equal++
		} else {
			break
		}
	}
	return (float64(less) + 0.5*float64(maxInt(equal-1, 0))) / float64(n-1)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// evaluateNumericalFilter checks a number against a criterion operator.
func evaluateNumericalFilter(val float64, filter FilterCriterion) bool {
	switch filter.Operator {
	case OpGT:
		return val > filter.Value
	case OpGTE:
		return val >= filter.Value
	case OpLT:
		return val < filter.Value
	case OpLTE:
		return val <= filter.Value
	case OpEQ:
		return math.Abs(val-filter.Value) < 1e-6
	case OpNEQ:
		return math.Abs(val-filter.Value) >= 1e-6
	case OpBetween:
		minV := math.Min(filter.Value, filter.Value2)
		maxV := math.Max(filter.Value, filter.Value2)
		return val >= minV && val <= maxV
	default:
		return false
	}
}

// extractMetricValue inspects built-in fields and metric maps.
func extractMetricValue(sym SymbolData, field string) (float64, string, bool) {
	switch field {
	case "last_price":
		return sym.LastPrice, "", true
	case "close_price":
		return sym.ClosePrice, "", true
	case "yesterday_price":
		return sym.YesterdayPrice, "", true
	case "price_change_pct":
		return sym.PriceChangePct, "", true
	case "close_change_pct":
		return sym.CloseChangePct, "", true
	case "volume":
		return float64(sym.Volume), "", true
	case "value", "trade_value":
		return sym.Value, "", true
	case "trades_count":
		return float64(sym.TradesCount), "", true
	case "status":
		return 0, sym.Status, true
	case "is_suspended":
		if sym.IsSuspended {
			return 1, "true", true
		}
		return 0, "false", true
	case "is_locked_queue":
		if sym.IsLockedQueue {
			return 1, "true", true
		}
		return 0, "false", true
	}

	// Check Metrics map
	if sym.Metrics != nil {
		if val, ok := sym.Metrics[field]; ok {
			return val, "", true
		}
	}

	// Check StringMetrics map
	if sym.StringMetrics != nil {
		if sVal, ok := sym.StringMetrics[field]; ok {
			return 0, sVal, true
		}
	}

	return 0, "", false
}

func isFieldMissingOrWarmup(missingList []string, field string) bool {
	for _, m := range missingList {
		if strings.EqualFold(strings.TrimSpace(m), field) {
			return true
		}
	}
	return false
}

func isStatusSuspended(status string) bool {
	s := strings.TrimSpace(status)
	if s == "" {
		return false
	}
	// "I" in TSETMC means suspended / inactive. "A" means active / allowed.
	if strings.EqualFold(s, "I") {
		return true
	}
	if strings.Contains(s, "متوقف") || strings.Contains(s, "ممنوع") || strings.Contains(s, "تعلیق") {
		return true
	}
	return false
}
