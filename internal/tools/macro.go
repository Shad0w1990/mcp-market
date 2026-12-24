package tools

import (
	"context"
	"math"
	"strings"
	"time"

	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type macroIndicatorView struct {
	macro.MacroIndicator
	DataStatus string `json:"data_status"` // "live", "stale", or "unavailable"
}

type macroSnapshotResponse struct {
	Indicators          []macroIndicatorView `json:"indicators"`
	LiveCount           int                  `json:"live_count"`
	ManualIDs           []string             `json:"manual_ids,omitempty"`
	StaleIDs            []string             `json:"stale_ids"`
	FreeToNimaSpreadPct *float64             `json:"free_to_nima_spread_pct,omitempty"`
	History             *macro.MacroSeries   `json:"history,omitempty"`
	StatutoryDisclaimer string               `json:"statutory_disclaimer"`
}

func indicatorDataStatus(ind macro.MacroIndicator) string {
	if !ind.IsAvailable {
		return "unavailable"
	}
	if ind.IsManual {
		return "manual"
	}
	if ind.IsStale {
		return "stale"
	}
	return "live"
}

// RecordMacroOverrideTool returns the specification for record_macro_override.
func RecordMacroOverrideTool() mcp.Tool {
	return mcp.NewTool(
		"record_macro_override",
		mcp.WithDescription("Save a verified manual value (with mandatory source_name/source_url and RFC3339 published_at) for a macro indicator that lacks a live feed (e.g. official CBI INTERBANK_RATE) in %APPDATA%/IranMarketMCP/macro_overrides.json. Live API feeds always take precedence when reachable; overrides are labeled data_status='manual' (never disguised as live)."),
		mcp.WithString("id", mcp.Description("Canonical macro ID: INTERBANK_RATE, INFLATION_CPI, USD_FREE, USD_NIMA, BRENT_OIL, GOLD_OUNCE, COIN_EMAMI, COPPER_LME, or UREA_GLOBAL."), mcp.Required()),
		mcp.WithNumber("value", mcp.Description("Verified positive numeric value."), mcp.Required()),
		mcp.WithNumber("previous_value", mcp.Description("Optional prior value for change_pct calculation.")),
		mcp.WithString("unit", mcp.Description("Optional unit override.")),
		mcp.WithString("published_at", mcp.Description("Official publish timestamp in RFC3339 with timezone (e.g. 2026-12-20T12:00:00+03:30)."), mcp.Required()),
		mcp.WithString("source_name", mcp.Description("Official publisher name, e.g. Central Bank of Iran.")),
		mcp.WithString("source_url", mcp.Description("Official report URL (http/https).")),
		mcp.WithString("note", mcp.Description("Optional context note.")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(false),
	)
}

// RecordMacroOverrideHandler creates the handler for record_macro_override.
func RecordMacroOverrideHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}
		id, err := req.RequireString("id")
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'id' is required", false, nil)
		}
		val, err := req.RequireFloat("value")
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'value' is required and must be a number", false, nil)
		}
		pubRaw, err := req.RequireString("published_at")
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'published_at' is required (RFC3339)", false, nil)
		}
		pubAt, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(pubRaw))
		if parseErr != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Parameter 'published_at' must be valid RFC3339 with timezone", false, nil)
		}

		now := time.Now().UTC()
		ov := macro.MacroOverride{
			ID:            id,
			Value:         val,
			PreviousValue: req.GetFloat("previous_value", 0),
			Unit:          req.GetString("unit", ""),
			PublishedAt:   pubAt,
			SourceName:    req.GetString("source_name", ""),
			SourceURL:     req.GetString("source_url", ""),
			Note:          req.GetString("note", ""),
		}
		if err := ov.NormalizeAndValidate(now); err != nil {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, err.Error(), false, nil)
		}

		st, err := macro.SharedOverrideStore()
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "override store unavailable: "+err.Error(), true, nil)
		}
		saved, err := st.Set(ov)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "failed to save override: "+err.Error(), true, nil)
		}

		m := contract.NewMeta("local_macro_overrides")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(saved, &m))
	}
}

