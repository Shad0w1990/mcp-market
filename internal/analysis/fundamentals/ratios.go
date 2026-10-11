package fundamentals

import (
	"math"
)

// AssetBreakdown represents percentage distribution of assets across major categories.
type AssetBreakdown struct {
	CashAndEquivalentsPct *float64 `json:"cash_and_equivalents_pct"`
	ShortTermInvestPct    *float64 `json:"short_term_invest_pct"`
	ReceivablesPct        *float64 `json:"receivables_pct"`
	InventoryPct          *float64 `json:"inventory_pct"`
	PrepaymentsPct        *float64 `json:"prepayments_pct"`
	FixedAssetsPct        *float64 `json:"fixed_assets_pct"`
	LongTermInvestPct     *float64 `json:"long_term_invest_pct"`
	OtherAssetsPct        *float64 `json:"other_assets_pct"`
	TotalAssetsRials      *float64 `json:"total_assets_rials"`
}

// FinancialRatios encapsulates liquidity, leverage, efficiency, profitability, valuation, and earnings quality metrics.
type FinancialRatios struct {
	Symbol             string   `json:"symbol"`
	PeriodMonths       int      `json:"period_months"`
	PeriodEndDate      string   `json:"period_end_date"`
	IndustryType       string   `json:"industry_type"` // "standard", "banking", "insurance", "investment"
	PriceBasisNote     string   `json:"price_basis_note,omitempty"` // "UNADJUSTED_PRICE"

	// Liquidity
	CurrentRatio       *float64 `json:"current_ratio"`        // CurrentAssets / CurrentLiabilities
	QuickRatio         *float64 `json:"quick_ratio"`          // (CurrentAssets - Inventory - Prepayments) / CurrentLiabilities
	CashRatio          *float64 `json:"cash_ratio"`           // Cash / CurrentLiabilities

	// Leverage & Solvency
	DebtToAssets       *float64 `json:"debt_to_assets"`       // TotalLiabilities / TotalAssets
	DebtToEquity       *float64 `json:"debt_to_equity"`       // TotalLiabilities / TotalEquity
	FinancialLeverage  *float64 `json:"financial_leverage"`   // TotalAssets / TotalEquity
	InterestCoverage   *float64 `json:"interest_coverage"`    // OperatingProfit / |FinancialExpenses|

	// Efficiency
	AssetTurnover      *float64 `json:"asset_turnover"`       // Annualized Revenue / TotalAssets
	ReceivablesDays    *float64 `json:"receivables_days"`     // Receivables / Annualized Revenue * 365
	InventoryDays      *float64 `json:"inventory_days"`       // Inventory / |Annualized COGS| * 365

	// Profitability
	GrossMargin        *float64 `json:"gross_margin"`         // GrossProfit / Revenue * 100
	OperatingMargin    *float64 `json:"operating_margin"`     // OperatingProfit / Revenue * 100
	NetMargin          *float64 `json:"net_margin"`           // NetIncome / Revenue * 100
	ROA                *float64 `json:"roa"`                  // Annualized NetIncome / TotalAssets * 100
	ROE                *float64 `json:"roe"`                  // Annualized NetIncome / TotalEquity * 100

	// Valuation & Book Value
	BookValuePerShare  *float64 `json:"book_value_per_share"` // TotalEquity / SharesCount (Rials)
	PriceToBook        *float64 `json:"price_to_book"`        // Unadjusted Price / BookValuePerShare
	EPS                *float64 `json:"eps"`                  // Annualized NetIncome / SharesCount (Rials)
	PriceToEarnings    *float64 `json:"price_to_earnings"`    // Unadjusted Price / EPS

	// Earnings Quality & Cash Flow
	AccrualsRatio      *float64 `json:"accruals_ratio"`       // (NetIncome - OperatingCashFlow) / TotalAssets
	CashToNetIncome    *float64 `json:"cash_to_net_income"`   // OperatingCashFlow / NetIncome

	// YoY Growth (if prior year report available)
	YoYRevenueGrowth   *float64 `json:"yoy_revenue_growth,omitempty"`
	YoYNetIncomeGrowth *float64 `json:"yoy_net_income_growth,omitempty"`
}

