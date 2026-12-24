package tools

import (
	"context"
	"strings"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type indexHistoryResponse struct {
	Index    string                      `json:"index"`
	InsCode  string                      `json:"ins_code"`
	ATH      *events.ATHReport           `json:"ath,omitempty"`
	Records  []tsetmc.IndexHistoryRecord `json:"records"`
	Returned int                         `json:"returned_records"`
}

// IndexHistoryTool returns the specification for get_index_history.
func IndexHistoryTool() mcp.Tool {
	return mcp.NewTool(
		"get_index_history",
		mcp.WithDescription("Fetch daily historical bars for Tehran Stock Exchange benchmark indices (overall TEDPIX or equal-weighted) via TSETMC GetIndexB2History. When include_ath=true (default), computes nominal all-time-high distance, near-ATH alert (default 5%), optional USD-adjusted ATH (only when live USD history overlaps), and 20/60-session divergence versus the equal-weighted index. Descriptive only."),
		mcp.WithString("index", mcp.Description("Target index: 'overall' (default, TEDPIX 32097828799138957), 'equal_weighted' (67130298613737946), or a numeric TSETMC index InsCode.")),
		mcp.WithInteger("limit", mcp.Description("Maximum number of most recent daily bars to return in 'records' (default 120, max 5000). Full history is used for ATH calculation.")),
		mcp.WithBoolean("include_ath", mcp.Description("Compute ATH proximity and equal-weight divergence metrics (default true).")),
		mcp.WithNumber("near_ath_pct", mcp.Description("Drawdown threshold (%) that triggers near_ath_alert (default 5.0).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// IndexHistoryHandler creates the handler for get_index_history.
func IndexHistoryHandler(client *tsetmc.Client, macroProvider macro.Provider) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		idxArg := strings.ToLower(strings.TrimSpace(req.GetString("index", "overall")))
		insCode := tsetmc.IndexInsCodeOverall
		idxLabel := "overall"
		switch idxArg {
		case "", "overall", "tedpix", "کل":
			insCode = tsetmc.IndexInsCodeOverall
			idxLabel = "overall"
		case "equal_weighted", "equal-weighted", "ew", "هم‌وزن", "هم وزن":
			insCode = tsetmc.IndexInsCodeEqualWeighted
			idxLabel = "equal_weighted"
		default:
			insCode = idxArg
			idxLabel = idxArg
		}

		limit := req.GetInt("limit", 120)
		if limit <= 0 {
			limit = 120
		}
		if limit > 5000 {
			limit = 5000
		}
		includeATH := req.GetBool("include_ath", true)
		nearPct := req.GetFloat("near_ath_pct", 5.0)

		fullHist, err := client.GetIndexHistory(ctx, insCode, 0)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		var ath *events.ATHReport
		var warnings []contract.Warning
		if includeATH && len(fullHist.Records) > 0 {
			var ewPts []events.IndexPoint
			if ewHist, ewErr := client.GetIndexHistory(ctx, tsetmc.IndexInsCodeEqualWeighted, 120); ewErr == nil {
				ewPts = toIndexPoints(ewHist.Records)
			} else {
				warnings = append(warnings, contract.Warning{
					Code:     "EW_HISTORY_UNAVAILABLE",
					Message:  "Equal-weighted index history unavailable; divergence omitted.",
					Severity: "info",
				})
			}

			usdMap := loadLiveUSDHistoryMap(ctx, macroProvider)
			if len(usdMap) == 0 {
				warnings = append(warnings, contract.Warning{
					Code:     "USD_HISTORY_UNAVAILABLE",
					Message:  "Live USD_FREE history unavailable; USD-adjusted ATH marked unavailable.",
					Severity: "info",
				})
			}
			ath = events.ComputeATHReport(toIndexPoints(fullHist.Records), ewPts, usdMap, nearPct)
		}

		recs := fullHist.Records
		if len(recs) > limit {
			recs = recs[len(recs)-limit:]
		}
		resp := indexHistoryResponse{
			Index:    idxLabel,
			InsCode:  insCode,
			ATH:      ath,
			Records:  recs,
			Returned: len(recs),
		}

		m := contract.NewMeta("tsetmc.com")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		m.FetchedAt = fullHist.Meta.FetchedAt
		m.TradingDate = fullHist.Meta.MarketDate
		m.IsCached = fullHist.Meta.IsCached
		m.CacheAgeSec = fullHist.Meta.CacheAgeSec
		m.Units["close"] = "POINTS"
		m.Units["drawdown_from_ath_pct"] = "percent"
		return contract.ToToolResult(contract.Success(resp, &m, warnings...))
	}
}

func toIndexPoints(recs []tsetmc.IndexHistoryRecord) []events.IndexPoint {
	out := make([]events.IndexPoint, len(recs))
	for i, r := range recs {
		out[i] = events.IndexPoint{
			DateGregorian: r.DateGregorian,
			DateShamsi:    r.DateShamsi,
			Close:         r.Close,
			High:          r.High,
		}
	}
	return out
}

func loadLiveUSDHistoryMap(ctx context.Context, mp macro.Provider) map[string]float64 {
	if mp == nil {
		return nil
	}
	// Only attach USD history when USD_FREE is live (never fabricate ATH using synthetic baseline history).
	if snap, err := mp.GetSnapshot(ctx); err == nil && snap != nil {
		for _, ind := range snap.Indicators {
			if ind.ID == "USD_FREE" && (!ind.IsAvailable || ind.IsStale) {
				return nil
			}
		}
	} else {
		return nil
	}
	ser, err := mp.GetHistory(ctx, "USD_FREE", 0)
	if err != nil || ser == nil || ser.IsSynthetic || len(ser.Points) == 0 {
		return nil
	}
	out := make(map[string]float64, len(ser.Points))
	for _, p := range ser.Points {
		if p.Date != "" && p.Value > 0 {
			out[p.Date] = p.Value
		}
	}
	return out
}
