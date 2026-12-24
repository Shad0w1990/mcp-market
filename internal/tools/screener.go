package tools

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/macro"
	"mcp-market/internal/analysis/screener"
	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type screenStocksResponse struct {
	SystemicRisk *events.SystemicRiskReport `json:"systemic_risk,omitempty"`
	PresetID     string                     `json:"preset_id"`
	EnrichedBars int                        `json:"enriched_symbols"`
	Screening    *screener.ScreeningResult  `json:"screening"`
}

// ScreenStocksTool returns the specification for screen_stocks.
func ScreenStocksTool() mcp.Tool {
	return mcp.NewTool(
		"screen_stocks",
		mcp.WithDescription("Run the deterministic multi-factor quantitative screener over live Tehran Stock Exchange equities (excluding rights, funds, bonds, and derivatives). Optionally runs the assess_systemic_risk preflight gate first (include_systemic_risk=true by default) and enriches the top liquid candidates with historical MA cross (SMA20/SMA50), RSI(14), MACD histogram, MFI(14), Rolling VWAP(20), and volume ratio. Uses winsorized/percentile/minmax normalization and never substitutes zero for missing factors such as Codal-based piotroski_f_score. Output is a descriptive quantitative ranking only, never buy/sell recommendations."),
		mcp.WithString("preset_id", mcp.Description("Built-in preset ID: 'builtin_multifactor_descriptive' (default), 'builtin_buyer_power_liquidity', 'builtin_value_roe', 'builtin_momentum_reversal', or 'builtin_volume_spike'.")),
		mcp.WithInteger("top_n", mcp.Description("Maximum number of top-ranked symbols to return (default 10, max 50).")),
		mcp.WithString("normalization", mcp.Description("Override factor normalization: 'winsorized' (5th-95th clipped min-max), 'percentile' (rank 0..1), or 'minmax'.")),
		mcp.WithNumber("min_trade_value", mcp.Description("Optional override for minimum daily trade value in Rials.")),
		mcp.WithInteger("enrich_limit", mcp.Description("Number of top liquid candidates to enrich with 75-session historical technicals (default 20, max 40, 0 to skip history calls).")),
		mcp.WithBoolean("include_systemic_risk", mcp.Description("Run and attach the descriptive systemic risk preflight report before ranking (default true).")),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// ScreenStocksHandler creates the handler for screen_stocks.
func ScreenStocksHandler(client *tsetmc.Client, mp macro.Provider) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-ctx.Done():
			return contract.ToErrorToolResult(contract.ErrUpstreamTimeout, "request canceled or timed out", true, nil)
		default:
		}

		presetID := strings.TrimSpace(req.GetString("preset_id", "builtin_multifactor_descriptive"))
		var cfg screener.ScreenerConfig
		found := false
		for _, p := range screener.GetBuiltinPresets(time.Now().UTC()) {
			if p.ID == presetID {
				cfg = p.Config
				found = true
				break
			}
		}
		if !found {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Unknown preset_id: "+presetID, false, nil)
		}

		if topN := req.GetInt("top_n", 10); topN > 0 {
			if topN > 50 {
				topN = 50
			}
			cfg.TopN = topN
		}
		if norm := strings.ToLower(strings.TrimSpace(req.GetString("normalization", ""))); norm != "" {
			switch norm {
			case "minmax", "winsorized", "percentile":
				cfg.Normalization = norm
			default:
				return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Invalid normalization: must be 'minmax', 'winsorized', or 'percentile'", false, nil)
			}
		}
		if minVal := req.GetFloat("min_trade_value", -1); minVal >= 0 {
			cfg.MinTradeValue = minVal
		}
		enrichLimit := req.GetInt("enrich_limit", 20)
		if enrichLimit < 0 {
			enrichLimit = 0
		}
		if enrichLimit > 40 {
			enrichLimit = 40
		}
		includeRisk := req.GetBool("include_systemic_risk", true)

		mw, ct, mwErr, ctErr := fetchWatchAndFlows(ctx, client)
		if mwErr != nil {
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, mwErr.Error(), true, nil)
		}
		if mw == nil || len(mw.Items) == 0 {
			return contract.ToErrorToolResult(contract.ErrUpstreamInvalidResponse, "TSETMC market watch returned no instruments", true, nil)
		}

		universe := buildScreenerUniverse(mw, ct)
		enriched := enrichUniverseTechnicals(ctx, client, universe, enrichLimit)

		var sysRisk *events.SystemicRiskReport
		if includeRisk {
			sr := buildSystemicRisk(ctx, client, mp, 7, 5.0)
			sysRisk = &sr
		}

		res, err := screener.NewEngine().Screen(universe, cfg)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, err.Error(), false, nil)
		}

		var warnings []contract.Warning
		if ctErr != nil {
			warnings = append(warnings, contract.Warning{
				Code:     "FLOWS_UNAVAILABLE",
				Message:  "Client-type flows unavailable; buyer_power_ratio and individual_net_vol omitted.",
				Severity: "info",
			})
		}
		warnings = append(warnings, contract.Warning{
			Code:     "PIOTROSKI_REQUIRES_CODAL",
			Message:  "piotroski_f_score requires two sequential Codal financial reports and is marked missing_or_warmup on live MarketWatch screening (not replaced with zero).",
			Severity: "info",
		})

		out := screenStocksResponse{
			SystemicRisk: sysRisk,
			PresetID:     presetID,
			EnrichedBars: enriched,
			Screening:    res,
		}
		meta := breadthMeta(mw)
		return contract.ToToolResult(contract.Success(out, meta, warnings...))
	}
}

