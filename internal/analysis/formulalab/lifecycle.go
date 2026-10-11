package formulalab

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"mcp-market/internal/analysis/formula"
)

// FormulaStatus represents the lifecycle stages of an alpha/scoring formula.
type FormulaStatus string

const (
	StatusProposed         FormulaStatus = "proposed"          // Initial candidate proposal
	StatusScreened         FormulaStatus = "screened"          // Passed basic syntactic and liquidity screening
	StatusValidated        FormulaStatus = "validated"         // Passed statistical tests (DSR, Bootstrap, Controls)
	StatusHoldoutPassed    FormulaStatus = "holdout_passed"    // Passed one-shot sealed Hold-out test
	StatusPaperTracking    FormulaStatus = "paper_tracking"    // Undergoing forward out-of-sample paper simulation
	StatusAwaitingApproval FormulaStatus = "awaiting_approval" // Completed paper tracking, awaiting owner sign-off
	StatusActive           FormulaStatus = "active"            // Formally active, executing in daily pipeline
	StatusRetired          FormulaStatus = "retired"           // Decommissioned due to drift or manual retirement
)

// ManagedFormula encapsulates a formula throughout its lifecycle with audit history and locks.
type ManagedFormula struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Formula            *formula.Formula  `json:"formula"`
	FrozenASTJSON      string            `json:"frozen_ast_json"` // Immutable JSON representation
	Status             FormulaStatus     `json:"status"`
	ValidationResult   *EvaluationResult `json:"validation_result,omitempty"`
	PaperDaysCompleted int               `json:"paper_days_completed"`
	MinPaperDays       int               `json:"min_paper_days"` // Minimum paper days required before approval
	CreatedAt          time.Time         `json:"created_at"`
	ActivatedAt        *time.Time        `json:"activated_at,omitempty"`
	RetiredAt          *time.Time        `json:"retired_at,omitempty"`
	RollingIC          float64           `json:"rolling_ic"`
	DriftWarning       bool              `json:"drift_warning"`
	DriftDetails       string            `json:"drift_details,omitempty"`
}

// DailyRun represents a deterministic execution output for an active or tracking formula on a specific trading date.
type DailyRun struct {
	RunID        int64              `json:"run_id,omitempty"`
	FormulaID    string             `json:"formula_id"`
	Date         string             `json:"date"`
	SymbolScores map[string]float64 `json:"symbol_scores"`
	SymbolRanks  map[string]float64 `json:"symbol_ranks"`
	TopDecile    []string           `json:"top_decile"`
	ExecutedAt   time.Time          `json:"executed_at"`
}

// LifecycleManager manages formula state transitions, active locks, and daily runs.
type LifecycleManager struct {
	mu       sync.RWMutex
	formulas map[string]*ManagedFormula
	runs     map[string][]DailyRun // formulaID -> list of daily runs
}

// NewLifecycleManager creates a new thread-safe LifecycleManager.
func NewLifecycleManager() *LifecycleManager {
	return &LifecycleManager{
		formulas: make(map[string]*ManagedFormula),
		runs:     make(map[string][]DailyRun),
	}
}

// Register registers a newly proposed formula into the lifecycle.
func (lm *LifecycleManager) Register(f *formula.Formula) (*ManagedFormula, error) {
	if f == nil || f.Root == nil {
		return nil, errors.New("cannot register nil formula or empty root")
	}

	astBytes, err := json.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize formula AST: %w", err)
	}

	lm.mu.Lock()
	defer lm.mu.Unlock()

	if _, exists := lm.formulas[f.ID]; exists {
		return nil, fmt.Errorf("formula %s already registered", f.ID)
	}

	mf := &ManagedFormula{
		ID:            f.ID,
		Name:          f.Name,
		Formula:       f,
		FrozenASTJSON: string(astBytes),
		Status:        StatusProposed,
		MinPaperDays:  10,
		CreatedAt:     time.Now(),
	}

	lm.formulas[f.ID] = mf
	return mf, nil
}

