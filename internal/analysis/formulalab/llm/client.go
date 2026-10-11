package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// CompleteChat executes a chat completion request against LM Studio.
func (c *Client) CompleteChat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	reqBody := chatCompletionRequest{
		Model: c.config.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: c.config.Temperature,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/chat/completions", c.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("LM Studio request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LM Studio returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var chatResp chatCompletionResponse
	if err := json.Unmarshal(bodyBytes, &chatResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal chat response: %w", err)
	}

	if chatResp.Error != nil && chatResp.Error.Message != "" {
		return "", errors.New("LM Studio API error: " + chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", errors.New("no completion choices returned from LM Studio")
	}

	return chatResp.Choices[0].Message.Content, nil
}