func buildScreenerUniverse(mw *tsetmc.MarketWatchOutput, ct map[string]tsetmc.ClientTypeAllItem) []screener.SymbolData {
	universe := make([]screener.SymbolData, 0, len(mw.Items))
	for _, it := range mw.Items {
		if events.ClassifyBoard(it.Flow, it.MarketBoardCode) != events.ClassStock {
			continue
		}
		chgLast := 0.0
		chgClose := 0.0
		if it.YesterdayPrice > 0 {
			chgLast = ((it.LastPrice - it.YesterdayPrice) / it.YesterdayPrice) * 100.0
			chgClose = ((it.ClosePrice - it.YesterdayPrice) / it.YesterdayPrice) * 100.0
		}
		locked := it.PermittedMaxPrice > 0 && it.PermittedMinPrice > 0 &&
			(it.LastPrice >= it.PermittedMaxPrice || it.LastPrice <= it.PermittedMinPrice) &&
			(len(it.Asks) == 0 || len(it.Bids) == 0)

		metrics := make(map[string]float64)
		missing := []string{"piotroski_f_score"}

		if it.PE > 0 && !math.IsNaN(it.PE) && !math.IsInf(it.PE, 0) {
			metrics["pe_ratio"] = it.PE
		} else {
			missing = append(missing, "pe_ratio")
		}
		if it.ClosePrice > 0 {
			metrics["last_to_close_spread"] = ((it.LastPrice - it.ClosePrice) / it.ClosePrice) * 100.0
		}
		if f, ok := ct[it.InsCode]; ok {
			netI := float64(f.BuyIVolume - f.SellIVolume)
			metrics["individual_net_vol"] = netI
			if f.BuyCountI > 0 && f.SellCountI > 0 && f.SellIVolume > 0 {
				pcBuy := float64(f.BuyIVolume) / float64(f.BuyCountI)
				pcSell := float64(f.SellIVolume) / float64(f.SellCountI)
				if pcSell > 0 {
					metrics["buyer_power_ratio"] = pcBuy / pcSell
				}
			}
		} else {
			missing = append(missing, "buyer_power_ratio", "individual_net_vol")
		}

		universe = append(universe, screener.SymbolData{
			Symbol:          it.Symbol,
			InsCode:         it.InsCode,
			CompanyName:     it.CompanyName,
			Status:          "A",
			IsSuspended:     it.Volume == 0 && it.TradesCount == 0,
			IsLockedQueue:   locked,
			LastPrice:       it.LastPrice,
			ClosePrice:      it.ClosePrice,
			YesterdayPrice:  it.YesterdayPrice,
			PriceChangePct:  math.Round(chgLast*100) / 100,
			CloseChangePct:  math.Round(chgClose*100) / 100,
			Volume:          it.Volume,
			Value:           it.Value,
			TradesCount:     it.TradesCount,
			Metrics:         metrics,
			StringMetrics:   map[string]string{"sector": it.SectorName},
			MissingOrWarmup: missing,
		})
	}
	return universe
}