// ComputeAssetBreakdown calculates percentage contribution of each asset line item.
func ComputeAssetBreakdown(report *ParsedReport) AssetBreakdown {
	var ab AssetBreakdown
	if report == nil {
		return ab
	}

	totAssets := report.GetItem("total_assets")
	if totAssets == nil || *totAssets <= 0 {
		return ab
	}
	ab.TotalAssetsRials = totAssets
	total := *totAssets

	pctOf := func(key string) *float64 {
		val := report.GetItem(key)
		if val == nil {
			return nil
		}
		p := (*val / total) * 100.0
		return &p
	}

	ab.CashAndEquivalentsPct = pctOf("cash_and_equivalents")
	ab.ShortTermInvestPct = pctOf("short_term_investments")
	ab.ReceivablesPct = pctOf("trade_receivables")
	ab.InventoryPct = pctOf("inventory")
	ab.PrepaymentsPct = pctOf("prepayments")
	ab.FixedAssetsPct = pctOf("fixed_assets")
	ab.LongTermInvestPct = pctOf("long_term_investments")

	// Calculate other assets as residual
	sumIdentified := 0.0
	keys := []string{"cash_and_equivalents", "short_term_investments", "trade_receivables", "inventory", "prepayments", "fixed_assets", "long_term_investments"}
	for _, k := range keys {
		v := report.GetItem(k)
		if v != nil {
			sumIdentified += *v
		}
	}
	other := total - sumIdentified
	if other >= 0 {
		otherPct := (other / total) * 100.0
		ab.OtherAssetsPct = &otherPct
	}

	return ab
}

