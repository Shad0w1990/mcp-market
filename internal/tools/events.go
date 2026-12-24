package tools

import (
	"context"
	"strings"
	"time"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RecordMarketEventTool returns the specification for record_market_event.
func RecordMarketEventTool() mcp.Tool {
	return mcp.NewTool(
		"record_market_event",
		mcp.WithDescription("Record a dated news or disclosure event card in the local event registry (%APPDATA%/IranMarketMCP/market_events.json) so later analysis can measure the market reaction to it. The card stores title, category, announcement time (RFC3339 with timezone), scope (market, sector, or symbols), optional expected direction, and provenance (source name/url, verification level). Recording the same title and announcement time twice returns the existing card. This only stores the event; it does not verify the news independently and never creates trading signals."),
		mcp.WithString("title", mcp.Description("Event headline in plain words (Persian or English)."), mcp.Required()),
		mcp.WithString("category", mcp.Description("Event category: DIVIDEND_CAPITAL, FX_POLICY, ENERGY_RATIONING, GEOPOLITICAL_STRESS, INTEREST_RATE_SHIFT, COMMODITY_SHOCK, FISCAL_BUDGET_POLICY, or OTHER."), mcp.Required()),
		mcp.WithString("announced_at", mcp.Description("When the news or disclosure was published, RFC3339 with timezone (e.g. 2026-12-20T10:00:00+03:30). Used for the event clock and duplicate detection."), mcp.Required()),
		mcp.WithString("scope", mcp.Description("Affected scope: market (whole equity market), sector (one or more sectors), or symbols (specific tickers)."), mcp.Required()),
		mcp.WithArray("sectors", mcp.Description("Sector names exactly as shown by TSETMC (required when scope=sector, optional otherwise)."), mcp.WithStringItems()),
		mcp.WithArray("symbols", mcp.Description("Ticker symbols or InsCodes affected (required when scope=symbols, optional otherwise)."), mcp.WithStringItems()),
		mcp.WithString("expected_direction", mcp.Description("Optional hypothesis of the analyst: negative, positive, mixed, or unknown (default unknown). Compared later with the observed move.")),
		mcp.WithString("source_name", mcp.Description("Where the news came from, e.g. a news agency, Telegram channel, or Codal.")),
		mcp.WithString("source_url", mcp.Description("Link to the report or disclosure (http/https). Required for corroborated or official verification.")),
		mcp.WithString("source_excerpt", mcp.Description("Optional short excerpt of the original claim.")),
		mcp.WithString("verification", mcp.Description("Evidence level: reported (default, single relay, not checked), corroborated (multiple independent sources, needs source_url), or official (Codal letter or regulator notice, needs source_url).")),
		mcp.WithString("verification_note", mcp.Description("Optional caveat, e.g. what remains unconfirmed.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	)
}

type recordMarketEventResponse struct {
	Event     events.EventCard `json:"event"`
	Duplicate bool             `json:"duplicate"`
}

// RecordMarketEventHandler creates the handler for record_market_event.
func RecordMarketEventHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		title, err := req.RequireString("title")
		if err != nil || strings.TrimSpace(title) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'title' is required and must be a non-empty string", false, nil)
		}
		category, err := req.RequireString("category")
		if err != nil || strings.TrimSpace(category) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'category' is required", false, nil)
		}
		announcedRaw, err := req.RequireString("announced_at")
		if err != nil || strings.TrimSpace(announcedRaw) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'announced_at' is required (RFC3339 with timezone)", false, nil)
		}
		announcedAt, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(announcedRaw))
		if parseErr != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'announced_at' must be RFC3339 with timezone, e.g. 2026-12-20T10:00:00+03:30", false, nil)
		}
		scope, err := req.RequireString("scope")
		if err != nil || strings.TrimSpace(scope) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'scope' is required (market, sector, or symbols)", false, nil)
		}

		now := time.Now().UTC()
		card := events.EventCard{
			Title:             title,
			Category:          events.EventCategory(category),
			AnnouncedAt:       announcedAt,
			Scope:             scope,
			Sectors:           req.GetStringSlice("sectors", nil),
			Symbols:           req.GetStringSlice("symbols", nil),
			ExpectedDirection: req.GetString("expected_direction", ""),
			SourceName:        req.GetString("source_name", ""),
			SourceURL:         req.GetString("source_url", ""),
			SourceExcerpt:     req.GetString("source_excerpt", ""),
			Verification:      req.GetString("verification", ""),
			VerificationNote:  req.GetString("verification_note", ""),
		}
		if err := card.NormalizeAndValidate(now); err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
		}

		store, err := events.SharedEventStore()
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "event registry unavailable: "+err.Error(), true, nil)
		}
		stored, existed, err := store.Add(card)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "could not persist event card: "+err.Error(), true, nil)
		}

		m := contract.NewMeta("local_event_store")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = now.Format(time.RFC3339)
		meta := &m

		resp := recordMarketEventResponse{Event: stored, Duplicate: existed}
		if existed {
			return contract.ToToolResult(contract.Success(resp, meta, contract.Warning{
				Code:     "EVENT_ALREADY_RECORDED",
				Message:  "An event card with the same title and announcement time already exists; the stored card was returned unchanged.",
				Severity: "info",
			}))
		}
		return contract.ToToolResult(contract.Success(resp, meta))
	}
}

