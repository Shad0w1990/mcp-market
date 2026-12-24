// Command export-features fetches historical daily bars, client-type flows,
// and benchmark indices from TSETMC, applies recorded corporate-action
// adjustments, computes stationary point-in-time features via
// internal/analysis/features.DefaultRegistry(), and writes JSONL files ready
// for the Python ML pipeline in ml/.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"mcp-market/internal/analysis/adjust"
	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/limits"
	"mcp-market/internal/provider/tsetmc"
)

// directStationaryFeatures are registered features already dimensionless or
// bounded across prices and instruments (no forward-only, no raw prices).
// momentum_12_1 needs 253 warmup bars, so it only materializes on deep history
// exports (>=300 bars); the trainer drops it automatically on short windows.
var directStationaryFeatures = []string{
	"reg_slope_20",
	"roc_10",
	"roc_20",
	"momentum_12_1",
	"rsi_14",
	"stoch_k_14_3",
	"stoch_d_14_3",
	"cci_20",
	"williams_r_14",
	"realized_vol_20",
	"bb_percent_b_20",
	"bb_bandwidth_20",
	"adx_14",
	"plus_di_14",
	"minus_di_14",
	"aroon_osc_25",
	"trix_15",
	"ppo_12_26",
	"stoch_rsi_14",
	"ulcer_index_14",
	"rolling_mdd_20",
	"parkinson_vol_20",
	"garman_klass_vol_20",
	"censored_vol_60",
	"vol_ratio_20",
	"vol_zscore_20",
	"turnover_ratio",
	"amihud_20",
	"cmf_20",
	"mfi_14",
	"buyer_power_ratio",
	"last_to_close_spread",
	"return_skewness_20",
	"return_kurtosis_20",
	"return_autocorr_20",
	"limit_touch_count_20",
	"limit_lock_count_20",
}

// derivedPriceFeatures are fetched from the registry strictly to compute
// dimensionless ratios relative to close/other MAs/vol_sma_20.
var derivedPriceFeatures = []string{
	"sma_20",
	"sma_50",
	"ema_12",
	"ema_26",
	"atr_14",
	"rolling_vwap_20",
	"vol_sma_20",
	"net_individual_volume",
}

// ExportRow is one (date, symbol) point-in-time record.
// Missing or warmup features are omitted (nil) instead of zero-filled.
type ExportRow struct {
	Date            string             `json:"date"`
	Symbol          string             `json:"symbol"`
	InsCode         string             `json:"ins_code"`
	SectorCode      string             `json:"sector_code,omitempty"`
	Close           float64            `json:"close"`
	YesterdayPrice  float64            `json:"yesterday_price"`
	Volume          int64              `json:"volume"`
	Value           float64            `json:"value"`
	TradesCount     int64              `json:"trades_count"`
	PE              *float64           `json:"pe,omitempty"`
	BandPctAtT      float64            `json:"band_pct_at_t"`
	IsUpperLocked   int                `json:"is_upper_locked"`
	IsLowerLocked   int                `json:"is_lower_locked"`
	IsLimitLocked   int                `json:"is_limit_locked"`
	GapFlag         int                `json:"gap_flag"`
	HasClientType   int                `json:"has_client_type"`
	EWRet1D         *float64           `json:"ew_ret_1d,omitempty"`
	OverallRet1D    *float64           `json:"overall_ret_1d,omitempty"`
	EWDrawdownATH   *float64           `json:"ew_drawdown_ath_pct,omitempty"`
	OverallMinusEW2 *float64           `json:"overall_minus_ew_20d,omitempty"`
	Features        map[string]float64 `json:"features"`
}

// IndexRow stores daily benchmark context aligned to Gregorian date.
type IndexRow struct {
	Date               string   `json:"date"`
	OverallClose       *float64 `json:"overall_close,omitempty"`
	OverallRet1D       *float64 `json:"overall_ret_1d,omitempty"`
	EWClose            *float64 `json:"ew_close,omitempty"`
	EWRet1D            *float64 `json:"ew_ret_1d,omitempty"`
	EWDrawdownATHPct   *float64 `json:"ew_drawdown_ath_pct,omitempty"`
	OverallMinusEW20D  *float64 `json:"overall_minus_ew_20d,omitempty"`
}

