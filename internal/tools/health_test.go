package tools

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestHealthCheckToolSchema(t *testing.T) {
	tool := HealthCheckTool()
	if tool.Name != "health_check" {
		t.Fatalf("expected tool name 'health_check', got '%s'", tool.Name)
	}
	if tool.Description == "" {
		t.Errorf("tool description should not be empty")
	}
}

func TestHealthCheckHandler_Default(t *testing.T) {
	startTime := time.Now().Add(-5 * time.Second)
	handler := HealthCheckHandler(startTime)

	req := mcp.CallToolRequest{}
	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("result should not be error: %+v", result)
	}
	if len(result.Content) == 0 {
		t.Fatalf("result content should not be empty")
	}

	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}

	var resp contract.Response[HealthCheckOutput]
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
	if output.Status != "healthy" {
		t.Errorf("expected status 'healthy', got '%s'", output.Status)
	}
	if output.Runtime != nil {
		t.Errorf("expected runtime to be nil when verbose is false")
	}
	if output.Components["mcp_protocol"] != "ready" {
		t.Errorf("expected mcp_protocol 'ready', got '%s'", output.Components["mcp_protocol"])
	}
}

func TestHealthCheckHandler_Verbose(t *testing.T) {
	startTime := time.Now().Add(-10 * time.Second)
	handler := HealthCheckHandler(startTime)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"verbose": true,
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
	var resp contract.Response[HealthCheckOutput]
	if err := json.Unmarshal([]byte(textContent.Text), &resp); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if resp.Data == nil || resp.Data.Runtime == nil {
		t.Fatalf("expected runtime stats when verbose is true")
	}
	if resp.Data.Runtime.OS == "" || resp.Data.Runtime.Arch == "" {
		t.Errorf("expected OS and Arch in runtime stats")
	}
}

func TestHealthCheckHandler_ValidationError(t *testing.T) {
	startTime := time.Now()
	handler := HealthCheckHandler(startTime)

	req := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Arguments: map[string]any{
				"verbose": "invalid_string_instead_of_bool",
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

func TestHealthCheckHandler_ContextCancelled(t *testing.T) {
	startTime := time.Now()
	handler := HealthCheckHandler(startTime)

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
