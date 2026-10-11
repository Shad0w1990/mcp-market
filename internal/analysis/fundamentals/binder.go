package fundamentals

import (
	"errors"
	"math"
	"strings"
	"time"

	"mcp-market/internal/analysis/features"
	"mcp-market/internal/normalizer"
)

// PopulateBarsFundamentals binds point-in-time financial statements and ratios to trading bars.
// Enforces point-in-time discipline: bar t only sees reports published strictly before or on date t.
// Stale reports beyond policy limits are marked as stale with all ratios set to nil.
func PopulateBarsFundamentals(bars []features.Bar, symbol string, store Store, policy features.StalenessPolicy) error {
	if store == nil {
		return errors.New("fundamentals store cannot be nil")
	}
	if len(bars) == 0 {
		return nil
	}

	for i := range bars {
		b := &bars[i]
		if b.Symbol == "" {
			b.Symbol = symbol
		}

		asOfDate := b.DateShamsi
		if asOfDate == "" {
			asOfDate = b.Date
		}
		asOfDateNorm := strings.ReplaceAll(asOfDate, "-", "/")

		report, err := store.GetLatestAvailableReport(symbol, asOfDateNorm)
		if err != nil || report == nil {
			b.Fundamentals = nil
			continue
		}

		ageDays := calculateReportAgeDays(b, report)
		maxDays := policy.MaxAllowedDays(report.Metadata.PeriodMonths)
		isStale := ageDays > maxDays

		bf := &features.BarFundamentals{
			PublishDate:   report.Metadata.PublishDateTime,
			PeriodMonths:  report.Metadata.PeriodMonths,
			ReportAgeDays: ageDays,
			IsStale:       isStale,
		}

		if !isStale {
			ratios := ComputeRatios(report, nil, b.Close, b.SharesCount, b.SectorCode)

			bf.CurrentRatio = ratios.CurrentRatio
			bf.QuickRatio = ratios.QuickRatio
			bf.CashRatio = ratios.CashRatio
			bf.DebtToAssets = ratios.DebtToAssets
			bf.DebtToEquity = ratios.DebtToEquity
			bf.FinancialLeverage = ratios.FinancialLeverage
			bf.InterestCoverage = ratios.InterestCoverage
			bf.AssetTurnover = ratios.AssetTurnover
			bf.GrossMargin = ratios.GrossMargin
			bf.OperatingMargin = ratios.OperatingMargin
			bf.NetMargin = ratios.NetMargin
			bf.ROA = ratios.ROA
			bf.ROE = ratios.ROE
			bf.BookValuePerShare = ratios.BookValuePerShare
			bf.PriceToBook = ratios.PriceToBook
			bf.PERatio = ratios.PriceToEarnings
			bf.EPS = ratios.EPS
			bf.AccrualsRatio = ratios.AccrualsRatio
			bf.CashToNetIncome = ratios.CashToNetIncome
			bf.YoYRevenueGrowth = ratios.YoYRevenueGrowth
			bf.YoYNetIncomeGrowth = ratios.YoYNetIncomeGrowth
		}

		b.Fundamentals = bf
	}

	return nil
}

// calculateReportAgeDays calculates the elapsed days between report publication and the trading bar date.
func calculateReportAgeDays(b *features.Bar, r *ParsedReport) int {
	barTime := b.Time
	if barTime.IsZero() {
		if b.Date != "" {
			if t, err := time.Parse("2006-01-02", b.Date); err == nil {
				barTime = t
			}
		}
		if barTime.IsZero() && b.DateShamsi != "" {
			if _, t, err := normalizer.ParseJalaliDateTime(b.DateShamsi); err == nil {
				barTime = t
			}
		}
	}

	var reportTime time.Time
	if r.Metadata.PublishDateTime != "" {
		if _, t, err := normalizer.ParseJalaliDateTime(r.Metadata.PublishDateTime); err == nil {
			reportTime = t
		}
	}
	if reportTime.IsZero() && r.Metadata.PeriodEndDateShamsi != "" {
		if _, t, err := normalizer.ParseJalaliDateTime(r.Metadata.PeriodEndDateShamsi); err == nil {
			reportTime = t
		}
	}

	if barTime.IsZero() || reportTime.IsZero() {
		return 0
	}

	diffHours := barTime.Sub(reportTime).Hours()
	if diffHours < 0 {
		return 0
	}
	return int(math.Floor(diffHours / 24.0))
}
