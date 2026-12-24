package tools

import (
	"context"
	"encoding/json"
	"testing"

	"mcp-market/internal/config"
	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestServerInfoToolSchema(t *testing.T) {
	tool := ServerInfoTool()
	if tool.Name != "get_server_info" {
		t.Fatalf("expected tool name 'get_server_info', got '%s'", tool.Name)
	}
	if tool.Description == "" {
		t.Errorf("tool description should not be empty")
	}
}

func TestServerInfoHandler_Default(t *testing.T) {
	cfg := config.DefaultConfig()
	handler := ServerInfoHandler(cfg)

	req := mcp.CallToolRequest{}
	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("result should not be error: %+v", result)
	}

	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}

	var resp contract.Response[ServerInfoOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &resp); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if resp.SchemaVersion != "1.0.0" {
		t.Errorf("expected schema_version '1.0.0', got '%s'", resp.SchemaVersion)
	}
	if resp.Status != contract.StatusSuccess {
		t.Errorf("expected status 'success', got '%s'", resp.Status)
	}
	if resp.Data == nil {
		t.Fatalf("expected non-nil data")
	}

	output := *resp.Data
	if output.ServerName != "IranMarketMCP" {
		t.Errorf("expected ServerName 'IranMarketMCP', got '%s'", output.ServerName)
	}
	if output.Version != "0.1.0" {
		t.Errorf("expected Version '0.1.0', got '%s'", output.Version)
	}
	if output.Capabilities == nil {
		t.Fatalf("expected Capabilities to be populated by default")
	}
	if len(output.Capabilities.Tools) != 27 {
		t.Errorf("expected 27 tools, got %d", len(output.Capabilities.Tools))
	}
}

func TestServerInfoHandler_WithoutCapabilities(t *testing.T) {
	cfg := config.DefaultConfig()
	handler := ServerInfoHandler(cfg)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"include_capabilities": false,
			},
		},
	}

	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("result should not be error")
	}

	textContent := result.Content[0].(mcp.TextContent)
	var resp contract.Response[ServerInfoOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &resp); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if resp.Data == nil {
		t.Fatalf("expected non-nil data")
	}
	if resp.Data.Capabilities != nil {
		t.Errorf("expected Capabilities to be nil when include_capabilities=false")
	}
}

func TestServerInfoHandler_ValidationError(t *testing.T) {
	cfg := config.DefaultConfig()
	handler := ServerInfoHandler(cfg)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"include_capabilities": 12345, // invalid type
			},
		},
	}

	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Errorf("expected result to have IsError=true on validation error")
	}
}

func TestServerInfoHandler_ContextCancelled(t *testing.T) {
	cfg := config.DefaultConfig()
	handler := ServerInfoHandler(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	req := mcp.CallToolRequest{}
	result, err := handler(ctx, req)
	if err == nil {
		t.Errorf("expected error when context is cancelled")
	}
	if result == nil || !result.IsError {
		t.Errorf("expected error result when context is cancelled")
	}
}
