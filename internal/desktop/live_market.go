package desktop

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"mcp-market/internal/analysis/backtest"
	"mcp-market/internal/analysis/events"
	"mcp-market/internal/analysis/features"
	"mcp-market/internal/analysis/golden"
	"mcp-market/internal/analysis/limits"
	"mcp-market/internal/analysis/screener"
	"mcp-market/internal/analysis/technical"
	"mcp-market/internal/normalizer"
	"mcp-market/internal/provider/codal"
	"mcp-market/internal/provider/tsetmc"
)

const (
	defaultLiveUniverseTTL = 3 * time.Minute
	maxGoldenEnrichSymbols = 125
	goldenEnrichWorkers    = 8
	goldenHistoryLookback  = 70             // ensures SMA50 has sufficient bars after validation/warmup
	defaultEnrichMinValIRR = 20_000_000_000 // 20 Billion Rials
)

// resolveGoldenUniverse returns live enriched TSETMC market data when tsetmcClient is configured,
// or falls back to the deterministic seed universe when running offline without a client (e.g. unit tests).
func (s *Service) resolveGoldenUniverse(ctx context.Context, minTradeValue float64) ([]golden.GoldenSymbolInput, bool, error) {
	s.mu.RLock()
	client := s.tsetmcClient
	cached := s.liveUniverse
	cachedAt := s.liveUniverseAt
	ttl := s.liveUniverseTTL
	cachedMinVal := s.liveUniverseMinVal
	s.mu.RUnlock()

	if client == nil {
		return s.seedGoldenUniverse(), false, nil
	}

	if ttl <= 0 {
		ttl = defaultLiveUniverseTTL
	}
	if minTradeValue <= 0 {
		minTradeValue = defaultEnrichMinValIRR
	}

	// Reuse cached live snapshot when fresh and minTradeValue threshold is covered.
	if len(cached) > 0 && time.Since(cachedAt) < ttl && cachedMinVal <= minTradeValue {
		cp := make([]golden.GoldenSymbolInput, len(cached))
		copy(cp, cached)
		return cp, true, nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	var (
		mwOut *tsetmc.MarketWatchOutput
		mwErr error
		ctMap map[string]tsetmc.ClientTypeAllItem
		ctErr error
		wg    sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		mwOut, mwErr = client.GetMarketWatch(ctx)
	}()
	go func() {
		defer wg.Done()
		ctMap, ctErr = client.GetClientTypeAll(ctx)
	}()
	wg.Wait()

	if mwErr != nil {
		return nil, false, fmt.Errorf("خطا در دریافت تابلوی زنده بازار از TSETMC: %w", mwErr)
	}
	if mwOut == nil || len(mwOut.Items) == 0 {
		return nil, false, fmt.Errorf("تابلوی زنده بازار خالی است")
	}
	if ctErr != nil {
		ctMap = map[string]tsetmc.ClientTypeAllItem{}
	}

	universe := make([]golden.GoldenSymbolInput, 0, len(mwOut.Items)/4)
	fiFlow := 0.0
	fiCount := 0
	for _, item := range mwOut.Items {
		ct := ctMap[item.InsCode]
		if isFixedIncomeETF(item) {
			fiFlow += float64(ct.BuyIVolume-ct.SellIVolume) * item.LastPrice
			fiCount++
		}
		if !isGoldenEquity(item) {
			continue
		}
		universe = append(universe, buildGoldenSymbolFromWatch(item, ct))
	}

	if len(universe) == 0 {
		return nil, false, fmt.Errorf("هیچ نماد سهامی فعالی در تابلوی بازار یافت نشد")
	}

	enrichTopCandidatesWithHistory(ctx, client, universe, minTradeValue)

	s.mu.Lock()
	s.liveUniverse = make([]golden.GoldenSymbolInput, len(universe))
	copy(s.liveUniverse, universe)
	s.liveUniverseAt = time.Now()
	s.liveUniverseMinVal = minTradeValue
	s.liveFixedIncomeFlow = fiFlow
	s.liveFixedIncomeCount = fiCount
	s.mu.Unlock()

	return universe, false, nil
}

func isFixedIncomeETF(item tsetmc.MarketWatchItem) bool {
	if item.LastPrice <= 0 || item.InsCode == "" {
		return false
	}
	if item.YVal != "305" && !strings.Contains(item.SectorName, "صندوق") {
		return false
	}
	return events.ClassifyFund(events.BreadthItem{
		Symbol:      item.Symbol,
		CompanyName: item.CompanyName,
	}) == events.FundFixedIncome
}

func (s *Service) getLiveFixedIncomeFlow() (float64, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.tsetmcClient == nil || s.liveFixedIncomeCount == 0 {
		return 0, false
	}
	return s.liveFixedIncomeFlow, true
}

func isGoldenEquity(item tsetmc.MarketWatchItem) bool {
	if item.InsCode == "" || item.Symbol == "" {
		return false
	}
	switch item.YVal {
	case "300", "303", "309", "313":
	default:
		return false
	}
	switch item.MarketBoardCode {
	case "F3", "G3", "U3", "1O", "2Z", "O1", "K2", "P2":
		return false
	}
	if len(item.Symbol) > 0 {
		last := item.Symbol[len(item.Symbol)-1]
		if last == '2' || last == '3' || last == '4' {
			return false
		}
	}
	if strings.HasPrefix(item.CompanyName, "ح.") ||
		strings.HasPrefix(item.CompanyName, "ح .") ||
		strings.Contains(item.CompanyName, "حق تقدم") {
		return false
	}
	return true
}

func mapFlowToGoldenMarket(flow int) golden.MarketCategory {
	switch flow {
	case 1:
		return golden.MarketBourse
	case 2:
		return golden.MarketFaraBourse
	case 4:
		return golden.MarketPaye
	default:
		return golden.MarketOther
	}
}

func computeBuyerPowerRatio(ct tsetmc.ClientTypeAllItem) float64 {
	if ct.BuyCountI <= 0 || ct.SellCountI <= 0 || ct.SellIVolume <= 0 || ct.BuyIVolume <= 0 {
		return 0
	}
	perCapBuy := float64(ct.BuyIVolume) / float64(ct.BuyCountI)
	perCapSell := float64(ct.SellIVolume) / float64(ct.SellCountI)
	if perCapSell <= 0 {
		return 0
	}
	return math.Round((perCapBuy/perCapSell)*100) / 100
}

func buildGoldenSymbolFromWatch(item tsetmc.MarketWatchItem, ct tsetmc.ClientTypeAllItem) golden.GoldenSymbolInput {
	sectorName := strings.TrimSpace(item.SectorName)
	if sectorName == "" {
		sectorName = "سایر صنایع"
	}

	isSuspended := item.TradesCount == 0 && item.Volume == 0 && len(item.Bids) == 0 && len(item.Asks) == 0
	status := "A"
	if isSuspended {
		status = "IS"
	}

	priceChangePct := 0.0
	closeChangePct := 0.0
	if item.YesterdayPrice > 0 {
		if item.LastPrice > 0 {
			priceChangePct = math.Round(((item.LastPrice-item.YesterdayPrice)/item.YesterdayPrice)*10000) / 100
		}
		if item.ClosePrice > 0 {
			closeChangePct = math.Round(((item.ClosePrice-item.YesterdayPrice)/item.YesterdayPrice)*10000) / 100
		}
	}

	var ob golden.OrderBookSummary
	if len(item.Bids) > 0 {
		ob.BestBidPrice = item.Bids[0].Price
		ob.BestBidVolume = item.Bids[0].Volume
		ob.BestBidOrderCount = item.Bids[0].OrderCount
		for _, b := range item.Bids {
			ob.TotalBidVolume += b.Volume
		}
	}
	if len(item.Asks) > 0 {
		ob.BestAskPrice = item.Asks[0].Price
		ob.BestAskVolume = item.Asks[0].Volume
		ob.BestAskOrderCount = item.Asks[0].OrderCount
		for _, a := range item.Asks {
			ob.TotalAskVolume += a.Volume
		}
	}

	peRatio := item.PE
	if peRatio == 0 && item.EPS != 0 && item.LastPrice > 0 {
		peRatio = math.Round((item.LastPrice/item.EPS)*100) / 100
	} else if peRatio != 0 {
		peRatio = math.Round(peRatio*100) / 100
	}

	buyerPowerRatio := computeBuyerPowerRatio(ct)

	return golden.GoldenSymbolInput{
		Symbol:         item.Symbol,
		InsCode:        item.InsCode,
		CompanyName:    item.CompanyName,
		Market:         mapFlowToGoldenMarket(item.Flow),
		MarketBoard:    item.MarketBoard,
		SectorName:     sectorName,
		Status:         status,
		IsSuspended:    isSuspended,
		LastPrice:      item.LastPrice,
		ClosePrice:     item.ClosePrice,
		YesterdayPrice: item.YesterdayPrice,
		PriceChangePct: priceChangePct,
		CloseChangePct: closeChangePct,
		Volume:         item.Volume,
		Value:          item.Value,
		TradesCount:    item.TradesCount,
		OpenPrice:      item.FirstPrice,
		HighPrice:      item.MaxPrice,
		LowPrice:       item.MinPrice,
		Queue: golden.QueueMetrics{
			PermittedMinPrice: item.PermittedMinPrice,
			PermittedMaxPrice: item.PermittedMaxPrice,
			BaseVolume:        item.BaseVolume,
			OrderBook:         ob,
		},
		BuyerPowerRatio:  buyerPowerRatio,
		IndividualNetVol: ct.BuyIVolume - ct.SellIVolume,
		PERatio:          peRatio,
		EPS:              item.EPS,
		PNavRatio:        computeNavRatio(item.LastPrice, item.NAV),
		LegalBuyVolume:   ct.BuyNVolume,
		LegalSellVolume:  ct.SellNVolume,
		LegalBuyCount:    ct.BuyCountN,
		LegalSellCount:   ct.SellCountN,
	}
}

func computeNavRatio(lastPrice, nav float64) float64 {
	if lastPrice > 0 && nav > 0 {
		return math.Round((lastPrice/nav)*100) / 100
	}
	return 0
}

// enrichTopCandidatesWithHistory fetches 40-day candles for top pre-ranked candidates across all active sectors
// and populates RSI14, MACDHist, VolumeRatio, and RecentCandles via technical.RunAnalysis.
func enrichTopCandidatesWithHistory(ctx context.Context, client *tsetmc.Client, universe []golden.GoldenSymbolInput, minTradeValue float64) {
	indices := selectCandidatesForHistoryEnrichment(universe, minTradeValue, maxGoldenEnrichSymbols)
	if len(indices) == 0 {
		return
	}

	jobs := make(chan int, len(indices))
	for _, idx := range indices {
		jobs <- idx
	}
	close(jobs)

	workers := goldenEnrichWorkers
	if len(indices) < workers {
		workers = len(indices)
	}

	var wg sync.WaitGroup
	techCfg := technical.DefaultConfig()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				if ctx.Err() != nil {
					return
				}
				enrichSingleSymbolHistory(ctx, client, &universe[idx], techCfg)
			}
		}()
	}
	wg.Wait()
}