// MacroSnapshotTool returns the specification for get_macro_snapshot.
func MacroSnapshotTool() mcp.Tool {
	return mcp.NewTool(
		"get_macro_snapshot",
		mcp.WithDescription("Fetch Iranian and global macro indicators (USD_FREE, USD_NIMA, BRENT_OIL, GOLD_OUNCE, COIN_EMAMI, COPPER_LME, UREA_GLOBAL, INTERBANK_RATE, INFLATION_CPI) with explicit per-indicator data_status ('live', 'stale', or 'unavailable'). Offline baseline fallbacks (such as INTERBANK_RATE when no live source is wired) are strictly flagged 'stale' and never disguised as live. Descriptive only."),
		mcp.WithString("history_indicator", mcp.Description("Optional indicator ID (e.g. USD_FREE, COIN_EMAMI, GOLD_OUNCE, BRENT_OIL, INFLATION_CPI) to also include historical series.")),
		mcp.WithInteger("history_limit", mcp.Description("Maximum number of historical points to return when history_indicator is set (default 60, max 365).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// MacroSnapshotHandler creates the handler for get_macro_snapshot.
func MacroSnapshotHandler(mp macro.Provider) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}
		if mp == nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "macro provider is not configured", false, nil)
		}

		snap, err := mp.GetSnapshot(ctx)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		views := make([]macroIndicatorView, 0, len(snap.Indicators))
		var staleIDs []string
		var manualIDs []string
		liveCount := 0
		var usdFree, usdNima macro.MacroIndicator
		hasFree, hasNima := false, false

		for _, ind := range snap.Indicators {
			st := indicatorDataStatus(ind)
			switch st {
			case "live":
				liveCount++
			case "manual":
				manualIDs = append(manualIDs, ind.ID)
			default:
				staleIDs = append(staleIDs, ind.ID)
			}
			if ind.ID == "USD_FREE" && st == "live" && ind.Value > 0 {
				usdFree, hasFree = ind, true
			}
			if ind.ID == "USD_NIMA" && st == "live" && ind.Value > 0 {
				usdNima, hasNima = ind, true
			}
			views = append(views, macroIndicatorView{
				MacroIndicator: ind,
				DataStatus:     st,
			})
		}

		var spread *float64
		if hasFree && hasNima {
			v := math.Round(((usdFree.Value-usdNima.Value)/usdNima.Value)*10000) / 100
			spread = &v
		}

		var warnings []contract.Warning
		if len(staleIDs) > 0 {
			warnings = append(warnings, contract.Warning{
				Code:     "MACRO_STALE_FALLBACKS",
				Message:  "Some macro indicators are marked stale/unavailable and use offline baselines: " + strings.Join(staleIDs, ", "),
				Severity: "info",
			})
		}

		var hist *macro.MacroSeries
		if histID := strings.ToUpper(strings.TrimSpace(req.GetString("history_indicator", ""))); histID != "" {
			lim := req.GetInt("history_limit", 60)
			if lim <= 0 {
				lim = 60
			}
			if lim > 365 {
				lim = 365
			}
			h, hErr := mp.GetHistory(ctx, histID, lim)
			if hErr != nil {
				warnings = append(warnings, contract.Warning{
					Code:     "MACRO_HISTORY_UNAVAILABLE",
					Message:  hErr.Error(),
					Severity: "info",
				})
			} else {
				hist = h
				if h.IsSynthetic {
					warnings = append(warnings, contract.Warning{
						Code:     "SYNTHETIC_HISTORY",
						Message:  "Live history for " + histID + " is unavailable; returned series is offline_baseline (is_synthetic=true) and must not be used for regression.",
						Severity: "warning",
					})
				}
			}
		}

		resp := macroSnapshotResponse{
			Indicators:          views,
			LiveCount:           liveCount,
			ManualIDs:           manualIDs,
			StaleIDs:            staleIDs,
			FreeToNimaSpreadPct: spread,
			History:             hist,
			StatutoryDisclaimer: snap.StatutoryDisclaimer,
		}

		m := contract.NewMeta("macro_live_provider")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(resp, &m, warnings...))
	}
}

type factorSensitivityEntry struct {
	FactorID string                    `json:"factor_id"`
	Status   string                    `json:"status"` // "computed", "synthetic_skipped", or "unavailable"
	Windows  []macro.WindowSensitivity `json:"windows,omitempty"`
}

type assetMacroSensitivityResponse struct {
	Target  string                   `json:"target"`
	Samples int                      `json:"asset_samples"`
	Factors []factorSensitivityEntry `json:"factors"`
	Note    string                   `json:"note"`
}

