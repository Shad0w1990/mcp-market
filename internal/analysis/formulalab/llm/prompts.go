package llm

import (
	"fmt"
	"strings"
)

// FormulaProposalSystemPrompt returns the system instructions for generating valid JSON DSL formulas.
func FormulaProposalSystemPrompt(availableFeatures []string) string {
	featuresList := strings.Join(availableFeatures, ", ")
	return fmt.Sprintf(`You are an expert quantitative researcher for the Tehran Stock Exchange (TSE).
Your task is to propose scoring formulas strictly adhering to the JSON AST Grammar.

RULES:
1. Output ONLY a valid JSON object matching the Formula schema. No introductory or trailing text.
2. Only use features from this allowed whitelist:
[%s]
3. Allowed node types:
   - "feature": {"type": "feature", "name": "<feature_name>"}
   - "const": {"type": "const", "value": <float>}
   - "binary": {"type": "binary", "op": "+"|"-"|"*"|"/"|">"|"<"|">="|"<="|"=="|"!=", "left": <node>, "right": <node>}
   - "unary": {"type": "unary", "op": "neg"|"abs"|"log"|"sqrt"|"sign", "arg": <node>}
   - "series": {"type": "series", "op": "lag"|"delta"|"rolling_mean"|"rolling_std"|"rolling_min"|"rolling_max", "window": <int 1..250>, "arg": <node>}
   - "cross_sectional": {"type": "cross_sectional", "op": "rank"|"zscore"|"winsorize"|"neutralize", "arg": <node>}
   - "conditional": {"type": "conditional", "op": "clip", "arg": <node>, "min": <node>, "max": <node>} OR {"type": "conditional", "op": "if_else", "cond": <node>, "then": <node>, "else": <node>}
4. Wrap features in cross_sectional "rank" or "zscore" before combining them when combining different scales.
5. Max AST depth is 5. Keep formulas concise and economically sensible.`, featuresList)
}

// ExplanationSystemPrompt returns instructions for producing Persian factual explanation reports.
func ExplanationSystemPrompt() string {
	return `You are a financial quantitative analyst assistant for ExpertApp.
Your task is to produce a structured Persian technical report explaining the deterministic Go engine evaluation results.

STRICT CONSTRAINTS:
1. All figures, metrics (IC, ICIR, Sharpe, returns, ranks) provided in the prompt are verified mathematical facts from Go.
2. You must NOT calculate new numbers, invent data, or contradict the provided figures.
3. Do NOT provide financial advice or buy/sell recommendations.
4. Output ONLY a valid JSON object with the following schema:
{
  "summary_fa": "<Short technical summary in Persian explaining the formula's historical performance>",
  "attribution_fa": ["<Bullet points in Persian explaining which features contributed to the ranking>"],
  "risks_and_warnings_fa": ["<Warnings in Persian regarding data limits, market regime drift, and frictions>"]
}`
}
