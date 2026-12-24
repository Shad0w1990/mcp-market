package tools

import (
	"context"
	"strings"
	"time"

	"mcp-market/internal/analysis/adjust"
	"mcp-market/internal/contract"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RecordCorporateActionTool returns the specification for record_corporate_action.
func RecordCorporateActionTool() mcp.Tool {
	return mcp.NewTool(
		"record_corporate_action",
		mcp.WithDescription("Record a price-adjusting corporate action (capital increase, cash dividend, or both) for a Tehran-listed symbol in the local registry (%APPDATA%/IranMarketMCP/corporate_actions.json). analyze_symbol_technicals with adjust=true then back-adjusts pre-ex-date prices and volume so indicators stay continuous across the event. Record official figures from the Codal disclosure or assembly approval; the server does not parse Codal automatically and does not guess missing terms. The result is a data correction only, not a signal."),
		mcp.WithString("symbol", mcp.Description("Ticker symbol (e.g. فولاد). Provide symbol and/or ins_code.")),
		mcp.WithString("ins_code", mcp.Description("Numeric InsCode of the instrument.")),
		mcp.WithString("ex_date", mcp.Description("Gregorian date YYYY-MM-DD of the first trading session on the adjusted basis (ex-date / روز بازگشایی)."), mcp.Required()),
		mcp.WithString("kind", mcp.Description("capital_increase (shares issued for free or at subscription price), cash_dividend (DPS), or combined (both on the same ex-date)."), mcp.Required()),
		mcp.WithNumber("increase_pct", mcp.Description("Capital increase in percent of existing shares (100 means one new share per existing share). 0 for cash_dividend only.")),
		mcp.WithNumber("subscription_price_rial", mcp.Description("Price paid per new share in Rials for a capital increase; 0 or omit for bonus shares from revaluation reserves.")),
		mcp.WithNumber("cash_dividend_rial", mcp.Description("Cash dividend per existing share in Rials (DPS). 0 for capital_increase only.")),
		mcp.WithString("source_url", mcp.Description("Link to the Codal disclosure or official notice (http/https).")),
		mcp.WithString("source_note", mcp.Description("Or a short reference note when no link is available, e.g. assembly date and approval.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	)
}

type recordCorporateActionResponse struct {
	Action    adjust.CorporateAction `json:"action"`
	Duplicate bool                   `json:"duplicate"`
}

// RecordCorporateActionHandler creates the handler for record_corporate_action.
func RecordCorporateActionHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		exDate, err := req.RequireString("ex_date")
		if err != nil || strings.TrimSpace(exDate) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'ex_date' is required (YYYY-MM-DD)", false, nil)
		}
		kind, err := req.RequireString("kind")
		if err != nil || strings.TrimSpace(kind) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'kind' is required (capital_increase, cash_dividend, or combined)", false, nil)
		}

		now := time.Now().UTC()
		action := adjust.CorporateAction{
			Symbol:                req.GetString("symbol", ""),
			InsCode:               req.GetString("ins_code", ""),
			ExDate:                exDate,
			Kind:                  kind,
			IncreasePct:           req.GetFloat("increase_pct", 0),
			SubscriptionPriceRial: req.GetFloat("subscription_price_rial", 0),
			CashDividendRial:      req.GetFloat("cash_dividend_rial", 0),
			SourceURL:             req.GetString("source_url", ""),
			SourceNote:            req.GetString("source_note", ""),
		}
		if err := action.NormalizeAndValidate(now); err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
		}

		store, err := adjust.SharedActionStore()
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "corporate action registry unavailable: "+err.Error(), true, nil)
		}
		stored, existed, err := store.Add(action)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "could not persist corporate action: "+err.Error(), true, nil)
		}

		m := contract.NewMeta("local_corporate_action_store")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = now.Format(time.RFC3339)
		meta := &m

		resp := recordCorporateActionResponse{Action: stored, Duplicate: existed}
		if existed {
			return contract.ToToolResult(contract.Success(resp, meta, contract.Warning{
				Code:     "ACTION_ALREADY_RECORDED",
				Message:  "A corporate action with the same symbol/ins_code, ex_date, and kind already exists; the stored record was returned unchanged. Delete or edit the registry file to correct it.",
				Severity: "info",
			}))
		}
		return contract.ToToolResult(contract.Success(resp, meta))
	}
}

// ListCorporateActionsTool returns the specification for list_corporate_actions.
func ListCorporateActionsTool() mcp.Tool {
	return mcp.NewTool(
		"list_corporate_actions",
		mcp.WithDescription("List recorded corporate actions from the local registry, newest ex-date first, optionally filtered by symbol or InsCode."),
		mcp.WithString("symbol_or_inscode", mcp.Description("Optional ticker symbol or InsCode filter.")),
		mcp.WithInteger("limit", mcp.Description("Maximum records to return (default 50, max 200).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

type listCorporateActionsResponse struct {
	Count   int                      `json:"count"`
	Actions []adjust.CorporateAction `json:"actions"`
}

// ListCorporateActionsHandler creates the handler for list_corporate_actions.
func ListCorporateActionsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		limit := req.GetInt("limit", 50)
		if limit <= 0 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}
		store, err := adjust.SharedActionStore()
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "corporate action registry unavailable: "+err.Error(), true, nil)
		}
		list := store.List(req.GetString("symbol_or_inscode", ""), limit)
		if list == nil {
			list = []adjust.CorporateAction{}
		}

		m := contract.NewMeta("local_corporate_action_store")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(listCorporateActionsResponse{Count: len(list), Actions: list}, &m))
	}
}