func enrichSingleSymbolHistory(ctx context.Context, client *tsetmc.Client, sym *golden.GoldenSymbolInput, techCfg technical.IndicatorConfig) {
	if client == nil || sym == nil || sym.InsCode == "" {
		return
	}
	hist, err := client.GetRawSymbolHistory(ctx, sym.InsCode, sym.Symbol, goldenHistoryLookback)
	if err != nil || hist == nil || len(hist.Records) == 0 {
		return
	}
	candles := recordsToTechnicalCandles(hist.Records)
	if len(candles) == 0 {
		return
	}

	sorted, sortErr := technical.ValidateAndSortCandles(candles)
	if sortErr == nil && len(sorted) > 0 {
		start := 0
		if len(sorted) > 15 {
			start = len(sorted) - 15
		}
		sym.RecentCandles = sorted[start:]
	}

	res, err := technical.RunAnalysis(sym.Symbol, sym.InsCode, candles, techCfg)
	if err != nil || res == nil {
		return
	}
	if res.Latest.RSI != nil {
		sym.RSI14 = math.Round(*res.Latest.RSI*10) / 10
	}
	if res.Latest.MACD != nil && res.Latest.MACD.Histogram != nil {
		sym.MACDHist = math.Round(*res.Latest.MACD.Histogram*100) / 100
	}
	if res.Latest.Volume != nil && res.Latest.Volume.VolumeRatio != nil {
		sym.VolumeRatio = math.Round(*res.Latest.Volume.VolumeRatio*100) / 100
	} else if res.Latest.Volume != nil && res.Latest.Volume.AverageVolume != nil && *res.Latest.Volume.AverageVolume > 0 && sym.Volume > 0 {
		sym.VolumeRatio = math.Round((float64(sym.Volume)/(*res.Latest.Volume.AverageVolume))*100) / 100
	}

	if sortErr == nil && len(sorted) > 0 {
		closes := make([]float64, len(sorted))
		bars := make([]features.Bar, len(sorted))
		for i, c := range sorted {
			closes[i] = c.Close
			bars[i] = features.Bar{
				Date:   c.Date,
				High:   c.High,
				Low:    c.Low,
				Close:  c.Close,
				Volume: c.Volume,
				Value:  c.Value,
			}
		}
		last := len(sorted) - 1
		if sma20, e20 := technical.CalculateSMA(closes, 20); e20 == nil && sma20[last] != nil {
			sym.SMA20 = math.Round(*sma20[last]*100) / 100
			if sma50, e50 := technical.CalculateSMA(closes, 50); e50 == nil && sma50[last] != nil && *sma50[last] > 0 {
				sym.SMA50 = math.Round(*sma50[last]*100) / 100
				sym.MACross20_50 = math.Round(((*sma20[last]-*sma50[last])/(*sma50[last]))*10000) / 100
			}
		}
		if mfi := features.CalculateMFI(bars, 14); len(mfi) > last && mfi[last] != nil {
			sym.MFI14 = math.Round(*mfi[last]*10) / 10
		}
		if vwap := features.CalculateRollingVWAP(bars, 20); len(vwap) > last && vwap[last] != nil {
			sym.RollingVWAP20 = math.Round(*vwap[last]*100) / 100
		}
	}
}

