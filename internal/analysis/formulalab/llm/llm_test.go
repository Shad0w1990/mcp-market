package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/formulalab"
	"mcp-market/internal/analysis/formulalab/llm"
)

func TestCleanAndExtractJSON(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input:    "```json\n{\"id\": \"test\"}\n```",
			expected: "{\"id\": \"test\"}",
		},
		{
			input:    "```\n{\"id\": \"test\"}\n```",
			expected: "{\"id\": \"test\"}",
		},
		{
			input:    "  {\"id\": \"test\"}  ",
			expected: "{\"id\": \"test\"}",
		},
	}

	for _, c := range cases {
		out := llm.CleanAndExtractJSON(c.input)
		if out != c.expected {
			t.Errorf("CleanAndExtractJSON failed: got %q, expected %q", out, c.expected)
		}
	}
}

func TestProposeFormulaValid(t *testing.T) {
	formulaJSON := "```json\n{\n  \"id\": \"alpha_1\",\n  \"name\": \"RSI Momentum\",\n  \"root\": {\n    \"type\": \"binary\",\n    \"op\": \"+\",\n    \"left\": {\"type\": \"cross_sectional\", \"op\": \"rank\", \"arg\": {\"type\": \"feature\", \"name\": \"rsi_14\"}},\n    \"right\": {\"type\": \"cross_sectional\", \"op\": \"rank\", \"arg\": {\"type\": \"feature\", \"name\": \"buyer_power_ratio\"}}\n  }\n}\n```"

	respObj := map[string]interface{}{
		"choices": []map[string]interface{}{
			{
				"message": map[string]string{
					"content": formulaJSON,
				},
			},
		},
	}
	respBytes, _ := json.Marshal(respObj)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBytes)
	}))
	defer server.Close()

	client := llm.NewClient(llm.Config{
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}, server.Client())

	asst := llm.NewAssistant(client, features.DefaultRegistry())
	f, err := asst.ProposeFormula(context.Background(), "Suggest a short term momentum formula")
	if err != nil {
		t.Fatalf("unexpected error proposing formula: %v", err)
	}

	if f.ID != "alpha_1" {
		t.Errorf("expected ID 'alpha_1', got '%s'", f.ID)
	}
	if f.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestProposeFormulaInvalidRejected(t *testing.T) {
	// Propose a formula with an unwhitelisted/hallucinated feature name
	mockResponse := `
	{
		"choices": [
			{
				"message": {
					"content": "{\"id\": \"hallucinated\", \"root\": {\"type\": \"feature\", \"name\": \"non_existent_magic_indicator\"}}"
				}
			}
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := llm.NewClient(llm.Config{
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}, server.Client())

	asst := llm.NewAssistant(client, features.DefaultRegistry())
	_, err := asst.ProposeFormula(context.Background(), "Suggest a formula")
	if err == nil {
		t.Fatal("expected error rejecting hallucinated feature, got nil!")
	}
}

func TestGenerateExplanation(t *testing.T) {
	mockExplanation := llm.ExplanationReport{
		SummaryFa: "فرمول پیشنهادی بازدهی پایدار با ضریب اطلاعاتی (ICIR) معادل 1.45 در افق ۳ روزه نشان می‌دهد.",
		AttributionFa: []string{
			"سهم قدرت خریدار حقیقی ۵۵ درصد در تفکیک صف‌های خرید",
			"شاخص RSI در تفکیک نمادهای اشباع فروش ۴۵ درصد سهم داشته است",
		},
		RisksAndWarningsFa: []string{
			"در شرایط قفل صف فروش کارمزد معاملاتی بازدهی را کاهش می‌دهد",
		},
	}

	respBytes, _ := json.Marshal(mockExplanation)
	fullResp := map[string]interface{}{
		"choices": []map[string]interface{}{
			{
				"message": map[string]string{
					"content": string(respBytes),
				},
			},
		},
	}
	fullRespBytes, _ := json.Marshal(fullResp)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fullRespBytes)
	}))
	defer server.Close()

	client := llm.NewClient(llm.Config{
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}, server.Client())

	asst := llm.NewAssistant(client, features.DefaultRegistry())

	dummyResult := &formulalab.EvaluationResult{
		FormulaID:       "alpha_1",
		NodeCount:       5,
		PrimaryHorizon:  3,
		PrimaryICIR:     1.45,
		PenalizedScore:  1.38,
		DeflatedSharpe:  0.92,
		BootstrapPValue: 0.008,
	}

	report, err := asst.GenerateExplanation(context.Background(), dummyResult, nil)
	if err != nil {
		t.Fatalf("unexpected error generating explanation: %v", err)
	}

	if report.SummaryFa == "" {
		t.Error("expected non-empty summary_fa")
	}
	if len(report.AttributionFa) != 2 {
		t.Errorf("expected 2 attribution points, got %d", len(report.AttributionFa))
	}
	if len(report.RisksAndWarningsFa) != 1 {
		t.Errorf("expected 1 risk warning, got %d", len(report.RisksAndWarningsFa))
	}
}