// AssetMacroSensitivityTool returns the specification for get_asset_macro_sensitivity.
func AssetMacroSensitivityTool() mcp.Tool {
	return mcp.NewTool(
		"get_asset_macro_sensitivity",
		mcp.WithDescription("Compute rolling 20-day and 60-day return beta and Pearson correlation of a Tehran Stock Exchange symbol (or benchmark index) against live USD_FREE, COIN_EMAMI, and GOLD_OUNCE historical series. Skips synthetic/offline baseline histories and reports exact overlapping sample counts. Descriptive only."),
		mcp.WithString("symbol_or_inscode", mcp.Description("Symbol, InsCode, 'overall' (default TEDPIX), or 'equal_weighted'.")),
		mcp.WithInteger("limit", mcp.Description("Historical daily bars to fetch for the asset (default 120, max 300).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// AssetMacroSensitivityHandler creates the handler for get_asset_macro_sensitivity.
func AssetMacroSensitivityHandler(client *tsetmc.Client, mp macro.Provider) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}
		if mp == nil {
			return contract.ToErrorToolResult(contract.ErrInternal, "macro provider is not configured", false, nil)
		}

		target := strings.TrimSpace(req.GetString("symbol_or_inscode", "overall"))
		if target == "" {
			target = "overall"
		}
		lim := req.GetInt("limit", 120)
		if lim < 30 {
			lim = 30
		}
		if lim > 300 {
			lim = 300
		}

		assetPrices := make(map[string]float64)
		targetLower := strings.ToLower(target)
		if targetLower == "overall" || targetLower == "tedpix" || targetLower == "equal_weighted" || targetLower == tsetmc.IndexInsCodeOverall || targetLower == tsetmc.IndexInsCodeEqualWeighted {
			code := tsetmc.IndexInsCodeOverall
			if targetLower == "equal_weighted" || targetLower == tsetmc.IndexInsCodeEqualWeighted {
				code = tsetmc.IndexInsCodeEqualWeighted
			}
			hist, err := client.GetIndexHistory(ctx, code, lim)
			if err != nil {
				return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
			}
			for _, r := range hist.Records {
				if r.DateGregorian != "" && r.Close > 0 {
					assetPrices[r.DateGregorian] = r.Close
				}
			}
		} else {
			hist, err := client.GetSymbolHistory(ctx, target, lim)
			if err != nil {
				return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
			}
			for _, r := range hist.Records {
				if r.DateGregorian != "" && r.ClosingPrice > 0 {
					assetPrices[r.DateGregorian] = r.ClosingPrice
				}
			}
		}

		factorIDs := []string{"USD_FREE", "COIN_EMAMI", "GOLD_OUNCE"}
		entries := make([]factorSensitivityEntry, 0, len(factorIDs))
		var warnings []contract.Warning

		for _, fid := range factorIDs {
			ser, err := mp.GetHistory(ctx, fid, 0)
			if err != nil || ser == nil || len(ser.Points) == 0 {
				entries = append(entries, factorSensitivityEntry{FactorID: fid, Status: "unavailable"})
				continue
			}
			if ser.IsSynthetic {
				entries = append(entries, factorSensitivityEntry{FactorID: fid, Status: "synthetic_skipped"})
				warnings = append(warnings, contract.Warning{
					Code:     "FACTOR_HISTORY_SYNTHETIC",
					Message:  "Skipped " + fid + " because only synthetic offline baseline history was available.",
					Severity: "info",
				})
				continue
			}
			fPrices := make(map[string]float64, len(ser.Points))
			for _, p := range ser.Points {
				if p.Date != "" && p.Value > 0 {
					fPrices[p.Date] = p.Value
				}
			}
			entries = append(entries, factorSensitivityEntry{
				FactorID: fid,
				Status:   "computed",
				Windows:  macro.ComputeFactorSensitivity(assetPrices, fPrices, []int{20, 60}),
			})
		}

		resp := assetMacroSensitivityResponse{
			Target:  target,
			Samples: len(assetPrices),
			Factors: entries,
			Note:    "Historical return beta/correlation on overlapping Gregorian trading dates only; descriptive, not predictive.",
		}
		m := contract.NewMeta("tsetmc.com+macro_live_provider")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(resp, &m, warnings...))
	}
}