func selectCandidatesForHistoryEnrichment(universe []golden.GoldenSymbolInput, minTradeValue float64, maxTotal int) []int {
	defaultCfg := golden.DefaultGoldenConfig()
	if minTradeValue > 0 {
		defaultCfg.MinTradeValue = minTradeValue
	}

	type candidate struct {
		idx      int
		preScore float64
		value    float64
	}

	bySector := make(map[string][]candidate)
	allCandidates := make([]candidate, 0, len(universe)/2)

	for i, sym := range universe {
		if sym.IsSuspended || sym.Value < defaultCfg.MinTradeValue || sym.LastPrice <= 0 {
			continue
		}
		qm := golden.EvaluateBuyability(sym, defaultCfg)
		if qm.Status == golden.StatusLockedBuyQueue || qm.Status == golden.StatusLockedSellQueue || qm.Status == golden.StatusSuspendedOrHalted {
			continue
		}
		inst := golden.EvaluateInstitutionalSelling(sym, sym.LegalBuyVolume, sym.LegalSellVolume, sym.LegalBuyCount, sym.LegalSellCount)
		if inst.DumpLevel == golden.DumpLevelHostile {
			continue
		}

		c := candidate{
			idx:      i,
			preScore: computePreEnrichmentScore(sym, inst.PenaltyDiscountFactor),
			value:    sym.Value,
		}
		bySector[sym.SectorName] = append(bySector[sym.SectorName], c)
		allCandidates = append(allCandidates, c)
	}

	// Sort each sector's candidates by preScore descending
	sectorNames := make([]string, 0, len(bySector))
	sectorMaxValue := make(map[string]float64, len(bySector))
	for sec, list := range bySector {
		sort.Slice(list, func(i, j int) bool {
			if list[i].preScore != list[j].preScore {
				return list[i].preScore > list[j].preScore
			}
			return list[i].value > list[j].value
		})
		bySector[sec] = list
		sectorNames = append(sectorNames, sec)
		sectorMaxValue[sec] = list[0].value
	}

	// Order sectors by liquidity so major industries get full depth if budget is tight
	sort.Slice(sectorNames, func(i, j int) bool {
		if sectorMaxValue[sectorNames[i]] != sectorMaxValue[sectorNames[j]] {
			return sectorMaxValue[sectorNames[i]] > sectorMaxValue[sectorNames[j]]
		}
		return sectorNames[i] < sectorNames[j]
	})

	selected := make([]int, 0, maxTotal)
	seen := make(map[int]bool, maxTotal)

	// Round-robin by rank (up to top 4 per sector) so every active sector gets its leaders enriched
	for rank := 0; rank < 4 && len(selected) < maxTotal; rank++ {
		for _, sec := range sectorNames {
			if len(selected) >= maxTotal {
				break
			}
			list := bySector[sec]
			if rank >= len(list) {
				continue
			}
			idx := list[rank].idx
			if !seen[idx] {
				seen[idx] = true
				selected = append(selected, idx)
			}
		}
	}

	// Fill any remaining capacity with top market-wide candidates
	if len(selected) < maxTotal {
		sort.Slice(allCandidates, func(i, j int) bool {
			if allCandidates[i].preScore != allCandidates[j].preScore {
				return allCandidates[i].preScore > allCandidates[j].preScore
			}
			return allCandidates[i].value > allCandidates[j].value
		})
		for _, c := range allCandidates {
			if len(selected) >= maxTotal {
				break
			}
			if !seen[c.idx] {
				seen[c.idx] = true
				selected = append(selected, c.idx)
			}
		}
	}

	return selected
}

