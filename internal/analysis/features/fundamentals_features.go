package features

import (
	"fmt"
	"math"
)

// RegisterFundamentalFeatures registers all Point-in-Time fundamental features into the provided registry.
func RegisterFundamentalFeatures(r *Registry) {
	// Helper to register ratio extractor
	registerFundamentalRatio := func(id, name, unit, desc string, extractor func(b Bar) *float64) {
		_ = r.Register(FeatureDef{
			ID:          id,
			Name:        name,
			Category:    CategoryFundamental,
			WarmupBars:  1,
			Unit:        unit,
			Description: desc,
			Compute: func(bars []Bar) []*float64 {
				out := make([]*float64, len(bars))
				for i, b := range bars {
					if b.Fundamentals == nil || b.Fundamentals.IsStale {
						continue
					}
					val := extractor(b)
					if val != nil && !math.IsNaN(*val) && !math.IsInf(*val, 0) {
						out[i] = val
					}
				}
				return out
			},
		})
	}

	// 1. Valuation Ratios (Point-in-Time dynamic valuation against daily close)
	_ = r.Register(FeatureDef{
		ID:          "pb_raw",
		Name:        "Price to Book (Raw Unadjusted)",
		Category:    CategoryFundamental,
		WarmupBars:  1,
		Unit:        "ratio",
		Description: "Daily close divided by Point-in-Time book value per share (UNADJUSTED_PRICE)",
		Compute: func(bars []Bar) []*float64 {
			out := make([]*float64, len(bars))
			for i, b := range bars {
				if b.Fundamentals == nil || b.Fundamentals.IsStale {
					continue
				}
				if b.Fundamentals.BookValuePerShare != nil && *b.Fundamentals.BookValuePerShare > 0 && b.Close > 0 {
					pb := b.Close / *b.Fundamentals.BookValuePerShare
					out[i] = &pb
				}
			}
			return out
		},
	})

	_ = r.Register(FeatureDef{
		ID:          "pe_raw",
		Name:        "Price to Earnings (Raw Unadjusted)",
		Category:    CategoryFundamental,
		WarmupBars:  1,
		Unit:        "ratio",
		Description: "Daily close divided by Point-in-Time annualized EPS (UNADJUSTED_PRICE)",
		Compute: func(bars []Bar) []*float64 {
			out := make([]*float64, len(bars))
			for i, b := range bars {
				if b.Fundamentals == nil || b.Fundamentals.IsStale {
					continue
				}
				if b.Fundamentals.EPS != nil && *b.Fundamentals.EPS > 0 && b.Close > 0 {
					pe := b.Close / *b.Fundamentals.EPS
					out[i] = &pe
				}
			}
			return out
		},
	})

	// 2. Profitability
	registerFundamentalRatio("roe", "Return on Equity", "percent", "Annualized Net Income / Equity * 100", func(b Bar) *float64 {
		return b.Fundamentals.ROE
	})
	registerFundamentalRatio("roa", "Return on Assets", "percent", "Annualized Net Income / Assets * 100", func(b Bar) *float64 {
		return b.Fundamentals.ROA
	})
	registerFundamentalRatio("gross_margin", "Gross Margin", "percent", "Gross Profit / Revenue * 100", func(b Bar) *float64 {
		return b.Fundamentals.GrossMargin
	})
	registerFundamentalRatio("operating_margin", "Operating Margin", "percent", "Operating Profit / Revenue * 100", func(b Bar) *float64 {
		return b.Fundamentals.OperatingMargin
	})
	registerFundamentalRatio("net_margin", "Net Margin", "percent", "Net Income / Revenue * 100", func(b Bar) *float64 {
		return b.Fundamentals.NetMargin
	})

	// 3. Leverage & Solvency
	registerFundamentalRatio("debt_to_assets", "Debt to Assets", "ratio", "Total Liabilities / Total Assets", func(b Bar) *float64 {
		return b.Fundamentals.DebtToAssets
	})
	registerFundamentalRatio("debt_to_equity", "Debt to Equity", "ratio", "Total Liabilities / Total Equity", func(b Bar) *float64 {
		return b.Fundamentals.DebtToEquity
	})
	registerFundamentalRatio("financial_leverage", "Financial Leverage", "ratio", "Total Assets / Total Equity", func(b Bar) *float64 {
		return b.Fundamentals.FinancialLeverage
	})
	registerFundamentalRatio("interest_coverage", "Interest Coverage", "ratio", "Operating Profit / Financial Expenses", func(b Bar) *float64 {
		return b.Fundamentals.InterestCoverage
	})

	// 4. Liquidity
	registerFundamentalRatio("current_ratio", "Current Ratio", "ratio", "Current Assets / Current Liabilities", func(b Bar) *float64 {
		return b.Fundamentals.CurrentRatio
	})
	registerFundamentalRatio("quick_ratio", "Quick Ratio", "ratio", "Quick Assets / Current Liabilities", func(b Bar) *float64 {
		return b.Fundamentals.QuickRatio
	})
	registerFundamentalRatio("cash_ratio", "Cash Ratio", "ratio", "Cash / Current Liabilities", func(b Bar) *float64 {
		return b.Fundamentals.CashRatio
	})

	// 5. Efficiency & Activity
	registerFundamentalRatio("asset_turnover", "Asset Turnover", "ratio", "Annualized Revenue / Total Assets", func(b Bar) *float64 {
		return b.Fundamentals.AssetTurnover
	})

	// 6. Earnings Quality & Growth
	registerFundamentalRatio("accruals_ratio", "Accruals Ratio", "ratio", "(Net Income - CFO) / Total Assets", func(b Bar) *float64 {
		return b.Fundamentals.AccrualsRatio
	})
	registerFundamentalRatio("cash_to_net_income", "Cash to Net Income (Quality)", "ratio", "Operating Cash Flow / Net Income", func(b Bar) *float64 {
		return b.Fundamentals.CashToNetIncome
	})
	registerFundamentalRatio("yoy_revenue_growth", "YoY Revenue Growth", "percent", "Year-over-Year Operating Revenue Growth %", func(b Bar) *float64 {
		return b.Fundamentals.YoYRevenueGrowth
	})
	registerFundamentalRatio("yoy_net_income_growth", "YoY Net Income Growth", "percent", "Year-over-Year Net Income Growth %", func(b Bar) *float64 {
		return b.Fundamentals.YoYNetIncomeGrowth
	})
}

// FormatFundamentalSummary returns a concise string representation of fundamental features for a bar.
func FormatFundamentalSummary(b Bar) string {
	if b.Fundamentals == nil {
		return "Fundamentals: N/A"
	}
	if b.Fundamentals.IsStale {
		return fmt.Sprintf("Fundamentals: Stale (%d days old)", b.Fundamentals.ReportAgeDays)
	}
	return fmt.Sprintf("Fundamentals: Current (%dM report, %d days old)", b.Fundamentals.PeriodMonths, b.Fundamentals.ReportAgeDays)
}
