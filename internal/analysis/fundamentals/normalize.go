package fundamentals

import (
	"math"
)

// NormalizedFundamentals summarizes TTM flow figures, non-recurring adjustments,
// share-count-adjusted valuation multiples, and Piotroski F-Score with explicit basis flags.
type NormalizedFundamentals struct {
	Symbol               string          `json:"symbol"`
	Basis                string          `json:"basis"` // "ttm_12m_report", "ttm_computed", or "annualized_fallback"
	PeriodMonths         int             `json:"period_months"`
	PeriodEndDate        string          `json:"period_end_date"`
	SharesUsed           int64           `json:"shares_used"`
	SharesSource         string          `json:"shares_source"` // "provided_post_capital_increase", "stated_capital_proxy", or "unavailable"
	RevenueTTM           *float64        `json:"revenue_ttm,omitempty"`
	GrossProfitTTM       *float64        `json:"gross_profit_ttm,omitempty"`
	OperatingProfitTTM   *float64        `json:"operating_profit_ttm,omitempty"`
	OperatingCashFlowTTM *float64        `json:"operating_cash_flow_ttm,omitempty"`
	NetIncomeTTM         *float64        `json:"net_income_ttm,omitempty"`
	NonOperatingItemsTTM *float64        `json:"non_operating_items_ttm,omitempty"`
	NormalizedNetIncTTM  *float64        `json:"normalized_net_income_ttm,omitempty"`
	NormalizedEPS        *float64        `json:"normalized_eps,omitempty"`
	NormalizedPE         *float64        `json:"normalized_pe,omitempty"`
	RawPE                *float64        `json:"raw_pe,omitempty"`
	BookValuePerShare    *float64        `json:"book_value_per_share,omitempty"`
	PriceToBook          *float64        `json:"price_to_book,omitempty"`
	Piotroski            PiotroskiResult `json:"piotroski"`
	Notes                []string        `json:"notes,omitempty"`
}

// ComputeNormalizedMetrics computes Trailing Twelve Months (TTM) figures using
// TTM = CurrentYTD + PriorFullYear(12M) - PriorSameYTD when all three reports are available.
// Otherwise it falls back explicitly to simple annualization (12 / PeriodMonths).
// Non-operating items are stripped into NormalizedNetIncTTM when reported.
func ComputeNormalizedMetrics(
	cur *ParsedReport,
	priorFullYear *ParsedReport,
	priorSameYTD *ParsedReport,
	marketPrice float64,
	curShares int64,
	prevShares int64,
) NormalizedFundamentals {
	out := NormalizedFundamentals{
		SharesSource: "unavailable",
		Piotroski:    ComputePiotroskiFScore(cur, priorSameYTD, curShares, prevShares),
	}
	if cur == nil {
		out.Basis = "unavailable"
		return out
	}
	out.Symbol = cur.Metadata.Symbol
	out.PeriodMonths = cur.Metadata.PeriodMonths
	out.PeriodEndDate = cur.Metadata.PeriodEndDateShamsi

	// Use priorFullYear as Piotroski baseline when priorSameYTD is absent.
	if priorSameYTD == nil && priorFullYear != nil {
		out.Piotroski = ComputePiotroskiFScore(cur, priorFullYear, curShares, prevShares)
	}

	canComputeTTM := cur.Metadata.PeriodMonths > 0 && cur.Metadata.PeriodMonths < 12 &&
		priorFullYear != nil && priorFullYear.Metadata.PeriodMonths == 12 &&
		priorSameYTD != nil && priorSameYTD.Metadata.PeriodMonths == cur.Metadata.PeriodMonths

	switch {
	case cur.Metadata.PeriodMonths == 12:
		out.Basis = "ttm_12m_report"
	case canComputeTTM:
		out.Basis = "ttm_computed"
	default:
		out.Basis = "annualized_fallback"
		out.Notes = append(out.Notes, "Missing prior 12M or matching prior YTD report; flow items use simple annualization (12 / period_months).")
	}

	annFactor := 1.0
	if cur.Metadata.PeriodMonths > 0 && cur.Metadata.PeriodMonths < 12 {
		annFactor = 12.0 / float64(cur.Metadata.PeriodMonths)
	}

	flowTTM := func(key string) *float64 {
		c := cur.GetItem(key)
		if c == nil {
			return nil
		}
		if cur.Metadata.PeriodMonths == 12 {
			v := *c
			return &v
		}
		if canComputeTTM {
			pf := priorFullYear.GetItem(key)
			ps := priorSameYTD.GetItem(key)
			if pf != nil && ps != nil {
				v := *c + *pf - *ps
				return &v
			}
		}
		v := *c * annFactor
		return &v
	}

	out.RevenueTTM = flowTTM("operating_revenue")
	out.GrossProfitTTM = flowTTM("gross_profit")
	out.OperatingProfitTTM = flowTTM("operating_profit")
	out.OperatingCashFlowTTM = flowTTM("operating_cash_flow")
	out.NetIncomeTTM = flowTTM("net_income")
	out.NonOperatingItemsTTM = flowTTM("non_operating_items")

	if out.NetIncomeTTM != nil {
		normNI := *out.NetIncomeTTM
		if out.NonOperatingItemsTTM != nil {
			normNI = *out.NetIncomeTTM - *out.NonOperatingItemsTTM
		}
		out.NormalizedNetIncTTM = &normNI
	}

	// Share count (prefer explicit post-capital-increase shares).
	switch {
	case curShares > 0:
		out.SharesUsed = curShares
		out.SharesSource = "provided_post_capital_increase"
	default:
		capVal := cur.GetItem("stated_capital")
		if capVal != nil && *capVal > 0 {
			out.SharesUsed = int64(*capVal / 1000.0)
			out.SharesSource = "stated_capital_proxy"
			out.Notes = append(out.Notes, "Shares derived from stated_capital / 1000; verify post-capital-increase share registration.")
		}
	}

	if out.SharesUsed > 0 {
		sh := float64(out.SharesUsed)
		if out.NetIncomeTTM != nil && marketPrice > 0 {
			rawEPS := *out.NetIncomeTTM / sh
			if rawEPS > 0 {
				pe := math.Round((marketPrice/rawEPS)*100) / 100
				out.RawPE = &pe
			}
		}
		if out.NormalizedNetIncTTM != nil {
			eps := math.Round((*out.NormalizedNetIncTTM/sh)*100) / 100
			out.NormalizedEPS = &eps
			if marketPrice > 0 && eps > 0 {
				pe := math.Round((marketPrice/eps)*100) / 100
				out.NormalizedPE = &pe
			}
		}
		if eq := cur.GetItem("total_equity"); eq != nil {
			bv := math.Round((*eq/sh)*100) / 100
			out.BookValuePerShare = &bv
			if marketPrice > 0 && bv > 0 {
				pb := math.Round((marketPrice/bv)*100) / 100
				out.PriceToBook = &pb
			}
		}
	}

	return out
}
