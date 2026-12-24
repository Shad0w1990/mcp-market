package tools

import (
	"context"

	"mcp-market/internal/config"
	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ServerCapabilities lists the supported tools and protocol transports.
type ServerCapabilities struct {
	Tools      []string `json:"tools"`
	Transports []string `json:"transports"`
	Features   []string `json:"features"`
}

// ServerInfoOutput represents the structured metadata response of get_server_info.
type ServerInfoOutput struct {
	ServerName      string              `json:"server_name"`
	Version         string              `json:"version"`
	Environment     string              `json:"environment"`
	ProtocolVersion string              `json:"protocol_version"`
	Description     string              `json:"description"`
	Phase           string              `json:"phase"`
	Constraints     []string            `json:"constraints"`
	Capabilities    *ServerCapabilities `json:"capabilities,omitempty"`
}

// ServerInfoTool returns the MCP Tool specification with input schema for get_server_info.
func ServerInfoTool() mcp.Tool {
	return mcp.NewTool(
		"get_server_info",
		mcp.WithDescription("Retrieve metadata, capabilities, constraints, and operational details of IranMarketMCP server."),
		mcp.WithBoolean(
			"include_capabilities",
			mcp.Description("Optional flag: when true (default), returns the list of active tools and protocol transports."),
			mcp.DefaultBool(true),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// ServerInfoHandler creates a handler function for the get_server_info tool.
func ServerInfoHandler(cfg *config.Config) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Respect context cancellation and timeout
		select {
		case <-ctx.Done():
			res, _ := contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "operation cancelled or timed out", true, nil)
			return res, ctx.Err()
		default:
		}

		includeCaps := true
		if args := req.GetArguments(); len(args) > 0 {
			if rawVal, exists := args["include_capabilities"]; exists {
				b, ok := rawVal.(bool)
				if !ok {
					return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Field 'include_capabilities' must be a boolean", false, nil)
				}
				includeCaps = b
			}
		}

		out := ServerInfoOutput{
			ServerName:      cfg.ServerName,
			Version:         cfg.Version,
			Environment:     cfg.Environment,
			ProtocolVersion: "2024-11-05",
			Description:     "Iran Capital Market MCP Server (Tehran Stock Exchange & Codal Foundation Engine)",
			Phase:           "Deterministic Technical Analysis Engine & Integration",
			Constraints: []string{
				"No buy/sell trading signals or automated trading recommendations",
				"No brokerage or automated order execution",
				"No historical adjusted price calculation (raw prices only)",
			},
		}

		if includeCaps {
			out.Capabilities = &ServerCapabilities{
				Tools: []string{
					"health_check",
					"get_server_info",
					"search_symbols",
					"get_market_overview",
					"get_market_breadth",
					"get_index_history",
					"get_symbol_info",
					"get_symbol_price",
					"get_symbol_history",
					"get_symbol_order_book",
					"get_symbol_client_type",
					"search_codal_disclosures",
					"get_codal_disclosure",
					"get_codal_financial_reports",
					"get_codal_announcement_summary",
					"get_codal_company_reports",
					"analyze_symbol_technicals",
					"record_corporate_action",
					"list_corporate_actions",
					"record_market_event",
					"list_market_events",
					"get_event_impact",
					"get_macro_snapshot",
					"record_macro_override",
					"get_asset_macro_sensitivity",
					"assess_systemic_risk",
					"screen_stocks",
				},
				Transports: []string{
					"stdio",
				},
				Features: []string{
					"unified_contract_envelope",
					"context_cancellation_aware",
					"strict_schema_validation",
					"structured_json_errors",
					"stderr_clean_logging",
					"persian_arabic_normalizer",
					"jalali_date_conversion",
					"token_bucket_rate_limiter",
					"in_memory_multi_tier_cache",
					"codal_anti_bot_protection",
				},
			}
		}

		m := contract.NewMeta("IranMarketMCP Engine")
		m.Calendar = "gregorian"
		m.Timezone = "UTC"
		meta := &m

		return contract.ToToolResult(contract.Success(out, meta))
	}
}