// ComputeRatios calculates comprehensive financial ratios with industry template adaptations and annualization.
func ComputeRatios(report *ParsedReport, prevYearReport *ParsedReport, marketPrice float64, sharesCount int64, sectorCode string) FinancialRatios {
	var r FinancialRatios
	if report == nil {
		return r
	}

	r.Symbol = report.Metadata.Symbol
	r.PeriodMonths = report.Metadata.PeriodMonths
	r.PeriodEndDate = report.Metadata.PeriodEndDateShamsi
	r.PriceBasisNote = "UNADJUSTED_PRICE"

	indType := DetectIndustryType(sectorCode, report.Metadata.Symbol)
	r.IndustryType = string(indType)

	// Annualization factor for income/cash flow statements (e.g. 12/6 = 2.0 for 6M reports)
	annualFactor := 1.0
	if r.PeriodMonths > 0 && r.PeriodMonths < 12 {
		annualFactor = 12.0 / float64(r.PeriodMonths)
	}

	safeDiv := func(num, denom *float64) *float64 {
		if num == nil || denom == nil || math.Abs(*denom) < 1e-12 {
			return nil
		}
		res := *num / *denom
		return &res
	}

	// 1. Liquidity Ratios (not applicable to banks or investment holdings)
	if indType == IndustryStandard {
		curAssets := report.GetItem("total_current_assets")
		if curAssets == nil {
			curAssets = report.GetItem("current_assets")
		}
		curLiab := report.GetItem("total_current_liabilities")
		if curLiab == nil {
			curLiab = report.GetItem("current_liabilities")
		}
		r.CurrentRatio = safeDiv(curAssets, curLiab)

		inv := report.GetItem("inventory")
		prep := report.GetItem("prepayments")
		if curAssets != nil && curLiab != nil && *curLiab > 0 {
			quickNum := *curAssets
			if inv != nil {
				quickNum -= *inv
			}
			if prep != nil {
				quickNum -= *prep
			}
			q := quickNum / *curLiab
			r.QuickRatio = &q
		}

		cash := report.GetItem("cash_and_equivalents")
		r.CashRatio = safeDiv(cash, curLiab)
	}

	// 2. Leverage & Solvency
	totAssets := report.GetItem("total_assets")
	totLiab := report.GetItem("total_liabilities")
	totEquity := report.GetItem("total_equity")

	r.DebtToAssets = safeDiv(totLiab, totAssets)
	r.DebtToEquity = safeDiv(totLiab, totEquity)
	r.FinancialLeverage = safeDiv(totAssets, totEquity)

	opProfit := report.GetItem("operating_profit")
	finExp := report.GetItem("financial_expenses")
	if opProfit != nil && finExp != nil && math.Abs(*finExp) > 1e-6 {
		cov := *opProfit / math.Abs(*finExp)
		r.InterestCoverage = &cov
	}

	// 3. Efficiency & Activity
	rev := report.GetItem("operating_revenue")
	if rev != nil && totAssets != nil && *totAssets > 0 {
		annRev := *rev * annualFactor
		at := annRev / *totAssets
		r.AssetTurnover = &at

		rec := report.GetItem("trade_receivables")
		if rec != nil && annRev > 0 {
			days := (*rec / annRev) * 365.0
			r.ReceivablesDays = &days
		}
	}

	if indType == IndustryStandard {
		cogs := report.GetItem("cogs")
		inv := report.GetItem("inventory")
		if cogs != nil && inv != nil && *inv > 0 {
			annCOGS := math.Abs(*cogs) * annualFactor
			if annCOGS > 0 {
				days := (*inv / annCOGS) * 365.0
				r.InventoryDays = &days
			}
		}
	}

	// 4. Profitability Ratios
	gross := report.GetItem("gross_profit")
	if indType == IndustryStandard && gross != nil && rev != nil && *rev > 0 {
		gm := (*gross / *rev) * 100.0
		r.GrossMargin = &gm
	}

	if opProfit != nil && rev != nil && *rev > 0 {
		om := (*opProfit / *rev) * 100.0
		r.OperatingMargin = &om
	}

	net := report.GetItem("net_income")
	if net != nil && rev != nil && *rev > 0 {
		nm := (*net / *rev) * 100.0
		r.NetMargin = &nm
	}

	if net != nil {
		annNet := *net * annualFactor
		if totAssets != nil && *totAssets > 0 {
			roa := (annNet / *totAssets) * 100.0
			r.ROA = &roa
		}
		if totEquity != nil && *totEquity > 0 {
			roe := (annNet / *totEquity) * 100.0
			r.ROE = &roe
		}
	}

	// 5. Valuation & Book Value
	effShares := sharesCount
	if effShares <= 0 {
		cap := report.GetItem("capital")
		if cap != nil && *cap > 0 {
			effShares = int64(*cap / 1000.0) // 1,000 Rials par value in Iran
		}
	}

	if totEquity != nil && effShares > 0 {
		bv := *totEquity / float64(effShares)
		r.BookValuePerShare = &bv

		if marketPrice > 0 && bv > 0 {
			pb := marketPrice / bv
			r.PriceToBook = &pb
		}
	}

	if net != nil && effShares > 0 {
		annNet := *net * annualFactor
		eps := annNet / float64(effShares)
		r.EPS = &eps

		if marketPrice > 0 && eps > 0 {
			pe := marketPrice / eps
			r.PriceToEarnings = &pe
		}
	}

	// 6. Earnings Quality
	ocf := report.GetItem("operating_cash_flow")
	if ocf != nil && net != nil {
		if totAssets != nil && *totAssets > 0 {
			accrual := (*net - *ocf) / *totAssets
			r.AccrualsRatio = &accrual
		}
		if math.Abs(*net) > 1e-6 {
			quality := *ocf / *net
			r.CashToNetIncome = &quality
		}
	}

	// 7. YoY Growth
	if prevYearReport != nil {
		prevRev := prevYearReport.GetItem("operating_revenue")
		if rev != nil && prevRev != nil && *prevRev > 0 {
			revGrowth := ((*rev - *prevRev) / *prevRev) * 100.0
			r.YoYRevenueGrowth = &revGrowth
		}

		prevNet := prevYearReport.GetItem("net_income")
		if net != nil && prevNet != nil && math.Abs(*prevNet) > 0 {
			netGrowth := ((*net - *prevNet) / math.Abs(*prevNet)) * 100.0
			r.YoYNetIncomeGrowth = &netGrowth
		}
	}

	return r
}
