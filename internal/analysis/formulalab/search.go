package formulalab

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"sort"
	"sync"

	"mcp-market/internal/analysis/formula"
)

// SearchConfig defines search parameters for deterministic formula discovery.
type SearchConfig struct {
	Seed          int64 `json:"seed"`           // Fixed PRNG seed for deterministic discovery
	MaxCandidates int   `json:"max_candidates"` // Total candidate formulas to explore
	MaxDepth      int   `json:"max_depth"`      // Maximum AST depth for generator
	TopK          int   `json:"top_k"`          // Number of top performers to retain
	NumWorkers    int   `json:"num_workers"`    // Worker concurrency limit (capped at CPU cores)
}

// DefaultSearchConfig returns standard balanced search parameters.
func DefaultSearchConfig() SearchConfig {
	return SearchConfig{
		Seed:          1337,
		MaxCandidates: 30,
		MaxDepth:      3,
		TopK:          5,
		NumWorkers:    runtime.NumCPU(),
	}
}

// SearchEngine executes bounded deterministic formula search.
type SearchEngine struct {
	config    SearchConfig
	evaluator *LabEvaluator
}

// NewSearchEngine creates a new deterministic SearchEngine.
func NewSearchEngine(cfg SearchConfig, eval *LabEvaluator) *SearchEngine {
	if cfg.NumWorkers <= 0 {
		cfg.NumWorkers = runtime.NumCPU()
	}
	if cfg.TopK <= 0 {
		cfg.TopK = 5
	}
	if cfg.MaxCandidates <= 0 {
		cfg.MaxCandidates = 30
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = 3
	}

	return &SearchEngine{
		config:    cfg,
		evaluator: eval,
	}
}

// Run executes the search and returns sorted candidates by penalized ICIR.
func (se *SearchEngine) Run(ctx context.Context) ([]Candidate, error) {
	// 1. Generate candidate formulas deterministically
	formulas := se.generateFormulas()

	// 2. Evaluate candidates concurrently over worker pool
	type evalJob struct {
		f *formula.Formula
	}
	type evalResult struct {
		cand Candidate
		err  error
	}

	jobs := make(chan evalJob, len(formulas))
	results := make(chan evalResult, len(formulas))

	var wg sync.WaitGroup
	workers := se.config.NumWorkers
	if workers > len(formulas) {
		workers = len(formulas)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
					res, err := se.evaluator.EvaluateTraining(job.f)
					if err != nil {
						results <- evalResult{err: err}
					} else {
						results <- evalResult{cand: Candidate{Formula: job.f, Result: res}}
					}
				}
			}
		}()
	}

	for _, f := range formulas {
		jobs <- evalJob{f: f}
	}
	close(jobs)

	wg.Wait()
	close(results)

	var evaluated []Candidate
	for r := range results {
		if r.err == nil && r.cand.Result != nil {
			evaluated = append(evaluated, r.cand)
		}
	}

	if len(evaluated) == 0 {
		return nil, fmt.Errorf("no formulas successfully evaluated out of %d candidates", len(formulas))
	}

	// Recompute Deflated Sharpe Ratio using actual multiple-testing trial count and cross-trial ICIR variance
	numTrials := len(evaluated)
	if numTrials > 1 {
		icirs := make([]float64, numTrials)
		for i, c := range evaluated {
			icirs[i] = c.Result.PrimaryICIR
		}
		_, stdICIR := CalculateMeanStd(icirs)
		varSharpe := stdICIR * stdICIR
		if varSharpe <= 1e-12 {
			varSharpe = 1.0
		}
		for _, c := range evaluated {
			pStats := c.Result.Horizons[c.Result.PrimaryHorizon]
			c.Result.DeflatedSharpe = CalculateDeflatedSharpe(
				c.Result.PrimaryICIR,
				numTrials,
				varSharpe,
				0.0,
				3.0,
				pStats.ValidDaysCount,
			)
		}
	}

	// 3. Sort candidates by PenalizedScore descending with deterministic tie-breaking
	sort.Slice(evaluated, func(i, j int) bool {
		diff := evaluated[i].Result.PenalizedScore - evaluated[j].Result.PenalizedScore
		if math.Abs(diff) > 1e-9 {
			return evaluated[i].Result.PenalizedScore > evaluated[j].Result.PenalizedScore
		}
		return evaluated[i].Formula.Root.String() < evaluated[j].Formula.Root.String()
	})

	topK := se.config.TopK
	if topK > len(evaluated) {
		topK = len(evaluated)
	}
	topCandidates := evaluated[:topK]

	// 4. Evaluate single best candidate on Hold-out dataset
	if len(topCandidates) > 0 && !se.evaluator.dataset.HoldoutSealed {
		best := &topCandidates[0]
		hStats, err := se.evaluator.EvaluateHoldout(best.Formula)
		if err == nil && hStats != nil {
			best.Result.HoldoutStats = hStats
			// Holdout passes if holdout ICIR has same direction and is positive (> 0.05)
			best.Result.HoldoutPassed = hStats.MeanIC > 0.05
		}
	}

	return topCandidates, nil
}

