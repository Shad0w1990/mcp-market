package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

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

func TestExtractReasoning(t *testing.T) {
	// Case 1: Raw reasoning_content present
	clean1, reason1 := llm.ExtractReasoning("این خروجی نهایی است.", "من در حال بررسی مدل هستم.")
	if clean1 != "این خروجی نهایی است." || reason1 != "من در حال بررسی مدل هستم." {
		t.Errorf("failed case 1: clean=%q, reason=%q", clean1, reason1)
	}

	// Case 2: Embedded <think> tag inside content
	raw2 := "<think>\nمحاسبه نسبت P/E و جریان نقد\n</think>\nنماد فولاد ارزیابی شد."
	clean2, reason2 := llm.ExtractReasoning(raw2, "")
	if clean2 != "نماد فولاد ارزیابی شد." {
		t.Errorf("expected clean content without think tag, got %q", clean2)
	}
	if reason2 != "محاسبه نسبت P/E و جریان نقد" {
		t.Errorf("expected extracted think block, got %q", reason2)
	}
}

func TestSanitizeAdvisoryPhrases(t *testing.T) {
	input := "نماد فولاد را بخرید چون سیگنال خرید قطعی دارد و هدف قیمتی آن ۶۰۰۰ ریال است. همچنین strong buy صادر شده."
	sanitized, warnings := llm.SanitizeAdvisoryPhrases(input)

	if strings.Contains(sanitized, "بخرید") {
		t.Errorf("expected 'بخرید' to be redacted")
	}
	if strings.Contains(sanitized, "سیگنال خرید") {
		t.Errorf("expected 'سیگنال خرید' to be redacted")
	}
	if strings.Contains(sanitized, "هدف قیمتی") {
		t.Errorf("expected 'هدف قیمتی' to be redacted")
	}
	if strings.Contains(sanitized, "strong buy") {
		t.Errorf("expected 'strong buy' to be redacted")
	}
	if len(warnings) < 3 {
		t.Errorf("expected at least 3 statutory warnings, got %d (%v)", len(warnings), warnings)
	}
}

func TestVerifyFactualAlignment(t *testing.T) {
	allowedNumbers := []float64{5120.0, 6.2, 28.5} // e.g. price 5120, P/E 6.2, ROE 28.5%

	// Text mentioning valid numbers
	textValid := "قیمت آخرین معامله ۵۱۲۰ ریال بوده و نسبت P/E برابر ۶.۲ و بازده ۲۸.۵٪ است."
	mismatches := llm.VerifyFactualAlignment(textValid, allowedNumbers, 0.02)
	if len(mismatches) != 0 {
		t.Errorf("expected zero mismatches for valid numbers, got %v", mismatches)
	}

	// Text containing a hallucinated metric number (e.g. 99.8)
	textHallucinated := "قیمت ۵۱۲۰ ریال بوده و نسبت حاشیه سود ۹۹.۸٪ پیش‌بینی می‌شود."
	mismatchesBad := llm.VerifyFactualAlignment(textHallucinated, allowedNumbers, 0.02)
	if len(mismatchesBad) != 1 {
		t.Fatalf("expected 1 mismatch for 99.8, got %d (%v)", len(mismatchesBad), mismatchesBad)
	}
	if mismatchesBad[0].Number != 99.8 {
		t.Errorf("expected mismatch on 99.8, got %v", mismatchesBad[0].Number)
	}
}

func TestVerifyFactualAlignment_PersianUTF8Snippet(t *testing.T) {
	allowedNumbers := []float64{5120.0}
	text := "ارزش معاملات برابر ۱۲۳۴۵۶۷۸۹۰ ریال و قیمت پایانی ۵۱۲۰ است اما بازده انتظاری ۹۹.۷٪ اعلام شده است."
	mismatches := llm.VerifyFactualAlignment(text, allowedNumbers, 0.02)
	if len(mismatches) == 0 {
		t.Fatalf("expected mismatch for unverified numbers")
	}
	found997 := false
	for _, m := range mismatches {
		if !utf8.ValidString(m.Context) {
			t.Errorf("context snippet is invalid UTF-8: %q", m.Context)
		}
		if m.Number == 99.7 {
			found997 = true
			if !strings.Contains(m.Context, "۹۹.۷") {
				t.Errorf("expected context snippet around ۹۹.۷, got %q", m.Context)
			}
		}
	}
	if !found997 {
		t.Errorf("expected mismatch on 99.7, got %+v", mismatches)
	}
}

func TestSettingsStore_CRUD(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "lmstudio_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store, err := llm.NewSettingsStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init SettingsStore: %v", err)
	}

	initial := store.Get()
	if initial.ChatModel == "" || initial.ResearchModel == "" {
		t.Errorf("expected non-empty default models: %+v", initial)
	}

	updated := llm.LMStudioSettings{
		BaseURL:        "http://127.0.0.1:1234/v1",
		ChatModel:      "custom-chat-model",
		ResearchModel:  "custom-research-model",
		TimeoutSeconds: 60,
		Temperature:    0.3,
		MaxTokens:      4096,
	}

	saved, err := store.Save(updated)
	if err != nil {
		t.Fatalf("failed to save settings: %v", err)
	}
	if saved.ChatModel != "custom-chat-model" || saved.ResearchModel != "custom-research-model" {
		t.Errorf("mismatched saved settings: %+v", saved)
	}

	// Verify file was written
	fp := filepath.Join(tempDir, "lmstudio_config.json")
	if _, err := os.Stat(fp); os.IsNotExist(err) {
		t.Fatalf("expected config file to exist at %s", fp)
	}

	// Reload in new store
	store2, err := llm.NewSettingsStore(tempDir)
	if err != nil {
		t.Fatalf("failed to reload store: %v", err)
	}
	reloaded := store2.Get()
	if reloaded.ChatModel != "custom-chat-model" || reloaded.ResearchModel != "custom-research-model" {
		t.Errorf("reloaded mismatch: %+v", reloaded)
	}
}

func TestAssistant_Ask_WithReasoningAndSanitization(t *testing.T) {
	mockResponse := `{
		"choices": [
			{
				"message": {
					"content": "<think>\nتحلیل وضعیت مالی شرکت\n</think>\nنسبت P/E شرکت ۶.۲ است و سهم را بخرید.",
					"reasoning_content": "تحلیل درون‌مدلی عمیق"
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
	req := llm.AskRequest{
		Prompt:         "تحلیل خلاصه",
		VerifyNumbers:  true,
		AllowedNumbers: []float64{6.2},
	}

	res, err := asst.Ask(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected Ask error: %v", err)
	}

	if strings.Contains(res.Content, "بخرید") {
		t.Errorf("expected 'بخرید' to be sanitized from content")
	}
	if res.ReasoningContent == "" {
		t.Errorf("expected non-empty reasoning content")
	}
	if len(res.Warnings) == 0 {
		t.Errorf("expected statutory warning for sanitized buy advice")
	}
	if res.StatutoryDisclaimer == "" {
		t.Errorf("expected statutory disclaimer")
	}
}
