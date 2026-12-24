package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
)

func eventReq(args map[string]any) mcp.CallToolRequest {
	return mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: args}}
}

func TestTool_RecordListEvent(t *testing.T) {
	t.Setenv("MCP_EVENT_STORE_PATH", t.TempDir()+"/market_events.json")
	handler := RecordMarketEventHandler()

	args := map[string]any{
		"title":              "خبر آزمایشی ترور دو دانشمند",
		"category":           "GEOPOLITICAL_STRESS",
		"announced_at":       "2026-12-20T10:00:00+03:30",
		"scope":              "market",
		"expected_direction": "negative",
		"source_name":        "wire",
		"source_url":         "https://example.com/news/1",
	}
	res, err := handler(context.Background(), eventReq(args))
	if err != nil || res.IsError {
		t.Fatalf("record failed: err=%v res=%+v", err, res)
	}
	var env contract.Response[recordMarketEventResponse]
	if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &env); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if env.Status != contract.StatusSuccess || env.Data == nil {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	card := env.Data.Event
	if env.Data.Duplicate {
		t.Errorf("first record must not be duplicate")
	}
	if !strings.HasPrefix(card.ID, "evt_") || card.Verification != events.VerificationReported || card.ExpectedDirection != "negative" {
		t.Errorf("unexpected card: %+v", card)
	}
	if env.Meta == nil || env.Meta.Source != "local_event_store" {
		t.Errorf("unexpected meta: %+v", env.Meta)
	}

	// Duplicate recording returns the same card with duplicate=true and a warning.
	res2, err := handler(context.Background(), eventReq(args))
	if err != nil || res2.IsError {
		t.Fatalf("duplicate record failed: %v", err)
	}
	var env2 contract.Response[recordMarketEventResponse]
	_ = json.Unmarshal([]byte(res2.Content[0].(mcp.TextContent).Text), &env2)
	if !env2.Data.Duplicate || env2.Data.Event.ID != card.ID {
		t.Errorf("expected duplicate of %s, got %+v", card.ID, env2.Data)
	}
	if env2.Status != contract.StatusPartialSuccess && len(env2.Warnings) == 0 {
		t.Errorf("expected duplicate warning")
	}

	// Validation failure: missing source.
	bad := map[string]any{
		"title": "بدون منبع", "category": "OTHER", "announced_at": "2026-12-20T10:00:00+03:30", "scope": "market",
	}
	badRes, err := handler(context.Background(), eventReq(bad))
	if err != nil || !badRes.IsError {
		t.Errorf("expected validation error for missing source, got err=%v res=%+v", err, badRes)
	}

	// Bad timestamp format.
	badTime := map[string]any{
		"title": "زمان بد", "category": "OTHER", "announced_at": "yesterday", "scope": "market", "source_name": "x",
	}
	if r, _ := handler(context.Background(), eventReq(badTime)); r == nil || !r.IsError {
		t.Errorf("expected validation error for bad announced_at")
	}

	// List returns the single stored card.
	listRes, err := ListMarketEventsHandler()(context.Background(), eventReq(map[string]any{"limit": 5}))
	if err != nil || listRes.IsError {
		t.Fatalf("list failed: %v", err)
	}
	var lEnv contract.Response[listMarketEventsResponse]
	if err := json.Unmarshal([]byte(listRes.Content[0].(mcp.TextContent).Text), &lEnv); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if lEnv.Data == nil || lEnv.Data.Count != 1 || lEnv.Data.Events[0].ID != card.ID {
		t.Errorf("unexpected list: %+v", lEnv.Data)
	}

	// Impact for an unknown id returns NOT_FOUND before any network access.
	impactRes, err := GetEventImpactHandler(nil)(context.Background(), eventReq(map[string]any{"event_id": "evt_missing"}))
	if err != nil || impactRes == nil || !impactRes.IsError {
		t.Fatalf("expected not found error, got err=%v res=%+v", err, impactRes)
	}
	var eEnv contract.Response[any]
	_ = json.Unmarshal([]byte(impactRes.Content[0].(mcp.TextContent).Text), &eEnv)
	if eEnv.Error == nil || eEnv.Error.Code != contract.ErrNotFound {
		t.Errorf("expected NOT_FOUND, got %+v", eEnv.Error)
	}

	// Missing event_id parameter.
	if r, _ := GetEventImpactHandler(nil)(context.Background(), eventReq(map[string]any{})); r == nil || !r.IsError {
		t.Errorf("expected error for missing event_id")
	}
}