func computePreEnrichmentScore(sym golden.GoldenSymbolInput, instPenalty float64) float64 {
	score := 0.0
	if sym.BuyerPowerRatio >= 2.0 {
		score += 0.35
	} else if sym.BuyerPowerRatio >= 1.5 {
		score += 0.28
	} else if sym.BuyerPowerRatio >= 1.25 {
		score += 0.20
	} else if sym.BuyerPowerRatio >= 1.0 {
		score += 0.08
	}

	if sym.IndividualNetVol > 0 {
		score += 0.15
	}
	if sym.ClosePrice > 0 && sym.LastPrice > sym.ClosePrice {
		spread := ((sym.LastPrice - sym.ClosePrice) / sym.ClosePrice) * 100.0
		score += math.Min(0.15, spread*0.05)
	}
	if sym.PERatio > 0 && sym.PERatio <= 7.0 {
		score += 0.20
	} else if sym.PERatio > 7.0 && sym.PERatio <= 12.0 {
		score += 0.10
	} else if sym.PERatio < 0 {
		score -= 0.10
	}
	if sym.Value >= 100_000_000_000 {
		score += 0.15
	} else if sym.Value >= 40_000_000_000 {
		score += 0.08
	}
	return score * instPenalty
}

func recordsToTechnicalCandles(records []tsetmc.HistoryDailyRecord) []technical.Candle {
	candles := make([]technical.Candle, 0, len(records))
	seenDates := make(map[int]bool, len(records))
	for _, r := range records {
		if r.ClosingPrice <= 0 || math.IsNaN(r.ClosingPrice) || math.IsInf(r.ClosingPrice, 0) {
			continue
		}
		if r.DateRaw > 0 {
			if seenDates[r.DateRaw] {
				continue
			}
			seenDates[r.DateRaw] = true
		}
		open := r.FirstPrice
		if open <= 0 {
			open = r.YesterdayPrice
		}
		if open <= 0 {
			open = r.ClosingPrice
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
			Open:           open,
			High:           high,
			Low:            low,
			Close:          r.ClosingPrice,
			LastTrade:      r.LastTradePrice,
			YesterdayPrice: r.YesterdayPrice,
			Volume:         r.TradeVolume,
			Value:          r.TradeValue,
		})
	}
	return candles
}

func goldenToScreenerUniverse(universe []golden.GoldenSymbolInput) []screener.SymbolData {
	out := make([]screener.SymbolData, 0, len(universe))
	for _, g := range universe {
		qm := golden.EvaluateBuyability(g, golden.DefaultGoldenConfig())
		isLocked := qm.Status == golden.StatusLockedBuyQueue || qm.Status == golden.StatusLockedSellQueue
		out = append(out, screener.SymbolData{
			Symbol:         g.Symbol,
			InsCode:        g.InsCode,
			CompanyName:    g.CompanyName,
			Status:         g.Status,
			IsSuspended:    g.IsSuspended,
			IsLockedQueue:  isLocked,
			LastPrice:      g.LastPrice,
			ClosePrice:     g.ClosePrice,
			YesterdayPrice: g.YesterdayPrice,
			PriceChangePct: g.PriceChangePct,
			CloseChangePct: g.CloseChangePct,
			Volume:         g.Volume,
			Value:          g.Value,
			TradesCount:    g.TradesCount,
			Metrics: map[string]float64{
				"pe_ratio":           g.PERatio,
				"roe_pct":            g.ROEPct,
				"buyer_power_ratio":  g.BuyerPowerRatio,
				"rsi_14":             g.RSI14,
				"macd_hist":          g.MACDHist,
				"volume_ratio":       g.VolumeRatio,
				"individual_net_vol": float64(g.IndividualNetVol),
			},
			StringMetrics: map[string]string{
				"sector": g.SectorName,
				"market": string(g.Market),
			},
		})
	}
	return out
}

