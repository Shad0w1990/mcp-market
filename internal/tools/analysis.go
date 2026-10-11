package tools

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/contract"
	"mcp-market/internal/provider/tsetmc"
)

// AnalyzeSymbolTechnicalsTool returns the tool specification for analyze_symbol_technicals.
func AnalyzeSymbolTechnicalsTool() mcp.Tool {
	return mcp.NewTool(
		"analyze_symbol_technicals",
		mcp.WithDescription("Calculate deterministic technical indicators (SMA, EMA, Wilder's RSI, MACD, Bollinger Bands, ATR, volume SMA/ratio) on historical price series for a Tehran Stock Exchange symbol. No automated trading signals, financial advice, or LLM-generated recommendations are provided."),
		mcp.WithString(
			"symbol_or_inscode",
			mcp.Description("Persian ticker symbol (e.g. فولاد, شستا, خودرو) or numeric 12-digit InsCode"),
			mcp.Required(),
		),
		mcp.WithInteger(
			"limit",
			mcp.Description("Number of historical trading candles to retrieve (15 to 300, default: 60)"),
		),
		mcp.WithString(
			"price_source",
			mcp.Description("Price series to calculate indicators on: 'closing' (default, PClosing / قیمت پایانی) or 'last_trade' (PDrCotVal / آخرین معامله)"),
		),
		mcp.WithInteger(
			"rsi_period",
			mcp.Description("Wilder's RSI lookback period (default: 14)"),
		),
		mcp.WithInteger(
			"macd_fast",
			mcp.Description("MACD fast EMA period (default: 12)"),
		),
		mcp.WithInteger(
			"macd_slow",
			mcp.Description("MACD slow EMA period (default: 26)"),
		),
		mcp.WithInteger(
			"macd_signal",
			mcp.Description("MACD signal line EMA period (default: 9)"),
		),
		mcp.WithInteger(
			"bb_period",
			mcp.Description("Bollinger Bands period (default: 20)"),
		),
		mcp.WithNumber(
			"bb_std_mult",
			mcp.Description("Bollinger Bands standard deviation multiplier (default: 2.0)"),
		),
		mcp.WithInteger(
			"atr_period",
			mcp.Description("Average True Range (ATR) lookback period (default: 14)"),
		),
		mcp.WithInteger(
			"volume_sma_period",
			mcp.Description("Volume Simple Moving Average lookback period (default: 20)"),
		),
		mcp.WithReadOnlyHintAnnotation(true),
	)
}