func main() {
	outDir := flag.String("out", filepath.Join("ml", "data"), "output directory for JSONL dataset")
	topN := flag.Int("top", 120, "number of most liquid equities from MarketWatch to export")
	limit := flag.Int("limit", 1200, "daily history bars per symbol (max 4000 via deep history; ~250 bars/trading year)")
	minBars := flag.Int("min-bars", 80, "minimum valid bars required to include a symbol")
	skipClientType := flag.Bool("no-client-type", false, "skip historical client-type fetches")
	flag.Parse()

	log.SetFlags(log.Ldate | log.Ltime | log.LUTC)
	log.SetPrefix("[export-features] ")

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", *outDir, err)
	}

	ctx := context.Background()
	opts := tsetmc.DefaultClientOptions()
	// Gentle RPS so bulk export stays friendly to TSETMC.
	opts.RateLimitRPS = 3.0
	opts.Burst = 5
	opts.MaxConcurrent = 4
	client := tsetmc.NewClient(opts)

	actionStore, err := adjust.NewActionStore(adjust.DefaultActionStorePath())
	if err != nil {
		log.Printf("warning: action store unavailable (%v); continuing with gap detection only", err)
	}

	log.Printf("fetching benchmark indices...")
	overallIdx, err := client.GetIndexHistory(ctx, tsetmc.IndexInsCodeOverall, 1500)
	if err != nil {
		log.Fatalf("overall index history failed: %v", err)
	}
	ewIdx, err := client.GetIndexHistory(ctx, tsetmc.IndexInsCodeEqualWeighted, 1500)
	if err != nil {
		log.Fatalf("equal-weighted index history failed: %v", err)
	}
	indexByDate, indexRows := buildIndexContext(overallIdx.Records, ewIdx.Records)
	idxPath := filepath.Join(*outDir, "market_indices.jsonl")
	if err := writeJSONL(idxPath, indexRows); err != nil {
		log.Fatalf("write %s: %v", idxPath, err)
	}
	log.Printf("wrote %d index rows -> %s", len(indexRows), idxPath)

	log.Printf("fetching MarketWatch universe...")
	mw, err := client.GetMarketWatch(ctx)
	if err != nil {
		log.Fatalf("market watch failed: %v", err)
	}
	candidates := selectLiquidStocks(mw.Items, *topN)
	log.Printf("selected %d liquid equities (survivorship caveat: active MarketWatch snapshot)", len(candidates))

	reg := features.DefaultRegistry()
	featPath := filepath.Join(*outDir, "features_daily.jsonl")
	f, err := os.Create(featPath)
	if err != nil {
		log.Fatalf("create %s: %v", featPath, err)
	}
	defer f.Close()
	bw := bufio.NewWriterSize(f, 1<<20)
	enc := json.NewEncoder(bw)

	totalRows := 0
	exportedSymbols := 0
	skippedSymbols := 0

	for idx, it := range candidates {
		hist, err := client.GetRawSymbolHistoryDeep(ctx, it.InsCode, it.Symbol, *limit)
		if err != nil || hist == nil || len(hist.Records) < *minBars {
			skippedSymbols++
			if err != nil {
				log.Printf("[%d/%d] %s skipped: %v", idx+1, len(candidates), it.Symbol, err)
			}
			continue
		}

		var ctHist map[string]tsetmc.ClientTypeAllItem
		if !*skipClientType {
			ctHist, err = client.GetClientTypeHistory(ctx, it.InsCode)
			if err != nil {
				log.Printf("[%d/%d] %s client-type unavailable: %v", idx+1, len(candidates), it.Symbol, err)
				ctHist = nil
			}
		}

		var actions []adjust.CorporateAction
		if actionStore != nil {
			actions = actionStore.ForSymbol(it.Symbol, it.InsCode)
		}

		rows := buildSymbolRows(it, hist.Records, ctHist, actions, indexByDate, reg)
		for _, r := range rows {
			if err := enc.Encode(r); err != nil {
				log.Fatalf("encode row: %v", err)
			}
		}
		totalRows += len(rows)
		exportedSymbols++
		if (idx+1)%10 == 0 || idx+1 == len(candidates) {
			log.Printf("[%d/%d] exported %d symbols (%d rows so far)", idx+1, len(candidates), exportedSymbols, totalRows)
		}
	}

	if err := bw.Flush(); err != nil {
		log.Fatalf("flush %s: %v", featPath, err)
	}
	log.Printf("done: %d symbols exported (%d skipped), %d rows -> %s", exportedSymbols, skippedSymbols, totalRows, featPath)
}