func findGoldenSymbol(universe []golden.GoldenSymbolInput, symbol string) *golden.GoldenSymbolInput {
	normTarget := normalizer.NormalizePersian(strings.TrimSpace(symbol))
	for i := range universe {
		if normalizer.NormalizePersian(universe[i].Symbol) == normTarget || universe[i].InsCode == normTarget {
			return &universe[i]
		}
	}
	return nil
}

var defaultLiveSymbols = []string{"فولاد", "فملی", "شپنا", "وبملت", "شستا"}

func (s *Service) loadLiveBacktestUniverse(ctx context.Context, symbols []string, limitDays int, feeModel backtest.FeeModel) map[string][]backtest.DailyBar {
	s.mu.RLock()
	client := s.tsetmcClient
	s.mu.RUnlock()
	if client == nil {
		return nil
	}
	if len(symbols) == 0 {
		symbols = defaultLiveSymbols
	}
	if limitDays <= 0 {
		limitDays = 150
	}

	bars := make(map[string][]backtest.DailyBar)
	for _, sym := range symbols {
		trimmed := strings.TrimSpace(sym)
		if trimmed == "" {
			continue
		}
		insCode, err := client.ResolveInsCode(ctx, trimmed)
		if err != nil {
			continue
		}
		hist, err := client.GetSymbolHistory(ctx, insCode, limitDays)
		if err != nil || len(hist.Records) < 5 {
			continue
		}

		sectorName := "بورس اوراق بهادار"
		if info, err := client.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.SectorName != nil && *info.Identity.SectorName != "" {
			sectorName = *info.Identity.SectorName
		}

		symBars := make([]backtest.DailyBar, 0, len(hist.Records))
		for _, r := range hist.Records {
			// Explicit fee-model override when supplied; otherwise the
			// date-dependent TSE band (±3% until 2026-12-21, then ±5% stocks).
			band := feeModel.DailyPriceLimitPct
			if band <= 0 {
				band = limits.BandPct(r.DateGregorian, limits.ProfileStandard)
			}
			upperLimit := r.YesterdayPrice * (1.0 + band)
			lowerLimit := r.YesterdayPrice * (1.0 - band)
			symBars = append(symBars, backtest.DailyBar{
				Date:          r.DateGregorian,
				Open:          r.FirstPrice,
				High:          r.MaxPrice,
				Low:           r.MinPrice,
				Close:         r.ClosingPrice,
				PrevClose:     r.YesterdayPrice,
				Volume:        r.TradeVolume,
				Value:         r.TradeValue,
				TradesCount:   r.TradeCount,
				IsSuspended:   r.TradeVolume == 0,
				UpperLimit:    upperLimit,
				LowerLimit:    lowerLimit,
				Sector:        sectorName,
				LiquidityTier: 5,
			})
		}
		sort.Slice(symBars, func(i, j int) bool {
			return symBars[i].Date < symBars[j].Date
		})
		if len(symBars) >= 5 {
			bars[trimmed] = symBars
		}
	}
	return bars
}

func (s *Service) loadLiveFeatureUniverse(ctx context.Context, symbols []string, limitDays int) (map[string][]features.Bar, map[string]string) {
	s.mu.RLock()
	client := s.tsetmcClient
	s.mu.RUnlock()
	if client == nil {
		return nil, nil
	}
	if len(symbols) == 0 {
		symbols = defaultLiveSymbols
	}
	if limitDays <= 0 {
		limitDays = 90
	}

	universe := make(map[string][]features.Bar)
	sectors := make(map[string]string)
	for _, sym := range symbols {
		trimmed := strings.TrimSpace(sym)
		if trimmed == "" {
			continue
		}
		insCode, err := client.ResolveInsCode(ctx, trimmed)
		if err != nil {
			continue
		}
		hist, err := client.GetRawSymbolHistory(ctx, insCode, trimmed, limitDays)
		if err != nil || hist == nil || len(hist.Records) < 30 {
			continue
		}

		sectorName := "بورس اوراق بهادار"
		if info, err := client.GetSymbolInfo(ctx, insCode); err == nil && info.Identity.SectorName != nil && *info.Identity.SectorName != "" {
			sectorName = *info.Identity.SectorName
		}
		sectors[trimmed] = sectorName

		bars := make([]features.Bar, 0, len(hist.Records))
		seenDates := make(map[string]bool, len(hist.Records))
		for _, r := range hist.Records {
			if r.ClosingPrice <= 0 || r.DateGregorian == "" || seenDates[r.DateGregorian] {
				continue
			}
			seenDates[r.DateGregorian] = true
			tParsed, err := time.Parse("2006-01-02", r.DateGregorian)
			if err != nil {
				continue
			}
			openPx := r.FirstPrice
			if openPx <= 0 {
				openPx = r.ClosingPrice
			}
			highPx := r.MaxPrice
			if highPx <= 0 {
				highPx = r.ClosingPrice
			}
			lowPx := r.MinPrice
			if lowPx <= 0 {
				lowPx = r.ClosingPrice
			}
			bars = append(bars, features.Bar{
				Symbol:         trimmed,
				Date:           r.DateGregorian,
				DateShamsi:     r.DateShamsi,
				Time:           tParsed,
				Open:           openPx,
				High:           highPx,
				Low:            lowPx,
				Close:          r.ClosingPrice,
				LastTrade:      r.LastTradePrice,
				YesterdayPrice: r.YesterdayPrice,
				Volume:         r.TradeVolume,
				Value:          r.TradeValue,
				TradesCount:    r.TradeCount,
			})
		}
		sort.Slice(bars, func(i, j int) bool {
			return bars[i].Date < bars[j].Date
		})
		if len(bars) >= 30 {
			universe[trimmed] = bars
		}
	}
	return universe, sectors
}

