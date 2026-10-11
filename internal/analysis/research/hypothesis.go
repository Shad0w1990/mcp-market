package research

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
)

// ResearchHypothesis defines a structured, testable quantitative strategy hypothesis.
type ResearchHypothesis struct {
	ID               string             `json:"id"`
	Title            string             `json:"title"`
	Rationale        string             `json:"rationale"` // Persian microstructural explanation
	TargetSector     string             `json:"target_sector"` // e.g. "ALL" or specific sector
	RequiredFeatures []string           `json:"required_features"`
	FormulaASTJSON   string             `json:"formula_ast_json"` // Serialized JSON AST
	Parameters       map[string]float64 `json:"parameters"`
	ProposedBy       string             `json:"proposed_by"` // "LM_STUDIO_RESEARCH_MODEL" or "HUMAN"
	CreatedAt        time.Time          `json:"created_at"`
	OwnerApproved    bool               `json:"owner_approved"` // Mandatory owner sign-off guard
	ApprovedAt       *time.Time         `json:"approved_at,omitempty"`
}

// HypothesisJSONSchema returns the strict JSON schema required when querying local LLMs.
const HypothesisJSONSchema = `{
  "type": "object",
  "properties": {
    "title": { "type": "string" },
    "rationale": { "type": "string" },
    "target_sector": { "type": "string" },
    "required_features": {
      "type": "array",
      "items": { "type": "string" }
    },
    "formula_ast": {
      "type": "object",
      "properties": {
        "type": { "type": "string" },
        "name": { "type": "string" }
      },
      "required": ["type"]
    },
    "parameters": {
      "type": "object",
      "additionalProperties": { "type": "number" }
    }
  },
  "required": ["title", "rationale", "formula_ast"]
}`

// ValidateHypothesis rigorously inspects a proposed hypothesis against AST parser and feature catalog.
func ValidateHypothesis(h *ResearchHypothesis, reg *features.Registry) (*formula.Formula, error) {
	if h == nil {
		return nil, errors.New("hypothesis is nil")
	}
	if h.Title == "" {
		return nil, errors.New("hypothesis title cannot be empty")
	}
	if h.FormulaASTJSON == "" {
		return nil, errors.New("formula AST JSON cannot be empty")
	}

	if reg == nil {
		reg = features.DefaultRegistry()
	}

	// 1. Verify that all required features exist in P5 registry
	catalog := make(map[string]bool)
	for _, f := range reg.List() {
		catalog[f.ID] = true
	}

	for _, feat := range h.RequiredFeatures {
		if !catalog[feat] {
			return nil, fmt.Errorf("required feature «%s» is not registered in P5 feature catalog", feat)
		}
	}

	// 2. Parse Formula AST securely without eval/reflection
	var parsedForm formula.Formula
	if err := json.Unmarshal([]byte(h.FormulaASTJSON), &parsedForm); err != nil {
		return nil, fmt.Errorf("invalid formula AST syntax: %w", err)
	}

	if parsedForm.Root == nil {
		return nil, errors.New("formula root node is nil")
	}

	// 3. Validate AST depth and constraints
	if err := parsedForm.Root.Validate(0, formula.DefaultMaxDepth); err != nil {
		return nil, fmt.Errorf("AST validation failed: %w", err)
	}

	return &parsedForm, nil
}

// ApproveByOwner sets the formal owner sign-off guard on a research hypothesis.
// No hypothesis can be deployed to paper tracking or active without this explicit action.
func (h *ResearchHypothesis) ApproveByOwner() error {
	if h.OwnerApproved {
		return errors.New("hypothesis is already approved")
	}
	now := time.Now()
	h.OwnerApproved = true
	h.ApprovedAt = &now
	return nil
}