func selectLiquidStocks(items []tsetmc.MarketWatchItem, topN int) []tsetmc.MarketWatchItem {
	stocks := make([]tsetmc.MarketWatchItem, 0, len(items))
	for _, it := range items {
		if events.ClassifyBoard(it.Flow, it.MarketBoardCode) != events.ClassStock {
			continue
		}
		if it.InsCode == "" || it.Value <= 0 {
			continue
		}
		stocks = append(stocks, it)
	}
	sort.Slice(stocks, func(i, j int) bool {
		return stocks[i].Value > stocks[j].Value
	})
	if topN > 0 && len(stocks) > topN {
		stocks = stocks[:topN]
	}
	return stocks
}

func buildIndexContext(overall, ew []tsetmc.IndexHistoryRecord) (map[string]IndexRow, []IndexRow) {
	byDate := map[string]*IndexRow{}
	get := func(d string) *IndexRow {
		if r, ok := byDate[d]; ok {
			return r
		}
		r := &IndexRow{Date: d}
		byDate[d] = r
		return r
	}
	for _, r := range overall {
		v := r.Close
		get(r.DateGregorian).OverallClose = &v
	}
	for _, r := range ew {
		v := r.Close
		get(r.DateGregorian).EWClose = &v
	}

	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	rows := make([]IndexRow, 0, len(dates))
	var ewATH float64
	var prevOverall, prevEW float64
	overallHistory := make([]float64, 0, len(dates))
	ewHistory := make([]float64, 0, len(dates))

	for _, d := range dates {
		r := byDate[d]
		if r.OverallClose != nil && *r.OverallClose > 0 {
			if prevOverall > 0 {
				ret := (*r.OverallClose - prevOverall) / prevOverall
				r.OverallRet1D = &ret
			}
			prevOverall = *r.OverallClose
			overallHistory = append(overallHistory, *r.OverallClose)
		} else {
			overallHistory = append(overallHistory, 0)
		}
		if r.EWClose != nil && *r.EWClose > 0 {
			if *r.EWClose > ewATH {
				ewATH = *r.EWClose
			}
			if ewATH > 0 {
				dd := ((*r.EWClose - ewATH) / ewATH) * 100.0
				r.EWDrawdownATHPct = &dd
			}
			if prevEW > 0 {
				ret := (*r.EWClose - prevEW) / prevEW
				r.EWRet1D = &ret
			}
			prevEW = *r.EWClose
			ewHistory = append(ewHistory, *r.EWClose)
		} else {
			ewHistory = append(ewHistory, 0)
		}
		if n := len(overallHistory); n > 20 {
			oNow, oPrev := overallHistory[n-1], overallHistory[n-21]
			eNow, ePrev := ewHistory[n-1], ewHistory[n-21]
			if oNow > 0 && oPrev > 0 && eNow > 0 && ePrev > 0 {
				div := ((oNow/oPrev - 1.0) - (eNow/ePrev - 1.0)) * 100.0
				r.OverallMinusEW20D = &div
			}
		}
		rows = append(rows, *r)
	}

	outMap := make(map[string]IndexRow, len(rows))
	for _, r := range rows {
		outMap[r.Date] = r
	}
	return outMap, rows
}

