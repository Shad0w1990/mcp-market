package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// SearchSymbolsTool returns the specification for search_symbols.
func SearchSymbolsTool() mcp.Tool {
	return mcp.NewTool(
		"search_symbols",
		mcp.WithDescription("Search Tehran Stock Exchange instruments by Persian name, symbol (ticker), English name, or partial keyword."),
		mcp.WithString(
			"query",
			mcp.Description("Search keyword (e.g. فولاد, کگل, شستا, or company name)"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SearchSymbolsHandler creates handler for search_symbols.
func SearchSymbolsHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		query, err := req.RequireString("query")
		if err != nil || strings.TrimSpace(query) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'query' is required and must be a non-empty string", false, nil)
		}

		res, err := client.SearchSymbols(ctx, query)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["ins_code"] = "string_numeric_id"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// MarketOverviewTool returns the specification for get_market_overview.
func MarketOverviewTool() mcp.Tool {
	return mcp.NewTool(
		"get_market_overview",
		mcp.WithDescription("Retrieve macro Tehran Stock Exchange indices (Overall Index, Equal-Weighted, etc.) and market status."),
		mcp.WithInteger(
			"market_id",
			mcp.Description("Market identifier: 1 for Bourse (بورس تهران), 2 for FaraBourse (فرابورس ایران). Default is 1."),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// MarketOverviewHandler creates handler for get_market_overview.
func MarketOverviewHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		marketID := req.GetInt("market_id", 1)
		if marketID != 1 && marketID != 2 {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'market_id' must be 1 (Bourse) or 2 (FaraBourse)", false, nil)
		}

		res, err := client.GetMarketOverview(ctx, marketID)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.TradingDate = res.Meta.MarketDate
		m.AsOf = res.Meta.MarketTime
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["index_value"] = "points"
		m.Units["change"] = "points"
		m.Units["change_percent"] = "percentage"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// SymbolInfoTool returns specification for get_symbol_info.
func SymbolInfoTool() mcp.Tool {
	return mcp.NewTool(
		"get_symbol_info",
		mcp.WithDescription("Get fundamental instrument profile including InsCode, ISIN, base volume, total shares, sector, and price bands."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, کگل, خودرو) or numeric InsCode (e.g. 35700344742885862)"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SymbolInfoHandler creates handler for get_symbol_info.
func SymbolInfoHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol_or_inscode")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol_or_inscode' is required and must be non-empty", false, nil)
		}

		res, err := client.GetSymbolInfo(ctx, sym)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.TradingDate = res.Meta.MarketDate
		m.AsOf = res.Meta.MarketTime
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["shares_count"] = "shares"
		m.Units["base_volume"] = "shares"
		m.Units["price"] = "IRR"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// SymbolPriceTool returns specification for get_symbol_price.
func SymbolPriceTool() mcp.Tool {
	return mcp.NewTool(
		"get_symbol_price",
		mcp.WithDescription("Get latest accessible price data: closing price, last trade, first/min/max of day, volume, value, and trading state."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, کگل) or numeric InsCode"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SymbolPriceHandler creates handler for get_symbol_price.
func SymbolPriceHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol_or_inscode")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol_or_inscode' is required and must be non-empty", false, nil)
		}

		res, err := client.GetSymbolPrice(ctx, sym)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.AsOf = res.LastTradeTime
		m.TradingDate = res.Meta.MarketDate
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["price"] = "IRR"
		m.Units["volume"] = "shares"
		m.Units["value"] = "IRR"
		meta := &m

		warning := contract.Warning{
			Code:     "UNADJUSTED_PRICE",
			Message:  "Price values are raw and unadjusted for corporate actions or capital increases (بدون تعدیل)",
			Severity: "info",
		}

		return contract.ToToolResult(contract.Success(res, meta, warning))
	}
}

// SymbolOrderBookTool returns specification for get_symbol_order_book.
func SymbolOrderBookTool() mcp.Tool {
	return mcp.NewTool(
		"get_symbol_order_book",
		mcp.WithDescription("Get best 5 bid and ask limits (order book depth) for an instrument."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, کگل) or numeric InsCode"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SymbolOrderBookHandler creates handler for get_symbol_order_book.
func SymbolOrderBookHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol_or_inscode")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol_or_inscode' is required and must be non-empty", false, nil)
		}

		res, err := client.GetSymbolOrderBook(ctx, sym)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.TradingDate = res.Meta.MarketDate
		m.AsOf = res.Meta.MarketTime
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["price"] = "IRR"
		m.Units["volume"] = "shares"
		m.Units["count"] = "orders"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// SymbolClientTypeTool returns specification for get_symbol_client_type.
func SymbolClientTypeTool() mcp.Tool {
	return mcp.NewTool(
		"get_symbol_client_type",
		mcp.WithDescription("Get individual vs institutional (حقیقی / حقوقی) buying and selling volumes, trade counts, and net money flow."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, کگل) or numeric InsCode"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SymbolClientTypeHandler creates handler for get_symbol_client_type.
func SymbolClientTypeHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol_or_inscode")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol_or_inscode' is required and must be non-empty", false, nil)
		}

		res, err := client.GetSymbolClientType(ctx, sym)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.TradingDate = res.Meta.MarketDate
		m.AsOf = res.Meta.MarketTime
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["volume"] = "shares"
		m.Units["count"] = "persons_or_institutions"
		m.Units["value"] = "IRR"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// SymbolHistoryTool returns specification for get_symbol_history.
func SymbolHistoryTool() mcp.Tool {
	return mcp.NewTool(
		"get_symbol_history",
		mcp.WithDescription("Get daily historical closing prices and trade metrics for an instrument with configurable record limit."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, کگل) or numeric InsCode"),
			mcp.Required(),
		),
		mcp.WithInteger(
			"limit",
			mcp.Description("Number of trading days to retrieve (1 to 100, default: 30)"),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SymbolHistoryHandler creates handler for get_symbol_history.
func SymbolHistoryHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol_or_inscode")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol_or_inscode' is required and must be non-empty", false, nil)
		}

		limit := req.GetInt("limit", 30)
		if limit < 1 {
			limit = 30
		}
		if limit > 100 {
			limit = 100
		}

		res, err := client.GetSymbolHistory(ctx, sym, limit)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.Meta.FetchedAt
		m.TradingDate = res.Meta.MarketDate
		m.AsOf = res.Meta.MarketTime
		m.IsCached = res.Meta.IsCached
		m.CacheAgeSec = res.Meta.CacheAgeSec
		m.Units["price"] = "IRR"
		m.Units["volume"] = "shares"
		m.Units["value"] = "IRR"
		meta := &m

		warning := contract.Warning{
			Code:     "UNADJUSTED_PRICE",
			Message:  "Historical price values are raw and unadjusted for capital increases or dividends (بدون تعدیل)",
			Severity: "info",
		}

		return contract.ToToolResult(contract.Success(res, meta, warning))
	}
}
