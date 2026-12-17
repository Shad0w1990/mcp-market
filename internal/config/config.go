package config

import (
	"os"
	"strconv"
	"time"
)

// Config represents runtime configuration for the IranMarketMCP server.
type Config struct {
	ServerName         string        `json:"server_name"`
	Version            string        `json:"version"`
	Environment        string        `json:"environment"`
	RequestTimeout     time.Duration `json:"request_timeout"`
	MaxConcurrency     int           `json:"max_concurrency"`
	EnableVerbose      bool          `json:"enable_verbose"`
	TSETMCBaseURL      string        `json:"tsetmc_base_url"`
	OldTSETMCBaseURL   string        `json:"old_tsetmc_base_url"`
	TSETMCRateLimitRPS float64       `json:"tsetmc_rate_limit_rps"`
	CodalBaseURL       string        `json:"codal_base_url"`
	CodalWebBaseURL    string        `json:"codal_web_base_url"`
	CodalRateLimitRPS  float64       `json:"codal_rate_limit_rps"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		ServerName:         "IranMarketMCP",
		Version:            "0.1.0",
		Environment:        "development",
		RequestTimeout:     30 * time.Second,
		MaxConcurrency:     10,
		EnableVerbose:      false,
		TSETMCBaseURL:      "https://cdn.tsetmc.com",
		OldTSETMCBaseURL:   "https://old.tsetmc.com",
		TSETMCRateLimitRPS: 4.5,
		CodalBaseURL:       "https://search.codal.ir",
		CodalWebBaseURL:    "https://codal.ir",
		CodalRateLimitRPS:  2.0,
	}
}

// LoadConfig loads configuration from environment variables with sensible defaults.
func LoadConfig() *Config {
	cfg := DefaultConfig()

	if val := os.Getenv("MCP_SERVER_NAME"); val != "" {
		cfg.ServerName = val
	}
	if val := os.Getenv("MCP_SERVER_VERSION"); val != "" {
		cfg.Version = val
	}
	if val := os.Getenv("MCP_ENV"); val != "" {
		cfg.Environment = val
	}
	if val := os.Getenv("MCP_TIMEOUT_SECONDS"); val != "" {
		if sec, err := strconv.Atoi(val); err == nil && sec > 0 {
			cfg.RequestTimeout = time.Duration(sec) * time.Second
		}
	}
	if val := os.Getenv("MCP_MAX_CONCURRENCY"); val != "" {
		if mc, err := strconv.Atoi(val); err == nil && mc > 0 {
			cfg.MaxConcurrency = mc
		}
	}
	if val := os.Getenv("MCP_VERBOSE"); val == "true" || val == "1" {
		cfg.EnableVerbose = true
	}
	if val := os.Getenv("TSETMC_BASE_URL"); val != "" {
		cfg.TSETMCBaseURL = val
	}
	if val := os.Getenv("OLD_TSETMC_BASE_URL"); val != "" {
		cfg.OldTSETMCBaseURL = val
	}
	if val := os.Getenv("TSETMC_RATE_LIMIT_RPS"); val != "" {
		if rps, err := strconv.ParseFloat(val, 64); err == nil && rps > 0 {
			cfg.TSETMCRateLimitRPS = rps
		}
	}
	if val := os.Getenv("CODAL_BASE_URL"); val != "" {
		cfg.CodalBaseURL = val
	}
	if val := os.Getenv("CODAL_WEB_BASE_URL"); val != "" {
		cfg.CodalWebBaseURL = val
	}
	if val := os.Getenv("CODAL_RATE_LIMIT_RPS"); val != "" {
		if rps, err := strconv.ParseFloat(val, 64); err == nil && rps > 0 {
			cfg.CodalRateLimitRPS = rps
		}
	}

	return cfg
}