func buildSymbolRows(
	it tsetmc.MarketWatchItem,
	rawRecords []tsetmc.HistoryDailyRecord,
	ctHist map[string]tsetmc.ClientTypeAllItem,
	actions []adjust.CorporateAction,
	indexByDate map[string]IndexRow,
	reg *features.Registry,
) []ExportRow {
	recs := append([]tsetmc.HistoryDailyRecord(nil), rawRecords...)
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].DateGregorian < recs[j].DateGregorian
	})

	adjInput := make([]adjust.Bar, 0, len(recs))
	validRecs := make([]tsetmc.HistoryDailyRecord, 0, len(recs))
	for _, r := range recs {
		if r.ClosingPrice <= 0 || r.DateGregorian == "" {
			continue
		}
		adjInput = append(adjInput, adjust.Bar{
			Date:           r.DateGregorian,
			Open:           r.FirstPrice,
			High:           r.MaxPrice,
			Low:            r.MinPrice,
			Close:          r.ClosingPrice,
			LastTrade:      r.LastTradePrice,
			YesterdayPrice: r.YesterdayPrice,
			Volume:         r.TradeVolume,
			Value:          r.TradeValue,
		})
		validRecs = append(validRecs, r)
	}
	if len(adjInput) == 0 {
		return nil
	}

	adjRes := adjust.Apply(adjInput, actions, adjust.DefaultGapThresholdPct)
	gapDates := make(map[string]bool, len(adjRes.Summary.UnexplainedGaps))
	for _, g := range adjRes.Summary.UnexplainedGaps {
		gapDates[g.Date] = true
	}

	bars := make([]features.Bar, len(adjRes.Bars))
	hasCT := make([]bool, len(adjRes.Bars))
	for i, ab := range adjRes.Bars {
		t, _ := time.Parse("2006-01-02", ab.Date)
		b := features.Bar{
			Symbol:         it.Symbol,
			Date:           ab.Date,
			DateShamsi:     validRecs[i].DateShamsi,
			Time:           t,
			Open:           ab.Open,
			High:           ab.High,
			Low:            ab.Low,
			Close:          ab.Close,
			LastTrade:      ab.LastTrade,
			YesterdayPrice: ab.YesterdayPrice,
			Volume:         ab.Volume,
			Value:          ab.Value,
			TradesCount:    validRecs[i].TradeCount,
			SharesCount:    int64(it.TotalShares),
			SectorCode:     it.SectorCode,
		}
		if ctHist != nil {
			if ct, ok := ctHist[ab.Date]; ok {
				hasCT[i] = true
				b.IndividualBuyVol = ct.BuyIVolume
				b.IndividualBuyCount = ct.BuyCountI
				b.IndividualSellVol = ct.SellIVolume
				b.IndividualSellCount = ct.SellCountI
				b.InstitBuyVol = ct.BuyNVolume
				b.InstitBuyCount = ct.BuyCountN
				b.InstitSellVol = ct.SellNVolume
				b.InstitSellCount = ct.SellCountN
			}
		}
		bars[i] = b
	}

	series := make(map[string][]*float64, len(directStationaryFeatures)+len(derivedPriceFeatures))
	for _, id := range directStationaryFeatures {
		if s, err := reg.Compute(id, bars); err == nil {
			series[id] = s
		}
	}
	for _, id := range derivedPriceFeatures {
		if s, err := reg.Compute(id, bars); err == nil {
			series[id] = s
		}
	}

	var pePtr *float64
	if validFloat(it.PE) && it.PE > 0 {
		v := it.PE
		pePtr = &v
	}

	rows := make([]ExportRow, 0, len(bars))
	for i, b := range bars {
		band := limits.BandPct(b.Date, limits.ProfileStandard)
		prev := b.YesterdayPrice
		if prev <= 0 && i > 0 {
			prev = bars[i-1].Close
		}
		obs := limits.ClassifyReturn(b.Date, prev, b.Close, limits.ProfileStandard, limits.DefaultTolerancePct)
		upperLock := boolToInt(obs.Status == limits.StatusUpperCensored)
		lowerLock := boolToInt(obs.Status == limits.StatusLowerCensored)

		fmap := make(map[string]float64, len(directStationaryFeatures)+8)
		for _, id := range directStationaryFeatures {
			if s, ok := series[id]; ok && i < len(s) && s[i] != nil && validFloat(*s[i]) {
				// Avoid polluting money-flow features when client-type row is absent.
				if id == "buyer_power_ratio" && !hasCT[i] {
					continue
				}
				fmap[id] = *s[i]
			}
		}

		// Dimensionless ratios from price/volume-unit registry features.
		if sma20, ok := getVal(series, "sma_20", i); ok {
			setPctDiff(fmap, "close_to_sma20_pct", b.Close, sma20)
			if sma50, ok50 := getVal(series, "sma_50", i); ok50 {
				setPctDiff(fmap, "ma_cross_20_50", sma20, sma50)
			}
		}
		if sma50, ok := getVal(series, "sma_50", i); ok {
			setPctDiff(fmap, "close_to_sma50_pct", b.Close, sma50)
		}
		if ema12, ok := getVal(series, "ema_12", i); ok {
			if ema26, ok26 := getVal(series, "ema_26", i); ok26 {
				setPctDiff(fmap, "ema_cross_12_26", ema12, ema26)
			}
		}
		if vwap20, ok := getVal(series, "rolling_vwap_20", i); ok {
			setPctDiff(fmap, "close_to_vwap20_pct", b.Close, vwap20)
		}
		if atr, ok := getVal(series, "atr_14", i); ok && b.Close > 0 {
			fmap["atr_14_pct"] = (atr / b.Close) * 100.0
		}
		if hasCT[i] {
			if niv, ok := getVal(series, "net_individual_volume", i); ok {
				if vsma, ok2 := getVal(series, "vol_sma_20", i); ok2 && vsma > 0 {
					fmap["net_indiv_vol_norm_20"] = niv / vsma
				}
			}
		}

		// NOTE: pe_raw is NOT exported from live MarketWatch snapshot across past dates
		// to prevent lookahead bias. Only attach PE on the latest bar when available.
		var rowPE *float64
		if i == len(bars)-1 && pePtr != nil {
			v := *pePtr
			rowPE = &v
		}

		row := ExportRow{
			Date:           b.Date,
			Symbol:         b.Symbol,
			InsCode:        it.InsCode,
			SectorCode:     b.SectorCode,
			Close:          b.Close,
			YesterdayPrice: prev,
			Volume:         b.Volume,
			Value:          b.Value,
			TradesCount:    b.TradesCount,
			PE:             rowPE,
			BandPctAtT:     band,
			IsUpperLocked:  upperLock,
			IsLowerLocked:  lowerLock,
			IsLimitLocked:  boolToInt(upperLock == 1 || lowerLock == 1),
			GapFlag:        boolToInt(gapDates[b.Date]),
			HasClientType:  boolToInt(hasCT[i]),
			Features:       fmap,
		}
		if ix, ok := indexByDate[b.Date]; ok {
			row.EWRet1D = ix.EWRet1D
			row.OverallRet1D = ix.OverallRet1D
			row.EWDrawdownATH = ix.EWDrawdownATHPct
			row.OverallMinusEW2 = ix.OverallMinusEW20D
		}
		rows = append(rows, row)
	}
	return rows
}

func getVal(series map[string][]*float64, id string, i int) (float64, bool) {
	s, ok := series[id]
	if !ok || i >= len(s) || s[i] == nil || !validFloat(*s[i]) {
		return 0, false
	}
	return *s[i], true
}

func setPctDiff(dst map[string]float64, key string, num, den float64) {
	if den <= 0 || num <= 0 {
		return
	}
	v := ((num - den) / den) * 100.0
	if validFloat(v) {
		dst[key] = v
	}
}

func validFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func writeJSONL[T any](path string, rows []T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	bw := bufio.NewWriter(f)
	enc := json.NewEncoder(bw)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return bw.Flush()
}