func (s *Service) buildLiveGoldenSessionsAndWindows(ctx context.Context, maxSessions int) ([]golden.HistoricalSessionSnapshot, []golden.HistoricalMarketWindow, error) {
	s.mu.RLock()
	client := s.tsetmcClient
	s.mu.RUnlock()
	if client == nil {
		return nil, nil, fmt.Errorf("tsetmc client unavailable")
	}
	if maxSessions <= 0 {
		maxSessions = 5
	}

	universe, _, err := s.resolveGoldenUniverse(ctx, defaultEnrichMinValIRR)
	if err != nil {
		return nil, nil, err
	}

	// Pick top liquid symbols across Bourse, FaraBourse, and Paye so market groupings stay balanced.
	candidates := make([]golden.GoldenSymbolInput, 0, len(universe))
	for _, sym := range universe {
		if !sym.IsSuspended && sym.LastPrice > 0 && sym.InsCode != "" {
			candidates = append(candidates, sym)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Value > candidates[j].Value
	})
	const maxHistorySymbols = 15
	if len(candidates) > maxHistorySymbols {
		candidates = candidates[:maxHistorySymbols]
	}
	if len(candidates) < 3 {
		return nil, nil, fmt.Errorf("insufficient live symbols for historical golden replay")
	}

	historyLimit := maxSessions + 45
	if historyLimit > 180 {
		historyLimit = 180
	}

	type symSeries struct {
		meta     golden.GoldenSymbolInput
		candles  []technical.Candle
		byDate   map[string]int
		ctByDate map[string]tsetmc.ClientTypeAllItem
	}

	results := make([]symSeries, len(candidates))
	jobs := make(chan int, len(candidates))
	for i := range candidates {
		jobs <- i
	}
	close(jobs)

	workers := goldenEnrichWorkers
	if len(candidates) < workers {
		workers = len(candidates)
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				if ctx.Err() != nil {
					return
				}
				sym := candidates[idx]
				hist, err := client.GetRawSymbolHistory(ctx, sym.InsCode, sym.Symbol, historyLimit)
				if err != nil || hist == nil || len(hist.Records) < 25 {
					continue
				}
				candles := recordsToTechnicalCandles(hist.Records)
				sorted, sortErr := technical.ValidateAndSortCandles(candles)
				if sortErr != nil || len(sorted) < 25 {
					continue
				}
				dateIdx := make(map[string]int, len(sorted))
				for k, c := range sorted {
					dateIdx[c.Date] = k
				}
				ctHist, _ := client.GetClientTypeHistory(ctx, sym.InsCode)
				results[idx] = symSeries{meta: sym, candles: sorted, byDate: dateIdx, ctByDate: ctHist}
			}
		}()
	}
	wg.Wait()

	active := make([]symSeries, 0, len(results))
	dateCounts := make(map[string]int)
	for _, sr := range results {
		if len(sr.candles) >= 25 {
			active = append(active, sr)
			for d := range sr.byDate {
				dateCounts[d]++
			}
		}
	}
	minSymbolsPerDate := len(active) / 2
	if minSymbolsPerDate < 3 {
		minSymbolsPerDate = 3
	}

	var commonDates []string
	for d, cnt := range dateCounts {
		if cnt >= minSymbolsPerDate {
			commonDates = append(commonDates, d)
		}
	}
	sort.Strings(commonDates)

	// Keep chronological window where warmup (>=20 bars) and forward T+5 exist.
	const warmup = 20
	const forwardHorizon = 5
	if len(commonDates) <= warmup+forwardHorizon {
		return nil, nil, fmt.Errorf("insufficient aligned historical trading dates (%d)", len(commonDates))
	}

	startIdx := len(commonDates) - forwardHorizon - maxSessions
	if startIdx < warmup {
		startIdx = warmup
	}
	endIdx := len(commonDates) - forwardHorizon

	techCfg := technical.DefaultConfig()
	sessions := make([]golden.HistoricalSessionSnapshot, 0, endIdx-startIdx)
	windows := make([]golden.HistoricalMarketWindow, 0, endIdx-startIdx)

	for t := startIdx; t < endIdx; t++ {
		dateKey := commonDates[t]
		snapUniverse := make([]golden.GoldenSymbolInput, 0, len(active))
		futureBars := make(map[string]golden.HistoricalFutureBar, len(active))

		dayRetSum := 0.0
		dayRetCount := 0
		lockedCount := 0
		dateLabel := dateKey

		for _, sr := range active {
			barIdx, ok := sr.byDate[dateKey]
			if !ok || barIdx < warmup || barIdx+forwardHorizon >= len(sr.candles) {
				continue
			}

			cNow := sr.candles[barIdx]
			if cNow.DateShamsi != "" {
				dateLabel = cNow.DateShamsi
			}
			cT1 := sr.candles[barIdx+1]
			cT3 := sr.candles[barIdx+3]
			cT5 := sr.candles[barIdx+5]
			if cNow.Close <= 0 || cT1.Close <= 0 || cT3.Close <= 0 || cT5.Close <= 0 {
				continue
			}

			prevClose := cNow.YesterdayPrice
			if prevClose <= 0 {
				prevClose = sr.candles[barIdx-1].Close
			}
			chgPct := 0.0
			if prevClose > 0 {
				chgPct = math.Round(((cNow.Close-prevClose)/prevClose)*10000) / 100
				dayRetSum += chgPct
				dayRetCount++
			}

			symCopy := sr.meta
			symCopy.LastPrice = cNow.LastTrade
			if symCopy.LastPrice <= 0 {
				symCopy.LastPrice = cNow.Close
			}
			symCopy.ClosePrice = cNow.Close
			symCopy.YesterdayPrice = prevClose
			symCopy.OpenPrice = cNow.Open
			symCopy.HighPrice = cNow.High
			symCopy.LowPrice = cNow.Low
			symCopy.PriceChangePct = chgPct
			symCopy.CloseChangePct = chgPct
			symCopy.Volume = cNow.Volume
			symCopy.Value = cNow.Value
			symCopy.IsSuspended = cNow.Volume == 0
			if symCopy.IsSuspended {
				symCopy.Status = "IS"
			} else {
				symCopy.Status = "A"
			}

			// Point-in-time client type flow (avoids leaking today's live buyer power into historical dates).
			if len(sr.ctByDate) > 0 {
				if ctRow, hasCT := sr.ctByDate[dateKey]; hasCT {
					symCopy.BuyerPowerRatio = computeBuyerPowerRatio(ctRow)
					symCopy.IndividualNetVol = ctRow.BuyIVolume - ctRow.SellIVolume
					symCopy.LegalBuyVolume = ctRow.BuyNVolume
					symCopy.LegalSellVolume = ctRow.SellNVolume
				} else {
					symCopy.BuyerPowerRatio = 0
					symCopy.IndividualNetVol = 0
					symCopy.LegalBuyVolume = 0
					symCopy.LegalSellVolume = 0
				}
			}

			// Point-in-time permitted daily bounds and proxy liquidity depth (no future leakage).
			if prevClose > 0 {
				symCopy.Queue.PermittedMaxPrice = math.Round(prevClose * 1.05)
				symCopy.Queue.PermittedMinPrice = math.Round(prevClose * 0.95)
			}
			isLockedToday := prevClose > 0 && cNow.Low >= prevClose*1.048 && cNow.High >= prevClose*1.048 && cNow.Volume < symCopy.Queue.BaseVolume/5
			if isLockedToday {
				lockedCount++
				symCopy.Queue.OrderBook = golden.OrderBookSummary{
					BestBidPrice:   cNow.Close,
					BestBidVolume:  symCopy.Queue.BaseVolume * 2,
					TotalBidVolume: symCopy.Queue.BaseVolume * 2,
				}
			} else {
				symCopy.Queue.OrderBook = golden.OrderBookSummary{
					BestBidPrice:   cNow.Close,
					BestBidVolume:  cNow.Volume / 10,
					BestAskPrice:   cNow.Close,
					BestAskVolume:  cNow.Volume / 10,
					TotalBidVolume: cNow.Volume / 5,
					TotalAskVolume: cNow.Volume / 5,
				}
			}

			// Point-in-time technical indicators up to barIdx only.
			sliceEnd := barIdx + 1
			winStart := 0
			if sliceEnd > 15 {
				winStart = sliceEnd - 15
			}
			symCopy.RecentCandles = sr.candles[winStart:sliceEnd]
			if techRes, tErr := technical.RunAnalysis(symCopy.Symbol, symCopy.InsCode, sr.candles[:sliceEnd], techCfg); tErr == nil && techRes != nil {
				if techRes.Latest.RSI != nil {
					symCopy.RSI14 = math.Round(*techRes.Latest.RSI*10) / 10
				}
				if techRes.Latest.MACD != nil && techRes.Latest.MACD.Histogram != nil {
					symCopy.MACDHist = math.Round(*techRes.Latest.MACD.Histogram*100) / 100
				}
				if techRes.Latest.Volume != nil && techRes.Latest.Volume.VolumeRatio != nil {
					symCopy.VolumeRatio = math.Round(*techRes.Latest.Volume.VolumeRatio*100) / 100
				}
			}

			t1Ref := cNow.Close
			lockedNext := cT1.Volume == 0 || (t1Ref > 0 && cT1.Low >= t1Ref*1.048 && cT1.High >= t1Ref*1.048 && cT1.Volume < symCopy.Queue.BaseVolume/5)
			openT1 := cT1.Open
			if openT1 <= 0 {
				openT1 = cT1.Close
			}

			snapUniverse = append(snapUniverse, symCopy)
			futureBars[symCopy.Symbol] = golden.HistoricalFutureBar{
				IsLockedBuyQueueNextDay: lockedNext,
				OpenT1:                  openT1,
				CloseT1:                 cT1.Close,
				CloseT3:                 cT3.Close,
				CloseT5:                 cT5.Close,
			}
		}

		if len(snapUniverse) < 3 {
			continue
		}

		benchPct := 0.0
		if dayRetCount > 0 {
			benchPct = math.Round((dayRetSum/float64(dayRetCount))*100) / 100
		}
		regime := "Range"
		if lockedCount*3 >= len(snapUniverse) {
			regime = "Restricted"
		} else if benchPct >= 0.8 {
			regime = "Bull"
		} else if benchPct <= -0.8 {
			regime = "Bear"
		}

		sessions = append(sessions, golden.HistoricalSessionSnapshot{
			Date:               dateLabel,
			BenchmarkChangePct: benchPct,
			UniverseSnapshot:   snapUniverse,
			FuturePriceBars:    futureBars,
		})
		windows = append(windows, golden.HistoricalMarketWindow{
			WindowID:   len(windows) + 1,
			DateLabel:  fmt.Sprintf("%s (%s)", dateLabel, regime),
			RegimeType: regime,
			Universe:   snapUniverse,
			Futures:    futureBars,
		})
	}

	if len(sessions) == 0 {
		return nil, nil, fmt.Errorf("no valid aligned historical sessions built from TSETMC data")
	}
	return sessions, windows, nil
}