func enrichUniverseTechnicals(ctx context.Context, client *tsetmc.Client, universe []screener.SymbolData, limit int) int {
	if limit <= 0 || len(universe) == 0 || client == nil {
		return 0
	}
	idx := make([]int, 0, len(universe))
	for i := range universe {
		if !universe[i].IsSuspended && universe[i].Value > 0 {
			idx = append(idx, i)
		}
	}
	sort.Slice(idx, func(a, b int) bool {
		return universe[idx[a]].Value > universe[idx[b]].Value
	})
	if len(idx) > limit {
		idx = idx[:limit]
	}

	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	var mu sync.Mutex
	enriched := 0

	for _, uIdx := range idx {
		uIdx := uIdx
		insCode := universe[uIdx].InsCode
		sym := universe[uIdx].Symbol
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			hist, err := client.GetRawSymbolHistory(ctx, insCode, sym, 75)
			if err != nil || hist == nil || len(hist.Records) < 16 {
				return
			}
			// History arrives descending; reverse to ascending for indicators.
			recs := make([]tsetmc.HistoryDailyRecord, len(hist.Records))
			for i, r := range hist.Records {
				recs[len(hist.Records)-1-i] = r
			}
			closes := make([]float64, len(recs))
			bars := make([]features.Bar, len(recs))
			for i, r := range recs {
				closes[i] = r.ClosingPrice
				bars[i] = features.Bar{
					Date:   r.DateGregorian,
					High:   r.MaxPrice,
					Low:    r.MinPrice,
					Close:  r.ClosingPrice,
					Volume: r.TradeVolume,
					Value:  r.TradeValue,
				}
			}
			last := len(closes) - 1
			vals := make(map[string]float64)

			if sma20, err := technical.CalculateSMA(closes, 20); err == nil && sma20[last] != nil {
				vals["sma_20"] = *sma20[last]
				if sma50, err50 := technical.CalculateSMA(closes, 50); err50 == nil && sma50[last] != nil && *sma50[last] > 0 {
					vals["sma_50"] = *sma50[last]
					vals["ma_cross_20_50"] = ((*sma20[last] - *sma50[last]) / *sma50[last]) * 100.0
				}
			}
			if rsi, err := technical.CalculateRSI(closes, 14); err == nil && rsi[last] != nil {
				vals["rsi_14"] = *rsi[last]
			}
			if macd, err := technical.CalculateMACD(closes, 12, 26, 9); err == nil && macd[last] != nil && macd[last].Histogram != nil {
				vals["macd_hist"] = *macd[last].Histogram
			}
			if mfi := features.CalculateMFI(bars, 14); len(mfi) > last && mfi[last] != nil {
				vals["mfi_14"] = *mfi[last]
			}
			if vwap := features.CalculateRollingVWAP(bars, 20); len(vwap) > last && vwap[last] != nil && *vwap[last] > 0 {
				vals["rolling_vwap_20"] = *vwap[last]
				vals["close_to_vwap20_pct"] = ((closes[last] - *vwap[last]) / *vwap[last]) * 100.0
			}
			if len(bars) >= 21 {
				var sumVol float64
				for i := last - 20; i < last; i++ {
					sumVol += float64(bars[i].Volume)
				}
				if sumVol > 0 {
					vals["volume_ratio"] = float64(bars[last].Volume) / (sumVol / 20.0)
				}
			}

			mu.Lock()
			for k, v := range vals {
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					universe[uIdx].Metrics[k] = math.Round(v*10000) / 10000
				}
			}
			enriched++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return enriched
}