// Transition advances a formula's status following strict state machine rules.
// Enforces that only actor "owner" (Project Owner) can activate or retire formulas.
func (lm *LifecycleManager) Transition(formulaID string, to FormulaStatus, actor string) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	mf, ok := lm.formulas[formulaID]
	if !ok {
		return fmt.Errorf("formula %s not found", formulaID)
	}

	from := mf.Status

	// Verify valid state transitions
	valid := false
	switch from {
	case StatusProposed:
		valid = (to == StatusScreened || to == StatusRetired)
	case StatusScreened:
		valid = (to == StatusValidated || to == StatusRetired)
	case StatusValidated:
		valid = (to == StatusHoldoutPassed || to == StatusRetired)
	case StatusHoldoutPassed:
		valid = (to == StatusPaperTracking || to == StatusRetired)
	case StatusPaperTracking:
		if to == StatusAwaitingApproval {
			if mf.PaperDaysCompleted < mf.MinPaperDays {
				return fmt.Errorf("paper tracking incomplete: %d/%d days", mf.PaperDaysCompleted, mf.MinPaperDays)
			}
			valid = true
		} else if to == StatusRetired {
			valid = true
		}
	case StatusAwaitingApproval:
		if to == StatusActive {
			// Strict Rule: Activation strictly requires manual Project Owner confirmation
			if actor != "owner" && actor != "project_owner" {
				return errors.New("only Project Owner is authorized to activate formulas")
			}
			valid = true
		} else if to == StatusRetired {
			valid = true
		}
	case StatusActive:
		// Active formula is locked and cannot be edited. It can only be retired by owner.
		if to == StatusRetired {
			if actor != "owner" && actor != "project_owner" {
				return errors.New("only Project Owner is authorized to retire active formulas")
			}
			valid = true
		}
	case StatusRetired:
		return errors.New("cannot transition out of retired state (terminal state)")
	}

	if !valid {
		return fmt.Errorf("invalid lifecycle transition from %s to %s", from, to)
	}

	mf.Status = to
	now := time.Now()
	if to == StatusActive {
		mf.ActivatedAt = &now
	} else if to == StatusRetired {
		mf.RetiredAt = &now
	}

	return nil
}

// IncrementPaperDay increments paper tracking progress for a formula in paper_tracking state.
func (lm *LifecycleManager) IncrementPaperDay(formulaID string) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	mf, ok := lm.formulas[formulaID]
	if !ok {
		return fmt.Errorf("formula %s not found", formulaID)
	}
	if mf.Status != StatusPaperTracking {
		return fmt.Errorf("formula %s is not in paper_tracking status (current: %s)", formulaID, mf.Status)
	}

	mf.PaperDaysCompleted++
	if mf.PaperDaysCompleted >= mf.MinPaperDays {
		mf.Status = StatusAwaitingApproval
	}
	return nil
}

// RecordDailyRun stores a daily execution output and evaluates statistical drift.
func (lm *LifecycleManager) RecordDailyRun(run DailyRun, dailyIC *float64) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	mf, ok := lm.formulas[run.FormulaID]
	if !ok {
		return fmt.Errorf("formula %s not found", run.FormulaID)
	}

	// Active formula lock: ensure AST has not been mutated
	astBytes, _ := json.Marshal(mf.Formula)
	if string(astBytes) != mf.FrozenASTJSON {
		return fmt.Errorf("active formula lock violation: AST in formula %s does not match frozen definition", run.FormulaID)
	}

	run.ExecutedAt = time.Now()
	lm.runs[run.FormulaID] = append(lm.runs[run.FormulaID], run)

	// Drift monitoring
	if dailyIC != nil && mf.ValidationResult != nil {
		runsList := lm.runs[run.FormulaID]
		// Update rolling 20-day IC if enough runs
		window := 20
		if len(runsList) < window {
			window = len(runsList)
		}
		mf.RollingIC = *dailyIC

		expectedIC := mf.ValidationResult.PrimaryICIR
		if mf.ValidationResult.HoldoutStats != nil {
			expectedIC = mf.ValidationResult.HoldoutStats.MeanIC
		}

		// Flag drift if rolling IC degrades by more than 70% or becomes deeply negative
		if expectedIC > 0.05 && (*dailyIC < expectedIC*0.30 || *dailyIC < 0) {
			mf.DriftWarning = true
			mf.DriftDetails = fmt.Sprintf("Statistical drift detected: latest IC %0.4f is below expected baseline %0.4f", *dailyIC, expectedIC)
		}
	}

	return nil
}

// Get retrieves a managed formula.
func (lm *LifecycleManager) Get(formulaID string) (*ManagedFormula, error) {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	mf, ok := lm.formulas[formulaID]
	if !ok {
		return nil, fmt.Errorf("formula %s not found", formulaID)
	}
	return mf, nil
}

// List returns all managed formulas.
func (lm *LifecycleManager) List() []*ManagedFormula {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	out := make([]*ManagedFormula, 0, len(lm.formulas))
	for _, mf := range lm.formulas {
		out = append(out, mf)
	}
	return out
}

// ListRuns returns all recorded daily runs for a formula.
func (lm *LifecycleManager) ListRuns(formulaID string) []DailyRun {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	runs := lm.runs[formulaID]
	out := make([]DailyRun, len(runs))
	copy(out, runs)
	return out
}
