package golden

import (
	"fmt"
	"math"
	"strings"
)

// EvaluateBuyability computes execution feasibility, queue locking metrics, and probability of order fill.
func EvaluateBuyability(sym GoldenSymbolInput, cfg GoldenConfig) QueueMetrics {
	qm := sym.Queue

	// 1. Check Suspension or regulatory halts
	if sym.IsSuspended || isSuspendedStatus(sym.Status) {
		qm.Status = StatusSuspendedOrHalted
		qm.ExecutionProbability = 0.0
		qm.RejectionReason = fmt.Sprintf("نماد در وضعیت متوقف یا ممنوع معامله است (وضعیت: %s)", sym.Status)
		return qm
	}

	// 2. Check Upper/Lower Limit Boundary Proximity (tolerance: 0.2%)
	isCeiling := false
	if qm.PermittedMaxPrice > 0 && sym.LastPrice >= (qm.PermittedMaxPrice*0.998) {
		isCeiling = true
		qm.IsAtUpperLimit = true
	}

	isFloor := false
	if qm.PermittedMinPrice > 0 && sym.LastPrice <= (qm.PermittedMinPrice*1.002) {
		isFloor = true
		qm.IsAtLowerLimit = true
	}

	// 3. Queue Depth & Imbalance Assessment
	bestBidVol := qm.OrderBook.BestBidVolume
	totalBidVol := qm.OrderBook.TotalBidVolume
	if totalBidVol < bestBidVol {
		totalBidVol = bestBidVol
	}

	bestAskVol := qm.OrderBook.BestAskVolume
	totalAskVol := qm.OrderBook.TotalAskVolume
	if totalAskVol < bestAskVol {
		totalAskVol = bestAskVol
	}

	// Calculate Imbalance relative to BaseVolume and Daily Volume
	referenceVol := float64(qm.BaseVolume)
	if referenceVol <= 0 {
		referenceVol = float64(sym.Volume)
	}
	if referenceVol <= 0 {
		referenceVol = 1000000 // default fallback
	}

	imbalanceRatio := 0.0
	if bestAskVol == 0 && totalBidVol > 0 {
		imbalanceRatio = float64(totalBidVol) / referenceVol
	} else if totalAskVol > 0 {
		imbalanceRatio = float64(totalBidVol) / float64(totalAskVol)
	}
	qm.QueueImbalanceRatio = math.Round(imbalanceRatio*100) / 100

	// 4. Heavy Locked Buy Queue Detection (Crucial User Requirement)
	// Conditions for Locked Buy Queue:
	// a) Price is pinned at ceiling
	// b) Zero or negligible asks (BestAskVolume == 0 or negligible compared to bid queue)
	// c) Queue volume is substantially larger than threshold or volume traded is dry (< base volume)
	isHeavyLockedQueue := false
	if isCeiling && (bestAskVol == 0 || (float64(bestBidVol)/float64(bestAskVol+1) > 20.0)) {
		if imbalanceRatio >= cfg.MaxAllowedQueueRatio || (sym.Volume < qm.BaseVolume && totalBidVol > 0) {
			isHeavyLockedQueue = true
		}
	}

	if isHeavyLockedQueue {
		qm.Status = StatusLockedBuyQueue
		qm.ExecutionProbability = 0.05 // 5% chance: highly likely to lock tomorrow again with queue congestion
		qm.RejectionReason = fmt.Sprintf(
			"صف خرید سنگین و قفل در سقف قیمت (حجم صف: %d برگ، نسبت به حجم مبنا: %.1fx، عرضه: صفر). احتمال عدم تخصیص و سرخطی شدن در روز آتی بسیار بالا است.",
			totalBidVol,
			imbalanceRatio,
		)
		return qm
	}

	// 5. Locked Sell Queue Detection
	if isFloor && (bestBidVol == 0 || (float64(bestAskVol)/float64(bestBidVol+1) > 20.0)) {
		qm.Status = StatusLockedSellQueue
		qm.ExecutionProbability = 0.0
		qm.RejectionReason = fmt.Sprintf("صف فروش قفل در کف قیمت بدون خریدار (حجم صف فروش: %d)", totalAskVol)
		return qm
	}

	// 6. Healthy Tradable / Fluid Instrument
	if sym.Value < cfg.MinTradeValue {
		qm.Status = StatusBuyableModerate
		qm.ExecutionProbability = 0.50
		qm.RejectionReason = fmt.Sprintf("ارزش معاملات کمتر از حداقل آستانه نقدشوندگی (%.1f میلیارد ریال)", sym.Value/1e9)
		return qm
	}

	// Liquid and fluid
	qm.Status = StatusBuyableReady
	qm.ExecutionProbability = 0.95
	qm.RejectionReason = ""
	return qm
}

// ComputeBuyabilityScore produces a 0.0 - 1.0 rating representing execution friendliness.
func ComputeBuyabilityScore(qm QueueMetrics, tradeValue float64, minTradeValue float64) float64 {
	if qm.Status == StatusLockedBuyQueue || qm.Status == StatusLockedSellQueue || qm.Status == StatusSuspendedOrHalted {
		return 0.0
	}

	score := 0.5

	// Reward trade value (liquidity depth)
	if minTradeValue > 0 {
		liqFactor := tradeValue / minTradeValue
		if liqFactor > 3.0 {
			score += 0.35
		} else if liqFactor > 1.5 {
			score += 0.25
		} else if liqFactor >= 1.0 {
			score += 0.15
		}
	}

	// Reward fluid order book (balanced bids and asks)
	if qm.OrderBook.BestAskVolume > 0 && qm.OrderBook.BestBidVolume > 0 {
		score += 0.15
	}

	if score > 1.0 {
		score = 1.0
	}
	return math.Round(score*100) / 100
}

func isSuspendedStatus(status string) bool {
	norm := strings.TrimSpace(status)
	if norm == "I" || norm == "S" || norm == "IS" || strings.Contains(norm, "ممنوع") || strings.Contains(norm, "متوقف") {
		return true
	}
	return false
}
