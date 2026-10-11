package llm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LMStudioSettings defines local LM Studio connection and model separation configurations.
type LMStudioSettings struct {
	BaseURL        string  `json:"base_url"`        // default: "http://localhost:1234/v1"
	ChatModel      string  `json:"chat_model"`      // General chat and summarization model (default: "qwen3.8-9b-distill")
	ResearchModel  string  `json:"research_model"`  // Formula research and hypothesis generation model (default: "qwen3.8-9b-distill")
	TimeoutSeconds int     `json:"timeout_seconds"` // Request timeout in seconds (default: 45)
	Temperature    float64 `json:"temperature"`     // Inference temperature (default: 0.2)
	MaxTokens      int     `json:"max_tokens"`      // Max tokens per response (default: 2048)
}

// DefaultSettings returns recommended local LM Studio configuration.
func DefaultSettings() LMStudioSettings {
	return LMStudioSettings{
		BaseURL:        "http://localhost:1234/v1",
		ChatModel:      "qwen3.8-9b-distill",
		ResearchModel:  "qwen3.8-9b-distill",
		TimeoutSeconds: 45,
		Temperature:    0.2,
		MaxTokens:      2048,
	}
}

// SettingsStore provides thread-safe atomic persistence for LM Studio configuration.
type SettingsStore struct {
	mu       sync.RWMutex
	filePath string
	settings LMStudioSettings
}

// NewSettingsStore creates or loads LM Studio settings from %APPDATA%\IranMarketMCP\lmstudio_config.json.
func NewSettingsStore(customDir string) (*SettingsStore, error) {
	dir := customDir
	if dir == "" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = os.TempDir()
		}
		dir = filepath.Join(appData, "IranMarketMCP")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create settings dir: %w", err)
	}

	fp := filepath.Join(dir, "lmstudio_config.json")
	store := &SettingsStore{
		filePath: fp,
		settings: DefaultSettings(),
	}

	if err := store.load(); err != nil {
		_ = store.saveLocked()
	}

	return store, nil
}

// Get returns the active LM Studio settings.
func (s *SettingsStore) Get() LMStudioSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

// Save atomically commits updated settings to disk.
func (s *SettingsStore) Save(cfg LMStudioSettings) (LMStudioSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:1234/v1"
	}
	if cfg.ChatModel == "" {
		cfg.ChatModel = "qwen3.8-9b-distill"
	}
	if cfg.ResearchModel == "" {
		cfg.ResearchModel = "qwen3.8-9b-distill"
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 45
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = 2048
	}

	s.settings = cfg
	if err := s.saveLocked(); err != nil {
		return LMStudioSettings{}, err
	}
	return s.settings, nil
}

func (s *SettingsStore) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var cfg LMStudioSettings
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:1234/v1"
	}
	if cfg.ChatModel == "" {
		cfg.ChatModel = "qwen3.8-9b-distill"
	}
	if cfg.ResearchModel == "" {
		cfg.ResearchModel = "qwen3.8-9b-distill"
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 45
	}

	s.settings = cfg
	return nil
}

func (s *SettingsStore) saveLocked() error {
	data, err := json.MarshalIndent(s.settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	tmpFile := s.filePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write tmp settings: %w", err)
	}

	if err := os.Rename(tmpFile, s.filePath); err != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to atomically commit settings: %w", err)
	}

	return nil
}

// LMStudioStatus reports local connection health and loaded models.
type LMStudioStatus struct {
	Reachable           bool     `json:"reachable"`
	BaseURL             string   `json:"base_url"`
	LoadedModels        []string `json:"loaded_models"`
	ActiveChatModel     string   `json:"active_chat_model"`
	ActiveResearchModel string   `json:"active_research_model"`
	LatencyMS           int64    `json:"latency_ms"`
	CheckedAt           time.Time`json:"checked_at"`
	Error               string   `json:"error,omitempty"`
}
