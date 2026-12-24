package tools

import (
	"context"
	"sync"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MarketBreadthTool returns the specification for get_market_breadth.
func MarketBreadthTool() mcp.Tool {
	return mcp.NewTool(
		"get_market_breadth",
		mcp.WithDescription("Measure how Tehran exchange stocks and funds actually reacted in the current (or last closed) session: advancing/declining counts, closes locked at upper/lower daily price limits, equal-weighted vs cap-weighted change, median change, equity turnover, real-vs-legal net flow, fund flows by bucket (fixed_income, gold, leveraged, equity, other_fund) with average NAV spread, weakest/strongest sectors with turnover share, real net flow and buyer power ratio, and a descriptive 0-100 selling-pressure score. Descriptive only: no trading signals, advice, or predictions."),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// MarketBreadthHandler creates the handler for get_market_breadth.
func MarketBreadthHandler(client *tsetmc.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		mw, ct, mwErr, ctErr := fetchWatchAndFlows(ctx, client)
		if mwErr != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, mwErr.Error(), true, nil)
		}
		if mw == nil || len(mw.Items) == 0 {
			return contract.ToErrorToolResult(contract.ErrUpstreamInvalidResponse, "TSETMC market watch returned no instruments", true, nil)
		}

		snap := events.ComputeBreadth(buildBreadthItems(mw), buildFlowInputs(ct))
		meta := breadthMeta(mw)

		if w := flowWarning(ctErr, snap); w != nil {
			return contract.ToToolResult(contract.Success(snap, meta, *w))
		}
		return contract.ToToolResult(contract.Success(snap, meta))
	}
}

// fetchWatchAndFlows concurrently loads the market watch and today's
// real/legal client-type volumes. The client-type error is non-fatal.
func fetchWatchAndFlows(ctx context.Context, client *tsetmc.Client) (*tsetmc.MarketWatchOutput, map[string]tsetmc.ClientTypeAllItem, error, error) {
	var (
		wg    sync.WaitGroup
		mw    *tsetmc.MarketWatchOutput
		mwErr error
		ct    map[string]tsetmc.ClientTypeAllItem
		ctErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		mw, mwErr = client.GetMarketWatch(ctx)
	}()
	go func() {
		defer wg.Done()
		ct, ctErr = client.GetClientTypeAll(ctx)
	}()
	wg.Wait()
	return mw, ct, mwErr, ctErr
}

func buildBreadthItems(mw *tsetmc.MarketWatchOutput) []events.BreadthItem {
	items := make([]events.BreadthItem, 0, len(mw.Items))
	for _, it := range mw.Items {
		items = append(items, events.BreadthItem{
			InsCode:        it.InsCode,
			Symbol:         it.Symbol,
			CompanyName:    it.CompanyName,
			Sector:         it.SectorName,
			BoardCode:      it.MarketBoardCode,
			YVal:           it.YVal,
			NAV:            it.NAV,
			Class:          events.ClassifyBoard(it.Flow, it.MarketBoardCode),
			Close:          it.ClosePrice,
			Last:           it.LastPrice,
			YesterdayClose: it.YesterdayPrice,
			UpperLimit:     it.PermittedMaxPrice,
			LowerLimit:     it.PermittedMinPrice,
			TotalShares:    it.TotalShares,
			Volume:         it.Volume,
			Value:          it.Value,
		})
	}
	return items
}

func buildFlowInputs(ct map[string]tsetmc.ClientTypeAllItem) map[string]events.FlowInput {
	if len(ct) == 0 {
		return nil
	}
	// In TSETMC client-type payloads, I = Individual (real/haghighi) and N = Non-individual (legal/hoghooghi).
	flows := make(map[string]events.FlowInput, len(ct))
	for insCode, f := range ct {
		flows[insCode] = events.FlowInput{
			BuyRealShares:   f.BuyIVolume,
			SellRealShares:  f.SellIVolume,
			BuyLegalShares:  f.BuyNVolume,
			SellLegalShares: f.SellNVolume,
			BuyRealCount:    f.BuyCountI,
			SellRealCount:   f.SellCountI,
		}
	}
	return flows
}

func breadthMeta(mw *tsetmc.MarketWatchOutput) *contract.Meta {
	m := contract.NewMeta("tsetmc.com")
	m.Calendar = "gregorian"
	m.Timezone = "Asia/Tehran"
	if mw.Meta.FetchedAt != "" {
		m.FetchedAt = mw.Meta.FetchedAt
	}
	m.TradingDate = mw.Meta.MarketDate
	m.AsOf = mw.Meta.MarketTime
	m.IsCached = mw.Meta.IsCached
	m.CacheAgeSec = mw.Meta.CacheAgeSec
	m.Units["price"] = "IRR"
	m.Units["volume"] = "SHARES"
	m.Units["equity_turnover_rial"] = "IRR"
	m.Units["real_net_value_rial"] = "IRR"
	m.Units["legal_net_value_rial"] = "IRR"
	m.Units["value_rial"] = "IRR"
	m.Units["change_pct"] = "percent"
	m.Units["abnormal_return_pct"] = "percentage_points"
	return &m
}

func flowWarning(ctErr error, snap events.BreadthSnapshot) *contract.Warning {
	if ctErr == nil && snap.Flows != nil {
		return nil
	}
	msg := "Real/legal client-type flow could not be attached; breadth and price statistics are unaffected."
	if ctErr != nil {
		msg = "Real/legal client-type flow unavailable (" + ctErr.Error() + "); breadth and price statistics are unaffected."
	}
	return &contract.Warning{
		Code:     "FLOWS_UNAVAILABLE",
		Message:  msg,
		Severity: "info",
	}
}
