package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"mcp-market/internal/contract"
	"mcp-market/internal/provider/codal"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// SearchCodalDisclosuresTool defines the specification for search_codal_disclosures.
func SearchCodalDisclosuresTool() mcp.Tool {
	return mcp.NewTool(
		"search_codal_disclosures",
		mcp.WithDescription("Search official Codal announcements and corporate disclosures with flexible filters (symbol, company, category, Shamsi date range)."),
		mcp.WithString(
			"symbol",
			mcp.Description("Optional ticker symbol (e.g. فولاد, فملی, شستا)"),
		),
		mcp.WithString(
			"company_name",
			mcp.Description("Optional company title keyword"),
		),
		mcp.WithInteger(
			"category",
			mcp.Description("Announcement category (-1: All, 1: Financial Statements, 2: Monthly Activity, 3: Assemblies, 4: Capital Increase, 5: Material Disclosures, 6: MD&A)"),
		),
		mcp.WithString(
			"letter_code",
			mcp.Description("Optional Codal letter code filter (e.g. ن-۳۱)"),
		),
		mcp.WithString(
			"from_date",
			mcp.Description("Start of date range in Shamsi calendar (YYYY/MM/DD, e.g. 1403/01/01)"),
		),
		mcp.WithString(
			"to_date",
			mcp.Description("End of date range in Shamsi calendar (YYYY/MM/DD, e.g. 1403/06/31)"),
		),
		mcp.WithInteger(
			"page",
			mcp.Description("Page number (1-indexed, default: 1)"),
		),
		mcp.WithInteger(
			"page_size",
			mcp.Description("Number of disclosures per page (1 to 20, default: 10)"),
		),
		mcp.WithBoolean(
			"audited_only",
			mcp.Description("Filter only audited financial filings (default: false)"),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// SearchCodalDisclosuresHandler creates the handler for search_codal_disclosures.
func SearchCodalDisclosuresHandler(client *codal.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		symbol := req.GetString("symbol", "")
		companyName := req.GetString("company_name", "")
		category := req.GetInt("category", -1)
		letterCode := req.GetString("letter_code", "")
		fromDate := req.GetString("from_date", "")
		toDate := req.GetString("to_date", "")
		page := req.GetInt("page", 1)
		pageSize := req.GetInt("page_size", 10)
		auditedOnly := req.GetBool("audited_only", false)

		if pageSize < 1 {
			pageSize = 10
		}
		if pageSize > 20 {
			pageSize = 20
		}

		res, err := client.SearchDisclosures(ctx, codal.SearchDisclosuresParams{
			Symbol:      symbol,
			CompanyName: companyName,
			Category:    category,
			LetterCode:  letterCode,
			FromDate:    fromDate,
			ToDate:      toDate,
			Page:        page,
			PageSize:    pageSize,
			AuditedOnly: auditedOnly,
		})
		if err != nil {
			if errors.Is(err, codal.ErrCodalBotDetected) {
				return contract.ToErrorToolResult(contract.ErrRateLimited, err.Error(), true, nil)
			}
			if errors.Is(err, codal.ErrInvalidShamsiDate) {
				return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("codal.ir")
		m.Calendar = "solar_hijri"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
		m.IsCached = res.FromCache
		m.CacheAgeSec = res.CacheAgeSec
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// GetCodalDisclosureTool defines the specification for get_codal_disclosure.
func GetCodalDisclosureTool() mcp.Tool {
	return mcp.NewTool(
		"get_codal_disclosure",
		mcp.WithDescription("Retrieve metadata and full source links for a specific Codal disclosure using its unique tracking number (TracingNo)."),
		mcp.WithInteger(
			"tracing_no",
			mcp.Description("Codal unique tracking number (e.g. 1605314)"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// GetCodalDisclosureHandler creates the handler for get_codal_disclosure.
func GetCodalDisclosureHandler(client *codal.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		tracingNo := int64(req.GetInt("tracing_no", 0))
		if tracingNo <= 0 {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'tracing_no' is required and must be a positive integer", false, nil)
		}

		res, err := client.GetDisclosureByTracingNo(ctx, tracingNo)
		if err != nil {
			if errors.Is(err, codal.ErrDisclosureNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Codal disclosure with tracing number %d was not found", tracingNo), false, nil)
			}
			if errors.Is(err, codal.ErrCodalBotDetected) {
				return contract.ToErrorToolResult(contract.ErrRateLimited, err.Error(), true, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("codal.ir")
		m.Calendar = "solar_hijri"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
		m.IsCached = res.FromCache
		m.CacheAgeSec = res.CacheAgeSec
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// GetCodalFinancialReportsTool defines specification for get_codal_financial_reports.
func GetCodalFinancialReportsTool() mcp.Tool {
	return mcp.NewTool(
		"get_codal_financial_reports",
		mcp.WithDescription("Search periodic financial statements (interim 3/6/9-month and 12-month annual reports) for a specific symbol."),
		mcp.WithString(
			"symbol",
			mcp.Description("Stock ticker symbol (e.g. فولاد, فملی, خودرو)"),
			mcp.Required(),
		),
		mcp.WithString(
			"from_date",
			mcp.Description("Optional Shamsi start date (YYYY/MM/DD)"),
		),
		mcp.WithString(
			"to_date",
			mcp.Description("Optional Shamsi end date (YYYY/MM/DD)"),
		),
		mcp.WithInteger(
			"page",
			mcp.Description("Page number (1-indexed, default: 1)"),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// GetCodalFinancialReportsHandler creates the handler for get_codal_financial_reports.
func GetCodalFinancialReportsHandler(client *codal.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol' is required and must be non-empty", false, nil)
		}

		fromDate := req.GetString("from_date", "")
		toDate := req.GetString("to_date", "")
		page := req.GetInt("page", 1)

		res, err := client.GetFinancialReports(ctx, sym, fromDate, toDate, page)
		if err != nil {
			if errors.Is(err, codal.ErrCodalBotDetected) {
				return contract.ToErrorToolResult(contract.ErrRateLimited, err.Error(), true, nil)
			}
			if errors.Is(err, codal.ErrInvalidShamsiDate) {
				return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("codal.ir")
		m.Calendar = "solar_hijri"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
		m.IsCached = res.FromCache
		m.CacheAgeSec = res.CacheAgeSec
		m.Units["financial_values"] = "as_stated_in_codal_report"
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}

// GetCodalAnnouncementSummaryTool defines the specification for get_codal_announcement_summary.
func GetCodalAnnouncementSummaryTool() mcp.Tool {
	return mcp.NewTool(
		"get_codal_announcement_summary",
		mcp.WithDescription("Get a structured, safe summary of an announcement with clear separation between extracted verified data and missing data."),
		mcp.WithInteger(
			"tracing_no",
			mcp.Description("Codal unique tracking number (e.g. 1605314)"),
			mcp.Required(),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// GetCodalAnnouncementSummaryHandler creates handler for get_codal_announcement_summary.
func GetCodalAnnouncementSummaryHandler(client *codal.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		tracingNo := int64(req.GetInt("tracing_no", 0))
		if tracingNo <= 0 {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'tracing_no' is required and must be a positive integer", false, nil)
		}

		res, err := client.GetAnnouncementSummary(ctx, tracingNo)
		if err != nil {
			if errors.Is(err, codal.ErrDisclosureNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Codal announcement with tracing number %d was not found", tracingNo), false, nil)
			}
			if errors.Is(err, codal.ErrCodalBotDetected) {
				return contract.ToErrorToolResult(contract.ErrRateLimited, err.Error(), true, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("codal.ir")
		m.Calendar = "solar_hijri"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
		m.IsCached = res.FromCache
		m.CacheAgeSec = res.CacheAgeSec
		meta := &m

		var warnings []contract.Warning
		for _, item := range res.MissingData {
			warnings = append(warnings, contract.Warning{
				Code:     "MISSING_SECTION",
				Message:  fmt.Sprintf("Missing or unextractable section: %s", item),
				Severity: "info",
			})
		}

		return contract.ToToolResult(contract.Success(res, meta, warnings...))
	}
}

// GetCodalCompanyReportsTool defines the specification for get_codal_company_reports.
func GetCodalCompanyReportsTool() mcp.Tool {
	return mcp.NewTool(
		"get_codal_company_reports",
		mcp.WithDescription("List all reports, disclosures, and announcements published by a specific company within a date range."),
		mcp.WithString(
			"symbol",
			mcp.Description("Company ticker symbol (e.g. فولاد)"),
			mcp.Required(),
		),
		mcp.WithString(
			"from_date",
			mcp.Description("Optional Shamsi start date (YYYY/MM/DD)"),
		),
		mcp.WithString(
			"to_date",
			mcp.Description("Optional Shamsi end date (YYYY/MM/DD)"),
		),
		mcp.WithInteger(
			"page",
			mcp.Description("Page number (1-indexed, default: 1)"),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// GetCodalCompanyReportsHandler creates the handler for get_codal_company_reports.
func GetCodalCompanyReportsHandler(client *codal.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		sym, err := req.RequireString("symbol")
		if err != nil || strings.TrimSpace(sym) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'symbol' is required and must be non-empty", false, nil)
		}

		fromDate := req.GetString("from_date", "")
		toDate := req.GetString("to_date", "")
		page := req.GetInt("page", 1)

		res, err := client.GetCompanyReports(ctx, sym, fromDate, toDate, page)
		if err != nil {
			if errors.Is(err, codal.ErrCodalBotDetected) {
				return contract.ToErrorToolResult(contract.ErrRateLimited, err.Error(), true, nil)
			}
			if errors.Is(err, codal.ErrInvalidShamsiDate) {
				return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		m := contract.NewMeta("codal.ir")
		m.Calendar = "solar_hijri"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
		m.IsCached = res.FromCache
		m.CacheAgeSec = res.CacheAgeSec
		meta := &m

		return contract.ToToolResult(contract.Success(res, meta))
	}
}
