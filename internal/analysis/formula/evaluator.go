package formula

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"mcp-market/internal/analysis/features"
)

// EvalContext holds the execution environment for formula evaluation over a universe of symbols.
type EvalContext struct {
	Universe        map[string][]features.Bar        // symbol -> bars (chronologically sorted)
	Dates           []string                         // sorted chronological unique dates
	DateIndices     map[string]int                   // date string -> index in Dates
	Sectors         map[string]string                // symbol -> sector code (optional)
	FeatureRegistry *features.Registry
	featureCache    map[string]map[string][]*float64 // symbol -> featureID -> values (aligned to Dates)
}

// NewEvalContext initializes an EvalContext from a map of symbols and their bars.
func NewEvalContext(universe map[string][]features.Bar, sectors map[string]string, reg *features.Registry) (*EvalContext, error) {
	if len(universe) == 0 {
		return nil, errors.New("universe cannot be empty")
	}
	if reg == nil {
		reg = features.DefaultRegistry()
	}

	// 1. Collect and deduplicate dates
	seenDates := make(map[string]bool)
	for _, bars := range universe {
		for _, b := range bars {
			if b.Date != "" {
				seenDates[b.Date] = true
			}
		}
	}

	dates := make([]string, 0, len(seenDates))
	for d := range seenDates {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	dateIndices := make(map[string]int, len(dates))
	for i, d := range dates {
		dateIndices[d] = i
	}

	return &EvalContext{
		Universe:        universe,
		Dates:           dates,
		DateIndices:     dateIndices,
		Sectors:         sectors,
		FeatureRegistry: reg,
		featureCache:    make(map[string]map[string][]*float64),
	}, nil
}

// EvalUniverse evaluates the formula across all symbols in the context.
// Returns a map of symbol -> []*float64 (aligned to ctx.Dates).
func (ctx *EvalContext) EvalUniverse(f *Formula) (map[string][]*float64, error) {
	if f == nil || f.Root == nil {
		return nil, errors.New("formula or root node is nil")
	}
	return ctx.evalNode(f.Root)
}

// EvalSingleSymbol evaluates a formula for a single symbol over its bars.
func EvalSingleSymbol(f *Formula, bars []features.Bar, reg *features.Registry) ([]*float64, error) {
	if len(bars) == 0 {
		return nil, errors.New("bars slice is empty")
	}
	symbol := "SINGLE"
	universe := map[string][]features.Bar{symbol: bars}
	ctx, err := NewEvalContext(universe, nil, reg)
	if err != nil {
		return nil, err
	}

	resMap, err := ctx.EvalUniverse(f)
	if err != nil {
		return nil, err
	}

	res := resMap[symbol]
	if len(res) != len(bars) {
		// Align back to raw bars length if needed
		aligned := make([]*float64, len(bars))
		for i, b := range bars {
			if idx, ok := ctx.DateIndices[b.Date]; ok && idx < len(res) {
				aligned[i] = res[idx]
			}
		}
		return aligned, nil
	}
	return res, nil
}

func (ctx *EvalContext) evalNode(node Node) (map[string][]*float64, error) {
	numDates := len(ctx.Dates)

	switch n := node.(type) {
	case *ConstNode:
		res := make(map[string][]*float64, len(ctx.Universe))
		val := n.Value
		for sym := range ctx.Universe {
			series := make([]*float64, numDates)
			for t := 0; t < numDates; t++ {
				series[t] = &val
			}
			res[sym] = series
		}
		return res, nil

	case *FeatureNode:
		return ctx.getOrComputeFeature(n.Name)

	case *UnaryNode:
		argRes, err := ctx.evalNode(n.Arg)
		if err != nil {
			return nil, err
		}
		res := make(map[string][]*float64, len(ctx.Universe))
		for sym, series := range argRes {
			out := make([]*float64, numDates)
			for t := 0; t < numDates; t++ {
				if series[t] == nil {
					continue
				}
				v := *series[t]
				var evaluated *float64
				switch n.Op {
				case OpNeg:
					val := -v
					evaluated = &val
				case OpAbs:
					val := math.Abs(v)
					evaluated = &val
				case OpLog:
					if v > 0 {
						val := math.Log(v)
						evaluated = &val
					}
				case OpSqrt:
					if v >= 0 {
						val := math.Sqrt(v)
						evaluated = &val
					}
				case OpSign:
					var val float64
					if v > 0 {
						val = 1.0
					} else if v < 0 {
						val = -1.0
					}
					evaluated = &val
				}
				out[t] = sanitizeFloat(evaluated)
			}
			res[sym] = out
		}
		return res, nil

	case *BinaryNode:
		leftRes, err := ctx.evalNode(n.Left)
		if err != nil {
			return nil, err
		}
		rightRes, err := ctx.evalNode(n.Right)
		if err != nil {
			return nil, err
		}

		res := make(map[string][]*float64, len(ctx.Universe))
		for sym := range ctx.Universe {
			out := make([]*float64, numDates)
			lSeries := leftRes[sym]
			rSeries := rightRes[sym]
			for t := 0; t < numDates; t++ {
				if lSeries[t] == nil || rSeries[t] == nil {
					continue
				}
				l := *lSeries[t]
				r := *rSeries[t]
				var evaluated *float64

				switch n.Op {
				case OpAdd:
					val := l + r
					evaluated = &val
				case OpSub:
					val := l - r
					evaluated = &val
				case OpMul:
					val := l * r
					evaluated = &val
				case OpDiv:
					if math.Abs(r) > 1e-12 {
						val := l / r
						evaluated = &val
					}
				case OpGt:
					val := 0.0
					if l > r {
						val = 1.0
					}
					evaluated = &val
				case OpLt:
					val := 0.0
					if l < r {
						val = 1.0
					}
					evaluated = &val
				case OpGte:
					val := 0.0
					if l >= r {
						val = 1.0
					}
					evaluated = &val
				case OpLte:
					val := 0.0
					if l <= r {
						val = 1.0
					}
					evaluated = &val
				case OpEq:
					val := 0.0
					if math.Abs(l-r) < 1e-9 {
						val = 1.0
					}
					evaluated = &val
				case OpNeq:
					val := 0.0
					if math.Abs(l-r) >= 1e-9 {
						val = 1.0
					}
					evaluated = &val
				}
				out[t] = sanitizeFloat(evaluated)
			}
			res[sym] = out
		}
		return res, nil

	case *SeriesNode:
		argRes, err := ctx.evalNode(n.Arg)
		if err != nil {
			return nil, err
		}
		res := make(map[string][]*float64, len(ctx.Universe))
		w := n.Window

		for sym, series := range argRes {
			out := make([]*float64, numDates)
			for t := 0; t < numDates; t++ {
				switch n.Op {
				case OpLag:
					if t >= w {
						out[t] = series[t-w]
					}
				case OpDelta:
					if t >= w && series[t] != nil && series[t-w] != nil {
						diff := *series[t] - *series[t-w]
						out[t] = sanitizeFloat(&diff)
					}
				case OpRollingMean:
					if t >= w-1 {
						var sum float64
						hasNil := false
						for j := 0; j < w; j++ {
							if series[t-j] == nil {
								hasNil = true
								break
							}
							sum += *series[t-j]
						}
						if !hasNil {
							mean := sum / float64(w)
							out[t] = sanitizeFloat(&mean)
						}
					}
				case OpRollingStd:
					if t >= w-1 && w >= 2 {
						var sum float64
						hasNil := false
						for j := 0; j < w; j++ {
							if series[t-j] == nil {
								hasNil = true
								break
							}
							sum += *series[t-j]
						}
						if !hasNil {
							mean := sum / float64(w)
							var sumSq float64
							for j := 0; j < w; j++ {
								d := *series[t-j] - mean
								sumSq += d * d
							}
							std := math.Sqrt(sumSq / float64(w-1))
							out[t] = sanitizeFloat(&std)
						}
					}
				case OpRollingMin:
					if t >= w-1 {
						hasNil := false
						minVal := math.MaxFloat64
						for j := 0; j < w; j++ {
							if series[t-j] == nil {
								hasNil = true
								break
							}
							if *series[t-j] < minVal {
								minVal = *series[t-j]
							}
						}
						if !hasNil {
							out[t] = sanitizeFloat(&minVal)
						}
					}
				case OpRollingMax:
					if t >= w-1 {
						hasNil := false
						maxVal := -math.MaxFloat64
						for j := 0; j < w; j++ {
							if series[t-j] == nil {
								hasNil = true
								break
							}
							if *series[t-j] > maxVal {
								maxVal = *series[t-j]
							}
						}
						if !hasNil {
							out[t] = sanitizeFloat(&maxVal)
						}
					}
				}
			}
			res[sym] = out
		}
		return res, nil

	case *CrossSectionalNode:
		argRes, err := ctx.evalNode(n.Arg)
		if err != nil {
			return nil, err
		}

		res := make(map[string][]*float64, len(ctx.Universe))
		for sym := range ctx.Universe {
			res[sym] = make([]*float64, numDates)
		}

		// Deterministically ordered symbol list
		symbols := make([]string, 0, len(ctx.Universe))
		for sym := range ctx.Universe {
			symbols = append(symbols, sym)
		}
		sort.Strings(symbols)

		// Perform daily cross-sectional operations across all symbols at each date t
		for t := 0; t < numDates; t++ {
			type symbolVal struct {
				symbol string
				val    float64
				sector string
			}
			var valid []symbolVal
			for _, sym := range symbols {
				if argRes[sym][t] != nil {
					sec := ""
					if ctx.Sectors != nil {
						sec = ctx.Sectors[sym]
					}
					valid = append(valid, symbolVal{symbol: sym, val: *argRes[sym][t], sector: sec})
				}
			}

			if len(valid) == 0 {
				continue
			}

			switch n.Op {
			case OpRank:
				if len(valid) == 1 {
					half := 0.5
					res[valid[0].symbol][t] = &half
					continue
				}
				// Sort by value, tie-break deterministically by symbol
				sort.Slice(valid, func(i, j int) bool {
					if math.Abs(valid[i].val-valid[j].val) > 1e-12 {
						return valid[i].val < valid[j].val
					}
					return valid[i].symbol < valid[j].symbol
				})
				count := float64(len(valid))
				i := 0
				for i < len(valid) {
					j := i
					for j+1 < len(valid) && math.Abs(valid[j+1].val-valid[i].val) < 1e-12 {
						j++
					}
					var sumPos float64
					for k := i; k <= j; k++ {
						sumPos += float64(k)
					}
					avgPos := sumPos / float64(j-i+1)
					rank := avgPos / (count - 1.0)
					for k := i; k <= j; k++ {
						res[valid[k].symbol][t] = sanitizeFloat(&rank)
					}
					i = j + 1
				}

			case OpZScore:
				var sum float64
				for _, item := range valid {
					sum += item.val
				}
				mean := sum / float64(len(valid))
				var sumSq float64
				for _, item := range valid {
					d := item.val - mean
					sumSq += d * d
				}
				std := math.Sqrt(sumSq / float64(len(valid)))
				for _, item := range valid {
					if std > 1e-12 {
						z := (item.val - mean) / std
						res[item.symbol][t] = sanitizeFloat(&z)
					} else {
						zero := 0.0
						res[item.symbol][t] = &zero
					}
				}

			case OpWinsorize:
				// Winsorize at 5th and 95th percentiles
				sort.Slice(valid, func(i, j int) bool {
					return valid[i].val < valid[j].val
				})
				p05Idx := int(float64(len(valid)-1) * 0.05)
				p95Idx := int(float64(len(valid)-1) * 0.95)
				minV := valid[p05Idx].val
				maxV := valid[p95Idx].val
				for _, item := range valid {
					v := item.val
					if v < minV {
						v = minV
					} else if v > maxV {
						v = maxV
					}
					res[item.symbol][t] = sanitizeFloat(&v)
				}

			case OpNeutralize:
				if n.GroupBy == "sector" && ctx.Sectors != nil {
					// Group by sector
					sectorSums := make(map[string]float64)
					sectorCounts := make(map[string]int)
					for _, item := range valid {
						sectorSums[item.sector] += item.val
						sectorCounts[item.sector]++
					}
					for _, item := range valid {
						mean := sectorSums[item.sector] / float64(sectorCounts[item.sector])
						residual := item.val - mean
						res[item.symbol][t] = sanitizeFloat(&residual)
					}
				} else if n.GroupBy == "size" || n.GroupBy == "market_cap" || n.GroupBy == "sector_and_size" {
					// Group by market cap bucket
					type symCap struct {
						sym string
						cap float64
					}
					caps := make([]symCap, 0, len(valid))
					curDate := ctx.Dates[t]
					for _, item := range valid {
						var mc float64
						if bList, ok := ctx.Universe[item.symbol]; ok {
							for _, b := range bList {
								if b.Date == curDate {
									if b.SharesCount > 0 {
										mc = b.Close * float64(b.SharesCount)
									} else {
										mc = b.Close * 1e6
									}
									break
								}
							}
						}
						caps = append(caps, symCap{sym: item.symbol, cap: mc})
					}
					sort.Slice(caps, func(i, j int) bool {
						if math.Abs(caps[i].cap-caps[j].cap) > 1e-9 {
							return caps[i].cap < caps[j].cap
						}
						return caps[i].sym < caps[j].sym
					})
					sizeBucket := make(map[string]string, len(caps))
					nCaps := len(caps)
					for idx, sc := range caps {
						if idx < nCaps/3 {
							sizeBucket[sc.sym] = "small"
						} else if idx < (2*nCaps)/3 {
							sizeBucket[sc.sym] = "mid"
						} else {
							sizeBucket[sc.sym] = "large"
						}
					}
					groupKey := func(item symbolVal) string {
						if n.GroupBy == "sector_and_size" {
							return item.sector + "_" + sizeBucket[item.symbol]
						}
						return sizeBucket[item.symbol]
					}
					bucketSums := make(map[string]float64)
					bucketCounts := make(map[string]int)
					for _, item := range valid {
						key := groupKey(item)
						bucketSums[key] += item.val
						bucketCounts[key]++
					}
					for _, item := range valid {
						key := groupKey(item)
						mean := bucketSums[key] / float64(bucketCounts[key])
						residual := item.val - mean
						res[item.symbol][t] = sanitizeFloat(&residual)
					}
				} else {
					// Market neutralization (subtract overall market mean)
					var sum float64
					for _, item := range valid {
						sum += item.val
					}
					mean := sum / float64(len(valid))
					for _, item := range valid {
						residual := item.val - mean
						res[item.symbol][t] = sanitizeFloat(&residual)
					}
				}
			}
		}
		return res, nil

	case *ConditionalNode:
		if n.Op == OpIfElse {
			condRes, err := ctx.evalNode(n.Cond)
			if err != nil {
				return nil, err
			}
			thenRes, err := ctx.evalNode(n.Then)
			if err != nil {
				return nil, err
			}
			elseRes, err := ctx.evalNode(n.Else)
			if err != nil {
				return nil, err
			}

			res := make(map[string][]*float64, len(ctx.Universe))
			for sym := range ctx.Universe {
				out := make([]*float64, numDates)
				cSeries := condRes[sym]
				tSeries := thenRes[sym]
				eSeries := elseRes[sym]
				for t := 0; t < numDates; t++ {
					if cSeries[t] != nil {
						if *cSeries[t] > 0 {
							out[t] = tSeries[t]
						} else {
							out[t] = eSeries[t]
						}
					}
				}
				res[sym] = out
			}
			return res, nil
		} else if n.Op == OpClip {
			argRes, err := ctx.evalNode(n.Arg)
			if err != nil {
				return nil, err
			}
			minRes, err := ctx.evalNode(n.Min)
			if err != nil {
				return nil, err
			}
			maxRes, err := ctx.evalNode(n.Max)
			if err != nil {
				return nil, err
			}

			res := make(map[string][]*float64, len(ctx.Universe))
			for sym := range ctx.Universe {
				out := make([]*float64, numDates)
				aSeries := argRes[sym]
				minSeries := minRes[sym]
				maxSeries := maxRes[sym]
				for t := 0; t < numDates; t++ {
					if aSeries[t] != nil {
						val := *aSeries[t]
						if minSeries[t] != nil && val < *minSeries[t] {
							val = *minSeries[t]
						}
						if maxSeries[t] != nil && val > *maxSeries[t] {
							val = *maxSeries[t]
						}
						out[t] = sanitizeFloat(&val)
					}
				}
				res[sym] = out
			}
			return res, nil
		}
		return nil, fmt.Errorf("unsupported conditional operator: %s", n.Op)

	default:
		return nil, fmt.Errorf("unhandled AST node type: %T", node)
	}
}

func (ctx *EvalContext) getOrComputeFeature(featureID string) (map[string][]*float64, error) {
	numDates := len(ctx.Dates)
	res := make(map[string][]*float64, len(ctx.Universe))

	for sym, bars := range ctx.Universe {
		// Check cache
		if ctx.featureCache[sym] == nil {
			ctx.featureCache[sym] = make(map[string][]*float64)
		}
		if cached, ok := ctx.featureCache[sym][featureID]; ok {
			res[sym] = cached
			continue
		}

		// Compute feature on symbol bars
		computed, err := ctx.FeatureRegistry.Compute(featureID, bars)
		if err != nil {
			// Try dynamic resolution
			if def, ok := ctx.FeatureRegistry.ResolveOrGenerate(featureID); ok {
				computed = def.Compute(bars)
			} else {
				return nil, fmt.Errorf("feature computation failed for %s (%s): %w", featureID, sym, err)
			}
		}

		// Align computed values with ctx.Dates
		aligned := make([]*float64, numDates)
		for bIdx, b := range bars {
			if dIdx, ok := ctx.DateIndices[b.Date]; ok && bIdx < len(computed) {
				aligned[dIdx] = computed[bIdx]
			}
		}

		ctx.featureCache[sym][featureID] = aligned
		res[sym] = aligned
	}

	return res, nil
}

func sanitizeFloat(v *float64) *float64 {
	if v == nil {
		return nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) {
		return nil
	}
	return v
}
