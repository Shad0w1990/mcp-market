package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.ServerName != "IranMarketMCP" {
		t.Errorf("expected ServerName 'IranMarketMCP', got '%s'", cfg.ServerName)
	}
	if cfg.Version != "0.1.0" {
		t.Errorf("expected Version '0.1.0', got '%s'", cfg.Version)
	}
	if cfg.RequestTimeout != 30*time.Second {
		t.Errorf("expected Timeout 30s, got %v", cfg.RequestTimeout)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	os.Setenv("MCP_SERVER_NAME", "TestServer")
	os.Setenv("MCP_SERVER_VERSION", "1.2.3")
	os.Setenv("MCP_ENV", "production")
	os.Setenv("MCP_TIMEOUT_SECONDS", "45")
	os.Setenv("MCP_MAX_CONCURRENCY", "20")
	os.Setenv("MCP_VERBOSE", "true")
	os.Setenv("TSETMC_RATE_LIMIT_RPS", "7.5")
	os.Setenv("CODAL_RATE_LIMIT_RPS", "3.25")

	defer func() {
		os.Unsetenv("MCP_SERVER_NAME")
		os.Unsetenv("MCP_SERVER_VERSION")
		os.Unsetenv("MCP_ENV")
		os.Unsetenv("MCP_TIMEOUT_SECONDS")
		os.Unsetenv("MCP_MAX_CONCURRENCY")
		os.Unsetenv("MCP_VERBOSE")
		os.Unsetenv("TSETMC_RATE_LIMIT_RPS")
		os.Unsetenv("CODAL_RATE_LIMIT_RPS")
	}()

	cfg := LoadConfig()
	if cfg.ServerName != "TestServer" {
		t.Errorf("expected ServerName 'TestServer', got '%s'", cfg.ServerName)
	}
	if cfg.Version != "1.2.3" {
		t.Errorf("expected Version '1.2.3', got '%s'", cfg.Version)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected Environment 'production', got '%s'", cfg.Environment)
	}
	if cfg.RequestTimeout != 45*time.Second {
		t.Errorf("expected Timeout 45s, got %v", cfg.RequestTimeout)
	}
	if cfg.MaxConcurrency != 20 {
		t.Errorf("expected MaxConcurrency 20, got %d", cfg.MaxConcurrency)
	}
	if !cfg.EnableVerbose {
		t.Errorf("expected EnableVerbose true, got false")
	}
	if cfg.TSETMCRateLimitRPS != 7.5 {
		t.Errorf("expected TSETMCRateLimitRPS 7.5, got %v", cfg.TSETMCRateLimitRPS)
	}
	if cfg.CodalRateLimitRPS != 3.25 {
		t.Errorf("expected CodalRateLimitRPS 3.25, got %v", cfg.CodalRateLimitRPS)
	}
}

func TestLoadConfigFromEnv_InvalidRateLimitsKeepDefaults(t *testing.T) {
	t.Setenv("TSETMC_RATE_LIMIT_RPS", "-2")
	t.Setenv("CODAL_RATE_LIMIT_RPS", "not-a-number")

	cfg := LoadConfig()
	def := DefaultConfig()
	if cfg.TSETMCRateLimitRPS != def.TSETMCRateLimitRPS {
		t.Errorf("expected default TSETMCRateLimitRPS %v, got %v", def.TSETMCRateLimitRPS, cfg.TSETMCRateLimitRPS)
	}
	if cfg.CodalRateLimitRPS != def.CodalRateLimitRPS {
		t.Errorf("expected default CodalRateLimitRPS %v, got %v", def.CodalRateLimitRPS, cfg.CodalRateLimitRPS)
	}
}