// AnalyzeSymbolTechnicalsHandler creates the tool handler for analyze_symbol_technicals.
func AnalyzeSymbolTechnicalsHandler(client *tsetmc.Client) server.ToolHandlerFunc {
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

		limit := req.GetInt("limit", 60)
		if limit < 15 {
			limit = 15
		}
		if limit > 300 {
			limit = 300
		}

		// Configure indicator parameters
		cfg := technical.DefaultConfig()

		priceSource := strings.ToLower(strings.TrimSpace(req.GetString("price_source", "closing")))
		if priceSource == "last_trade" || priceSource == "closing" {
			cfg.PriceSource = priceSource
		} else {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, "Invalid price_source: must be either 'closing' or 'last_trade'", false, nil)
		}

		if rsiP := req.GetInt("rsi_period", 0); rsiP > 0 {
			cfg.RSIPeriod = rsiP
		}
		if fast := req.GetInt("macd_fast", 0); fast > 0 {
			cfg.MACDFast = fast
		}
		if slow := req.GetInt("macd_slow", 0); slow > 0 {
			cfg.MACDSlow = slow
		}
		if sig := req.GetInt("macd_signal", 0); sig > 0 {
			cfg.MACDSignal = sig
		}
		if cfg.MACDFast >= cfg.MACDSlow {
			return contract.ToErrorToolResult(contract.ErrInvalidArgument, fmt.Sprintf("Invalid MACD parameters: fast period (%d) must be strictly less than slow period (%d)", cfg.MACDFast, cfg.MACDSlow), false, nil)
		}

		if bbP := req.GetInt("bb_period", 0); bbP > 0 {
			cfg.BBPeriod = bbP
		}
		if bbMult := req.GetFloat("bb_std_mult", 0); bbMult > 0 {
			cfg.BBStdDevMult = bbMult
		}
		if atrP := req.GetInt("atr_period", 0); atrP > 0 {
			cfg.ATRPeriod = atrP
		}
		if volP := req.GetInt("volume_sma_period", 0); volP > 0 {
			cfg.VolumeSMAPeriod = volP
		}

		// Retrieve historical records from provider
		res, err := client.GetSymbolHistory(ctx, sym, limit)
		if err != nil {
			if errors.Is(err, tsetmc.ErrSymbolNotFound) {
				return contract.ToErrorToolResult(contract.ErrNotFound, fmt.Sprintf("Symbol or instrument code '%s' not found", sym), false, nil)
			}
			return contract.ToErrorToolResult(contract.ErrUpstreamUnavailable, err.Error(), true, nil)
		}

		if len(res.Records) == 0 {
			return contract.ToErrorToolResult(contract.ErrDataUnavailable, fmt.Sprintf("No historical trading candles returned for symbol '%s'", sym), false, nil)
		}

		// Convert upstream records to standard technical analysis Candle objects
		candles := make([]technical.Candle, 0, len(res.Records))
		var skippedInvalidCount int
		for _, r := range res.Records {
			if r.ClosingPrice <= 0 || math.IsNaN(r.ClosingPrice) || math.IsInf(r.ClosingPrice, 0) {
				skippedInvalidCount++
				continue
			}
			high := r.MaxPrice
			low := r.MinPrice
			if high <= 0 {
				high = r.ClosingPrice
			}
			if low <= 0 {
				low = r.ClosingPrice
			}
			if high < low {
				high, low = low, high
			}
			if r.ClosingPrice > high {
				high = r.ClosingPrice
			}
			if r.ClosingPrice < low {
				low = r.ClosingPrice
			}

			candles = append(candles, technical.Candle{
				Date:           r.DateGregorian,
				DateShamsi:     r.DateShamsi,
				DateRaw:        r.DateRaw,
				Open:           r.FirstPrice,
				High:           high,
				Low:            low,
				Close:          r.ClosingPrice,
				LastTrade:      r.LastTradePrice,
				YesterdayPrice: r.YesterdayPrice,
				Volume:         r.TradeVolume,
				Value:          r.TradeValue,
			})
		}

		if len(candles) == 0 {
			return contract.ToErrorToolResult(contract.ErrDataUnavailable, fmt.Sprintf("All historical candles have zero or invalid prices for symbol '%s'", sym), false, nil)
		}

		// Execute pure deterministic technical analysis engine
		analysis, err := technical.RunAnalysis(res.Symbol, res.InsCode, candles, cfg)
		if err != nil {
			return contract.ToErrorToolResult(contract.ErrInternal, fmt.Sprintf("Technical analysis calculation failed: %v", err), false, nil)
		}

		// Construct standard Response metadata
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

		warnings := []contract.Warning{
			{
				Code:     "UNADJUSTED_PRICE",
				Message:  "Historical prices are raw and unadjusted for capital increases or dividends (بدون تعدیل). Price drops due to corporate actions are not adjusted.",
				Severity: "info",
			},
		}

		if skippedInvalidCount > 0 {
			warnings = append(warnings, contract.Warning{
				Code:     "SKIPPED_INVALID_RECORDS",
				Message:  fmt.Sprintf("%d historical record(s) with non-positive or corrupted prices were skipped from technical analysis", skippedInvalidCount),
				Severity: "warning",
			})
		}

		// Minimum recommended history for standard default indicators is 35 candles (slow EMA 26 + signal 9)
		if len(candles) < 35 {
			warnings = append(warnings, contract.Warning{
				Code:     "INSUFFICIENT_HISTORY",
				Message:  fmt.Sprintf("Retrieved only %d trading days; indicators with long lookback (e.g. MACD slow=26 + signal=9, BB=20, SMA=50) require more data and return null during warm-up.", len(candles)),
				Severity: "warning",
			})
			return contract.ToToolResult(contract.PartialSuccess(analysis, meta, warnings...))
		}

		return contract.ToToolResult(contract.Success(analysis, meta, warnings...))
	}
}