// ListMarketEventsTool returns the specification for list_market_events.
func ListMarketEventsTool() mcp.Tool {
	return mcp.NewTool(
		"list_market_events",
		mcp.WithDescription("List recorded event cards from the local event registry, newest announcement first, so an event_id can be picked for get_event_impact."),
		mcp.WithInteger("limit", mcp.Description("Maximum number of cards to return (default 20, max 100).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

type listMarketEventsResponse struct {
	Count  int                `json:"count"`
	Events []events.EventCard `json:"events"`
}

// ListMarketEventsHandler creates the handler for list_market_events.
func ListMarketEventsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		limit := req.GetInt("limit", 20)
		if limit <= 0 {
			limit = 20
		}
		if limit > 100 {
			limit = 100
		}

		store, err := events.SharedEventStore()
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "event registry unavailable: "+err.Error(), true, nil)
		}
		list := store.List(limit)
		if list == nil {
			list = []events.EventCard{}
		}

		m := contract.NewMeta("local_event_store")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(listMarketEventsResponse{Count: len(list), Events: list}, &m))
	}
}

// GetEventImpactTool returns the specification for get_event_impact.
func GetEventImpactTool() mcp.Tool {
	return mcp.NewTool(
		"get_event_impact",
		mcp.WithDescription("Join a recorded event card with the measured Tehran market reaction in the current (or last closed) session: full market breadth snapshot (advancers/decliners, last trades locked at upper/lower price limits, turnover, real-vs-legal net flow, selling-pressure score), the card's sectors and their median changes, each affected symbol's change and abnormal return versus its sector (or market) median, and whether the observed direction matched the card's expected direction. Descriptive association only: no trading signals, advice, or causal claims."),
		mcp.WithString("event_id", mcp.Description("Event card ID returned by record_market_event or list_market_events (e.g. evt_0123456789ab)."), mcp.Required()),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// GetEventImpactHandler creates the handler for get_event_impact.
func GetEventImpactHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		eventID, err := req.RequireString("event_id")
		if err != nil || strings.TrimSpace(eventID) == "" {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'event_id' is required", false, nil)
		}

		store, storeErr := events.SharedEventStore()
		if storeErr != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "event registry unavailable: "+storeErr.Error(), true, nil)
		}
		card, ok := store.Get(eventID)
		if !ok {
			return contract.ToErrorToolResult(contract.ErrNotFound, "No event card found for event_id "+strings.TrimSpace(eventID)+"; record it first with record_market_event or check list_market_events", false, nil)
		}

		mw, ct, mwErr, ctErr := fetchWatchAndFlows(ctx, client)
		if mwErr != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, mwErr.Error(), true, nil)
		}
		if mw == nil || len(mw.Items) == 0 {
			return contract.ToErrorToolResult(contract.ErrUpstreamInvalidResponse, "TSETMC market watch returned no instruments", true, nil)
		}

		items := buildBreadthItems(mw)
		snap := events.ComputeBreadth(items, buildFlowInputs(ct))
		report := events.ComputeImpact(card, items, snap, time.Now().UTC())
		meta := breadthMeta(mw)

		if w := flowWarning(ctErr, snap); w != nil {
			return contract.ToToolResult(contract.Success(report, meta, *w))
		}
		return contract.ToToolResult(contract.Success(report, meta))
	}
}
