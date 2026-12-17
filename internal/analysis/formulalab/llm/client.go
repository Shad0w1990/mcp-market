package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config configures the LM Studio local LLM client.
type Config struct {
	BaseURL     string        `json:"base_url"`     // e.g. "http://localhost:1234/v1"
	Model       string        `json:"model"`        // e.g. "local-model"
	Timeout     time.Duration `json:"timeout"`      // Default: 30s
	Temperature float64       `json:"temperature"`  // Low temperature for deterministic output (e.g. 0.1)
}

// DefaultConfig returns default LM Studio settings.
func DefaultConfig() Config {
	return Config{
		BaseURL:     "http://localhost:1234/v1",
		Model:       "local-model",
		Timeout:     30 * time.Second,
		Temperature: 0.1,
	}
}

// Client interacts with local LM Studio OpenAI-compatible endpoints.
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new LM Studio client.
func NewClient(cfg Config, httpClient *http.Client) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:1234/v1"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}
	return &Client{
		config:     cfg,
		httpClient: httpClient,
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Role             string `json:"role"`
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content,omitempty"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type modelsListResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

type embeddingsRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embeddingsResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Embed requests vector embeddings from LM Studio's OpenAI-compatible /v1/embeddings endpoint.
func (c *Client) Embed(ctx context.Context, model string, inputs []string) ([][]float64, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	targetModel := strings.TrimSpace(model)
	if targetModel == "" {
		targetModel = "nomic-embed-text-v1.5"
	}

	payload, err := json.Marshal(embeddingsRequest{
		Model: targetModel,
		Input: inputs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embeddings request: %w", err)
	}

	url := fmt.Sprintf("%s/embeddings", strings.TrimRight(c.config.BaseURL, "/"))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create embeddings request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("LM Studio embeddings failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read embeddings response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LM Studio embeddings returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var embResp embeddingsResponse
	if err := json.Unmarshal(bodyBytes, &embResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal embeddings response: %w", err)
	}
	if embResp.Error != nil && embResp.Error.Message != "" {
		return nil, errors.New("LM Studio embeddings error: " + embResp.Error.Message)
	}
	if len(embResp.Data) != len(inputs) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(inputs), len(embResp.Data))
	}

	out := make([][]float64, len(inputs))
	for i, item := range embResp.Data {
		idx := item.Index
		if idx < 0 || idx >= len(inputs) {
			idx = i
		}
		out[idx] = item.Embedding
	}
	return out, nil
}

// ChatResult encapsulates the message content alongside extracted reasoning.
type ChatResult struct {
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content"`
	ModelUsed        string `json:"model_used"`
}

// CompleteChat executes a chat completion request against LM Studio (backward compatible).
func (c *Client) CompleteChat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	res, err := c.CompleteChatWithReasoning(ctx, c.config.Model, systemPrompt, userPrompt, c.config.Temperature, 2048)
	if err != nil {
		return "", err
	}
	return res.Content, nil
}

// CompleteChatWithReasoning executes chat completion and extracts reasoning_content and <think> blocks.
func (c *Client) CompleteChatWithReasoning(ctx context.Context, model, systemPrompt, userPrompt string, temperature float64, maxTokens int) (*ChatResult, error) {
	targetModel := model
	if targetModel == "" {
		targetModel = c.config.Model
	}
	if temperature <= 0 {
		temperature = c.config.Temperature
	}
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	reqBody := chatCompletionRequest{
		Model: targetModel,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/chat/completions", c.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("LM Studio request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LM Studio returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var chatResp chatCompletionResponse
	if err := json.Unmarshal(bodyBytes, &chatResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal chat response: %w", err)
	}

	if chatResp.Error != nil && chatResp.Error.Message != "" {
		return nil, errors.New("LM Studio API error: " + chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return nil, errors.New("no completion choices returned from LM Studio")
	}

	rawChoice := chatResp.Choices[0].Message
	cleanContent, reasoning := ExtractReasoning(rawChoice.Content, rawChoice.ReasoningContent)

	return &ChatResult{
		Content:          cleanContent,
		ReasoningContent: reasoning,
		ModelUsed:        targetModel,
	}, nil
}

// CheckConnection tests reachability and fetches loaded models list from LM Studio.
func (c *Client) CheckConnection(ctx context.Context) (*LMStudioStatus, error) {
	start := time.Now()
	url := fmt.Sprintf("%s/models", c.config.BaseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return &LMStudioStatus{
			Reachable: false,
			BaseURL:   c.config.BaseURL,
			Error:     err.Error(),
			CheckedAt: time.Now().UTC(),
		}, err
	}

	resp, err := c.httpClient.Do(req)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return &LMStudioStatus{
			Reachable: false,
			BaseURL:   c.config.BaseURL,
			LatencyMS: latency,
			Error:     fmt.Sprintf("اتصال به LM Studio ناموفق بود (%v)", err),
			CheckedAt: time.Now().UTC(),
		}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &LMStudioStatus{
			Reachable: false,
			BaseURL:   c.config.BaseURL,
			LatencyMS: latency,
			Error:     fmt.Sprintf("سرور کد خطای %d بازگرداند", resp.StatusCode),
			CheckedAt: time.Now().UTC(),
		}, fmt.Errorf("status %d", resp.StatusCode)
	}

	var list modelsListResponse
	_ = json.NewDecoder(resp.Body).Decode(&list)

	var loaded []string
	for _, m := range list.Data {
		loaded = append(loaded, m.ID)
	}

	return &LMStudioStatus{
		Reachable:           true,
		BaseURL:             c.config.BaseURL,
		LoadedModels:        loaded,
		ActiveChatModel:     c.config.Model,
		ActiveResearchModel: c.config.Model,
		LatencyMS:           latency,
		CheckedAt:           time.Now().UTC(),
	}, nil
}

// ExtractReasoning separates raw reasoning tags <think>...</think> and reasoning_content.
func ExtractReasoning(content, rawReasoning string) (string, string) {
	reasoning := strings.TrimSpace(rawReasoning)
	cleanContent := content

	// Look for <think>...</think> in content
	lower := strings.ToLower(cleanContent)
	startTag := "<think>"
	endTag := "</think>"

	sIdx := strings.Index(lower, startTag)
	if sIdx != -1 {
		eIdx := strings.Index(lower, endTag)
		if eIdx != -1 && eIdx > sIdx {
			tagContent := cleanContent[sIdx+len(startTag) : eIdx]
			if reasoning == "" {
				reasoning = strings.TrimSpace(tagContent)
			} else {
				reasoning = reasoning + "\n" + strings.TrimSpace(tagContent)
			}
			cleanContent = cleanContent[:sIdx] + cleanContent[eIdx+len(endTag):]
		}
	}

	return strings.TrimSpace(cleanContent), strings.TrimSpace(reasoning)
}