func (se *SearchEngine) generateFormulas() []*formula.Formula {
	rng := rand.New(rand.NewSource(se.config.Seed))

	featurePool := []string{
		"sma_20", "wma_20", "reg_slope_20", "rsi_14", "atr_14",
		"vol_ratio_20", "vol_zscore_20", "buyer_power_ratio", "net_individual_volume",
		"pe_raw", "pb_raw", "roe", "debt_to_assets", "current_ratio", "operating_margin",
	}

	seen := make(map[string]bool)
	var formulas []*formula.Formula

	addFormula := func(f *formula.Formula) {
		str := f.Root.String()
		if !seen[str] {
			seen[str] = true
			formulas = append(formulas, f)
		}
	}

	// 1. Base single-feature ranked formulas
	for i, feat := range featurePool {
		f := &formula.Formula{
			ID:   fmt.Sprintf("cand_base_%d", i+1),
			Name: fmt.Sprintf("Ranked %s", feat),
			Root: &formula.CrossSectionalNode{
				Op:  formula.OpRank,
				Arg: &formula.FeatureNode{Name: feat},
			},
		}
		addFormula(f)
	}

	// 2. Multi-factor and neutralized combinations
	binaryOps := []formula.BinaryOp{formula.OpAdd, formula.OpSub, formula.OpMul}
	for len(formulas) < se.config.MaxCandidates {
		f1 := featurePool[rng.Intn(len(featurePool))]
		f2 := featurePool[rng.Intn(len(featurePool))]
		if f1 == f2 {
			continue
		}
		op := binaryOps[rng.Intn(len(binaryOps))]

		var root formula.Node
		variant := rng.Intn(4)
		switch variant {
		case 0:
			// Rank(f1) [op] Rank(f2)
			root = &formula.BinaryNode{
				Op: op,
				Left: &formula.CrossSectionalNode{
					Op:  formula.OpRank,
					Arg: &formula.FeatureNode{Name: f1},
				},
				Right: &formula.CrossSectionalNode{
					Op:  formula.OpRank,
					Arg: &formula.FeatureNode{Name: f2},
				},
			}
		case 1:
			// Rank(f1 [op] f2)
			root = &formula.CrossSectionalNode{
				Op: formula.OpRank,
				Arg: &formula.BinaryNode{
					Op:    op,
					Left:  &formula.FeatureNode{Name: f1},
					Right: &formula.FeatureNode{Name: f2},
				},
			}
		case 2:
			// RollingMean(Rank(f1), 3)
			root = &formula.SeriesNode{
				Op:     formula.OpRollingMean,
				Window: 3,
				Arg: &formula.CrossSectionalNode{
					Op:  formula.OpRank,
					Arg: &formula.FeatureNode{Name: f1},
				},
			}
		case 3:
			// Neutralize(Rank(f1), "sector")
			root = &formula.CrossSectionalNode{
				Op:      formula.OpNeutralize,
				GroupBy: "sector",
				Arg: &formula.CrossSectionalNode{
					Op:  formula.OpRank,
					Arg: &formula.FeatureNode{Name: f1},
				},
			}
		}

		f := &formula.Formula{
			ID:   fmt.Sprintf("cand_gen_%d", len(formulas)+1),
			Name: fmt.Sprintf("Generated %s", root),
			Root: root,
		}
		addFormula(f)
	}

	return formulas
}
