package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formula"
	"mcp-market/internal/analysis/formulalab"
)

// SymbolAttribution describes a symbol's rank and individual feature inputs.
type SymbolAttribution struct {
	Symbol      string             `json:"symbol"`
	Score       float64            `json:"score"`
	Rank        float64            `json:"rank"`
	FeatureVals map[string]float64 `json:"feature_vals"`
}

// ExplanationReport encapsulates the structured Persian explanation from the LLM.
type ExplanationReport struct {
	SummaryFa            string   `json:"summary_fa"`
	AttributionFa        []string `json:"attribution_fa"`
	RisksAndWarningsFa   []string `json:"risks_and_warnings_fa"`
}

// Assistant coordinates interactions between local LLM and the deterministic Go engine.
type Assistant struct {
	client   *Client
	registry *features.Registry
}

// NewAssistant creates an Assistant.
func NewAssistant(client *Client, reg *features.Registry) *Assistant {
	if reg == nil {
		reg = features.DefaultRegistry()
	}
	return &Assistant{
		client:   client,
		registry: reg,
	}
}

// ProposeFormula requests a formula suggestion from LM Studio and strictly validates it.
func (a *Assistant) ProposeFormula(ctx context.Context, userPrompt string) (*formula.Formula, error) {
	// 1. Collect allowed feature IDs
	featureDefs := a.registry.List()
	allowedFeatures := make([]string, len(featureDefs))
	for i, f := range featureDefs {
		allowedFeatures[i] = f.ID
	}

	systemPrompt := FormulaProposalSystemPrompt(allowedFeatures)
	rawResp, err := a.client.CompleteChat(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LM Studio proposal request failed: %w", err)
	}

	// 2. Clean markdown code fences if present
	cleanJSON := CleanAndExtractJSON(rawResp)

	// 3. Strict parsing & validation in Go
	parsedFormula, err := formula.ParseFormula([]byte(cleanJSON), a.registry)
	if err != nil {
		return nil, fmt.Errorf("LLM suggested invalid or ungrammatical formula: %w (raw response: %s)", err, cleanJSON)
	}

	return parsedFormula, nil
}

// GenerateExplanation requests a structured Persian technical report for deterministic Go evaluation results.
func (a *Assistant) GenerateExplanation(ctx context.Context, evalResult *formulalab.EvaluationResult, topRankings []SymbolAttribution) (*ExplanationReport, error) {
	if evalResult == nil {
		return nil, errors.New("evalResult cannot be nil")
	}

	systemPrompt := ExplanationSystemPrompt()

	// Build factual input payload from deterministic results
	type factualContext struct {
		FormulaID        string                         `json:"formula_id"`
		NodeCount        int                            `json:"node_count"`
		PrimaryHorizon   int                            `json:"primary_horizon"`
		PrimaryICIR      float64                        `json:"primary_icir"`
		PenalizedScore   float64                        `json:"penalized_score"`
		DeflatedSharpe   float64                        `json:"deflated_sharpe"`
		BootstrapPValue  float64                        `json:"bootstrap_p_value"`
		NegativeControl  bool                           `json:"negative_control_pass"`
		HorizonsSummary  map[int]formulalab.HorizonStats `json:"horizons_summary"`
		TopRankedSymbols []SymbolAttribution            `json:"top_ranked_symbols"`
	}

	factPayload := factualContext{
		FormulaID:        evalResult.FormulaID,
		NodeCount:        evalResult.NodeCount,
		PrimaryHorizon:   evalResult.PrimaryHorizon,
		PrimaryICIR:      evalResult.PrimaryICIR,
		PenalizedScore:   evalResult.PenalizedScore,
		DeflatedSharpe:   evalResult.DeflatedSharpe,
		BootstrapPValue:  evalResult.BootstrapPValue,
		NegativeControl:  evalResult.NegativeControlPass,
		HorizonsSummary:  evalResult.Horizons,
		TopRankedSymbols: topRankings,
	}

	factBytes, err := json.Marshal(factPayload)
	if err != nil {
		return nil, err
	}

	userPrompt := fmt.Sprintf("Analyze and explain the following deterministic evaluation data:\n%s", string(factBytes))

	rawResp, err := a.client.CompleteChat(ctx, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LM Studio explanation request failed: %w", err)
	}

	cleanJSON := CleanAndExtractJSON(rawResp)

	var report ExplanationReport
	if err := json.Unmarshal([]byte(cleanJSON), &report); err != nil {
		return nil, fmt.Errorf("failed to parse structured explanation JSON: %w (raw: %s)", err, cleanJSON)
	}

	return &report, nil
}

// CleanAndExtractJSON strips markdown backticks and trims surrounding whitespace.
func CleanAndExtractJSON(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```json") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
		if idx := strings.LastIndex(trimmed, "```"); idx != -1 {
			trimmed = trimmed[:idx]
		}
	} else if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```")
		if idx := strings.LastIndex(trimmed, "```"); idx != -1 {
			trimmed = trimmed[:idx]
		}
	}
	return strings.TrimSpace(trimmed)
}
