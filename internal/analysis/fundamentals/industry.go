package fundamentals

import (
	"sort"
	"strings"
)

// IndustryType classifies companies into distinct reporting templates.
type IndustryType string

const (
	IndustryStandard   IndustryType = "standard"   // Manufacturing, trading, commercial
	IndustryBanking    IndustryType = "banking"    // Commercial banks, credit institutions
	IndustryInsurance  IndustryType = "insurance"  // Insurance companies
	IndustryInvestment IndustryType = "investment" // Investment companies, holdings
)

// DetectIndustryType determines the industry template from sector code or symbol title.
func DetectIndustryType(sectorCode, symbol string) IndustryType {
	sec := strings.ToLower(strings.TrimSpace(sectorCode))

	if sec == "57" || strings.Contains(sec, "bank") || strings.Contains(symbol, "بانک") || strings.Contains(symbol, "وپاسار") || strings.Contains(symbol, "وتجارت") || strings.Contains(symbol, "وبملت") || strings.Contains(symbol, "وبصادر") {
		return IndustryBanking
	}
	if sec == "66" || strings.Contains(sec, "insurance") || strings.Contains(symbol, "بیمه") || strings.Contains(symbol, "البرز") || strings.Contains(symbol, "دانا") || strings.Contains(symbol, "آسیا") {
		return IndustryInsurance
	}
	if sec == "56" || sec == "68" || strings.Contains(sec, "invest") || strings.Contains(symbol, "شستا") || strings.Contains(symbol, "وغدیر") || strings.Contains(symbol, "وصندوق") || strings.Contains(symbol, "سرمایه‌گذاری") {
		return IndustryInvestment
	}

	return IndustryStandard
}

// IndustryMedianRatios contains cross-sectional median values computed across industry peers.
type IndustryMedianRatios struct {
	SectorCode         string   `json:"sector_code"`
	PeerCount          int      `json:"peer_count"`
	MedianCurrentRatio *float64 `json:"median_current_ratio,omitempty"`
	MedianQuickRatio   *float64 `json:"median_quick_ratio,omitempty"`
	MedianDebtToEquity *float64 `json:"median_debt_to_equity,omitempty"`
	MedianGrossMargin  *float64 `json:"median_gross_margin,omitempty"`
	MedianNetMargin    *float64 `json:"median_net_margin,omitempty"`
	MedianROA          *float64 `json:"median_roa,omitempty"`
	MedianROE          *float64 `json:"median_roe,omitempty"`
	MedianPriceToBook  *float64 `json:"median_price_to_book,omitempty"`
}

// ComputeIndustryMedians computes cross-sectional medians across a list of peer ratios.
func ComputeIndustryMedians(sectorCode string, peerRatios []FinancialRatios) IndustryMedianRatios {
	var result IndustryMedianRatios
	result.SectorCode = sectorCode
	result.PeerCount = len(peerRatios)
	if len(peerRatios) == 0 {
		return result
	}

	medianOf := func(extractor func(r FinancialRatios) *float64) *float64 {
		var vals []float64
		for _, p := range peerRatios {
			v := extractor(p)
			if v != nil {
				vals = append(vals, *v)
			}
		}
		if len(vals) == 0 {
			return nil
		}
		sort.Float64s(vals)
		n := len(vals)
		if n%2 == 1 {
			m := vals[n/2]
			return &m
		}
		m := (vals[n/2-1] + vals[n/2]) / 2.0
		return &m
	}

	result.MedianCurrentRatio = medianOf(func(r FinancialRatios) *float64 { return r.CurrentRatio })
	result.MedianQuickRatio = medianOf(func(r FinancialRatios) *float64 { return r.QuickRatio })
	result.MedianDebtToEquity = medianOf(func(r FinancialRatios) *float64 { return r.DebtToEquity })
	result.MedianGrossMargin = medianOf(func(r FinancialRatios) *float64 { return r.GrossMargin })
	result.MedianNetMargin = medianOf(func(r FinancialRatios) *float64 { return r.NetMargin })
	result.MedianROA = medianOf(func(r FinancialRatios) *float64 { return r.ROA })
	result.MedianROE = medianOf(func(r FinancialRatios) *float64 { return r.ROE })
	result.MedianPriceToBook = medianOf(func(r FinancialRatios) *float64 { return r.PriceToBook })

	return result
}
