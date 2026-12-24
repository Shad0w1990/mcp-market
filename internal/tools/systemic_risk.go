package tools

import (
	"context"
	"math"
	"sync"
	"time"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// AssessSystemicRiskTool returns the specification for assess_systemic_risk.
func AssessSystemicRiskTool() mcp.Tool {
	return mcp.NewTool(
		"assess_systemic_risk",
		mcp.WithDescription("Preflight systemic risk gate to run BEFORE technical, fundamental, or multi-factor ranking analysis. Aggregates corroborated/official geopolitical and fiscal/budget/FX/rate events, macro indicators (CPI inflation, interbank rate, USD_FREE/USD_NIMA spread with strict live/stale status), overall index proximity to nominal/USD ATH, and session market breadth selling pressure. Unverified ('reported') events and stale offline baselines are excluded from the score and surfaced explicitly. Descriptive only: no trading advice or signals."),
		mcp.WithInteger("lookback_days", mcp.Description("Lookback window in days for recorded event cards (default 7, max 90).")),
		mcp.WithNumber("near_ath_pct", mcp.Description("Drawdown threshold (%) for near-ATH alert (default 5.0).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// buildSystemicRisk collects live context concurrently; individual upstream failures
// become explicit data_gaps instead of aborting the whole preflight report.
func buildSystemicRisk(ctx context.Context, client *tsetmc.Client, mp macro.Provider, lookbackDays int, nearATHPct float64) events.SystemicRiskReport {
	if lookbackDays <= 0 {
		lookbackDays = 7
	}
	if lookbackDays > 90 {
		lookbackDays = 90
	}

	var (
		wg         sync.WaitGroup
		breadth    *events.BreadthSnapshot
		ath        *events.ATHReport
		macroAxes  []events.MacroAxisInput
		freeToNima *float64
		eventCards []events.EventCard
	)

	if st, err := events.SharedEventStore(); err == nil {
		eventCards = st.List(100)
	}

	wg.Add(3)
	go func() {
		defer wg.Done()
		if client == nil {
			return
		}
		mw, ct, mwErr, _ := fetchWatchAndFlows(ctx, client)
		if mwErr == nil && mw != nil && len(mw.Items) > 0 {
			snap := events.ComputeBreadth(buildBreadthItems(mw), buildFlowInputs(ct))
			breadth = &snap
		}
	}()
	go func() {
		defer wg.Done()
		if mp == nil {
			return
		}
		snap, err := mp.GetSnapshot(ctx)
		if err != nil || snap == nil {
			return
		}
		var freeVal, nimaVal float64
		freeLive, nimaLive := false, false
		for _, ind := range snap.Indicators {
			st := indicatorDataStatus(ind)
			if ind.ID == "USD_FREE" && st == "live" && ind.Value > 0 {
				freeVal, freeLive = ind.Value, true
			}
			if ind.ID == "USD_NIMA" && st == "live" && ind.Value > 0 {
				nimaVal, nimaLive = ind.Value, true
			}
			macroAxes = append(macroAxes, events.MacroAxisInput{
				ID:         ind.ID,
				Name:       ind.Name,
				Value:      ind.Value,
				ChangePct:  ind.ChangePct,
				Unit:       ind.Unit,
				DataStatus: st,
				Source:     ind.Source,
			})
		}
		if freeLive && nimaLive {
			sp := math.Round(((freeVal-nimaVal)/nimaVal)*10000) / 100
			freeToNima = &sp
		}
	}()
	go func() {
		defer wg.Done()
		if client == nil {
			return
		}
		overallHist, err := client.GetIndexHistory(ctx, tsetmc.IndexInsCodeOverall, 0)
		if err != nil || overallHist == nil || len(overallHist.Records) == 0 {
			return
		}
		var ewPts []events.IndexPoint
		if ewHist, ewErr := client.GetIndexHistory(ctx, tsetmc.IndexInsCodeEqualWeighted, 120); ewErr == nil && ewHist != nil {
			ewPts = toIndexPoints(ewHist.Records)
		}
		usdMap := loadLiveUSDHistoryMap(ctx, mp)
		ath = events.ComputeATHReport(toIndexPoints(overallHist.Records), ewPts, usdMap, nearATHPct)
	}()
	wg.Wait()

	return events.AssessSystemicRisk(events.SystemicRiskInput{
		Now:           time.Now().UTC(),
		Events:        eventCards,
		EventLookback: time.Duration(lookbackDays) * 24 * time.Hour,
		Breadth:       breadth,
		ATH:           ath,
		MacroAxes:     macroAxes,
		FreeToNimaPct: freeToNima,
	})
}

// AssessSystemicRiskHandler creates the handler for assess_systemic_risk.
func AssessSystemicRiskHandler(client *tsetmc.Client, mp macro.Provider) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}
		lookback := req.GetInt("lookback_days", 7)
		nearPct := req.GetFloat("near_ath_pct", 5.0)

		report := buildSystemicRisk(ctx, client, mp, lookback, nearPct)

		var warnings []contract.Warning
		if len(report.DataGaps) > 0 {
			warnings = append(warnings, contract.Warning{
				Code:     "SYSTEMIC_DATA_GAPS",
				Message:  "Some systemic risk axes were unavailable or stale and were excluded from the score.",
				Severity: "info",
			})
		}

		m := contract.NewMeta("tsetmc.com+macro_live_provider+local_event_store")
		m.Calendar = "gregorian"
		m.Timezone = "Asia/Tehran"
		return contract.ToToolResult(contract.Success(report, &m, warnings...))
	}
}