func (s *Service) loadLiveCodalEvents(ctx context.Context) int {
	s.mu.RLock()
	tClient := s.tsetmcClient
	cClient := s.codalClient
	eng := s.eventEngine
	s.mu.RUnlock()
	if tClient == nil || cClient == nil || eng == nil {
		return 0
	}

	var liveEvents []events.HistoricalEvent
	for _, sym := range defaultLiveSymbols[:3] {
		if ctx.Err() != nil {
			break
		}
		res, err := cClient.SearchDisclosures(ctx, codal.SearchDisclosuresParams{
			Symbol:   sym,
			Category: -1,
			Page:     1,
			PageSize: 5,
		})
		if err != nil || res == nil || len(res.Results) == 0 {
			continue
		}

		insCode, err := tClient.ResolveInsCode(ctx, sym)
		if err != nil {
			continue
		}
		hist, err := tClient.GetSymbolHistory(ctx, insCode, 120)
		if err != nil || len(hist.Records) < 10 {
			continue
		}
		recs := append([]tsetmc.HistoryDailyRecord(nil), hist.Records...)
		sort.Slice(recs, func(i, j int) bool {
			return recs[i].DateGregorian < recs[j].DateGregorian
		})

		for _, d := range res.Results {
			if d.PublishDateGregorian == nil || *d.PublishDateGregorian == "" {
				continue
			}
			rawPub := strings.TrimSpace(*d.PublishDateGregorian)
			if len(rawPub) < 10 {
				continue
			}
			pubDate := rawPub[:10]
			pubTime, pErr := time.Parse("2006-01-02", pubDate)
			if pErr != nil {
				continue
			}

			cat := classifyCodalEventCategory(d.Title)
			// Find first trading bar on or after publication date and +5 sessions later.
			startIdx := -1
			for i, r := range recs {
				if r.DateGregorian >= pubDate && r.ClosingPrice > 0 {
					startIdx = i
					break
				}
			}
			if startIdx <= 0 || startIdx+5 >= len(recs) {
				continue
			}
			basePx := recs[startIdx-1].ClosingPrice
			t1Px := recs[startIdx].ClosingPrice
			t5Px := recs[startIdx+5].ClosingPrice
			if basePx <= 0 || t1Px <= 0 || t5Px <= 0 {
				continue
			}

			ar1 := math.Round(((t1Px-basePx)/basePx)*10000) / 100
			car5 := math.Round(((t5Px-basePx)/basePx)*10000) / 100

			liveEvents = append(liveEvents, events.HistoricalEvent{
				ID:                          fmt.Sprintf("codal-%d", d.TracingNo),
				Title:                       d.Title,
				Category:                    cat,
				Date:                        pubTime,
				Sector:                      sym,
				AffectedSymbols:             []string{sym},
				EventWindowDays:             5,
				AbnormalReturnPct:           ar1,
				CumulativeAbnormalReturnPct: car5,
				SampleCount:                 1,
			})
		}
	}

	if len(liveEvents) > 0 {
		eng.AddEvents(liveEvents)
	}
	return len(liveEvents)
}

func classifyCodalEventCategory(title string) events.EventCategory {
	norm := normalizer.NormalizePersian(title)
	switch {
	case strings.Contains(norm, "افزایش سرمایه") || strings.Contains(norm, "مجمع"):
		return events.CatDividendCapital
	case strings.Contains(norm, "ارز") || strings.Contains(norm, "نیما"):
		return events.CatFXPolicy
	case strings.Contains(norm, "گاز") || strings.Contains(norm, "برق") || strings.Contains(norm, "انرژی"):
		return events.CatEnergyRationing
	case strings.Contains(norm, "نرخ سود") || strings.Contains(norm, "بهره"):
		return events.CatInterestRateShift
	default:
		return events.CatCommodityShock
	}
}
