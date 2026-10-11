package fundamentals

import (
	"errors"
	"fmt"
	"math"
	"time"

	"mcp-market/internal/provider/codal"
)

const (
	AccountingTolerancePct = 0.0001 // 0.01% of total assets for floating point and rounding tolerances
)

// ParseReport processes raw financial sheets into a typed, normalized ParsedReport with quality flags.
func ParseReport(meta ReportMetadata, sheets []codal.RawFinancialSheet, mapping *MappingRegistry) (*ParsedReport, error) {
	if meta.TracingNo <= 0 {
		return nil, errors.New("invalid report tracing number")
	}
	if mapping == nil {
		mapping = NewMappingRegistry()
	}

	// Parse Point-in-Time availability timestamp
	if meta.PublishDateTime != "" {
		parsedTime, err := parsePublishDateTime(meta.PublishDateTime)
		if err == nil {
			meta.AvailableFromTime = parsedTime
		}
	}

	scaleFactor := meta.ScaleFactor
	if scaleFactor <= 0 {
		if meta.UnitScale == "million_rials" {
			scaleFactor = 1000000.0
		} else {
			scaleFactor = 1.0
		}
		meta.ScaleFactor = scaleFactor
	}

	var allItems []LineItem
	itemMap := make(map[string]*float64)
	rawItemMap := make(map[string]*float64)

	for _, sheet := range sheets {
		sheetType := SheetType(sheet.SheetType)
		for _, rawItem := range sheet.Items {
			canonicalKey := rawItem.CanonicalKey
			if canonicalKey == "" {
				if mapped, ok := mapping.Resolve(rawItem.PersianLabel); ok {
					canonicalKey = mapped
				} else {
					canonicalKey = "unmapped_" + NormalizePersianLabel(rawItem.PersianLabel)
				}
			}

			var valRials *float64
			if rawItem.RawValue != nil {
				r := *rawItem.RawValue * scaleFactor
				valRials = &r
			}

			item := LineItem{
				ReportID:     meta.ID,
				SheetType:    sheetType,
				PersianLabel: rawItem.PersianLabel,
				CanonicalKey: canonicalKey,
				RawValue:     rawItem.RawValue,
				ValueRials:   valRials,
				NoteNo:       rawItem.NoteNo,
			}

			allItems = append(allItems, item)
			if canonicalKey != "" && valRials != nil {
				itemMap[canonicalKey] = valRials
				rawItemMap[canonicalKey] = rawItem.RawValue
			}
		}
	}

	// Quality and accounting integrity checks
	var flags []QualityFlag

	// 1. Balance sheet double-entry accounting integrity
	flags = append(flags, validateBalanceSheet(meta.ID, itemMap)...)

	// 2. Income statement subtotal integrity
	flags = append(flags, validateIncomeStatement(meta.ID, itemMap)...)

	// 3. Scale anomaly check (e.g. assets < 1B Rials for a listed company)
	flags = append(flags, validateScale(meta.ID, itemMap)...)

	hasError := false
	for _, f := range flags {
		if f.Severity == "ERROR" {
			hasError = true
			break
		}
	}

	return &ParsedReport{
		Metadata:     meta,
		Items:        allItems,
		ItemMap:      itemMap,
		RawItemMap:   rawItemMap,
		QualityFlags: flags,
		IsValid:      !hasError,
	}, nil
}

func validateBalanceSheet(reportID int64, itemMap map[string]*float64) []QualityFlag {
	var flags []QualityFlag

	totalAssets := itemMap["total_assets"]
	totalLiab := itemMap["total_liabilities"]
	totalEquity := itemMap["total_equity"]
	totalLiabAndEquity := itemMap["total_liabilities_and_equity"]

	if totalAssets == nil {
		flags = append(flags, QualityFlag{
			ReportID:  reportID,
			FlagType:  FlagMissingEssentialItem,
			Severity:  "WARNING",
			Details:   "Missing 'total_assets' in balance sheet",
			CreatedAt: time.Now().UTC(),
		})
		return flags
	}

	tol := math.Abs(*totalAssets) * AccountingTolerancePct
	if tol < 1000.0 {
		tol = 1000.0 // Minimum 1000 Rials tolerance
	}

	// Assets == Liabilities + Equity
	if totalLiab != nil && totalEquity != nil {
		calcSum := *totalLiab + *totalEquity
		diff := math.Abs(*totalAssets - calcSum)
		if diff > tol {
			flags = append(flags, QualityFlag{
				ReportID:  reportID,
				FlagType:  FlagBalanceSheetUnbalanced,
				Severity:  "ERROR",
				Details:   fmt.Sprintf("Balance sheet equation mismatch: Assets (%v) != Liabilities (%v) + Equity (%v) [diff: %v]", *totalAssets, *totalLiab, *totalEquity, diff),
				CreatedAt: time.Now().UTC(),
			})
		}
	}

	// Assets == LiabilitiesAndEquity
	if totalLiabAndEquity != nil {
		diff := math.Abs(*totalAssets - *totalLiabAndEquity)
		if diff > tol {
			flags = append(flags, QualityFlag{
				ReportID:  reportID,
				FlagType:  FlagBalanceSheetUnbalanced,
				Severity:  "ERROR",
				Details:   fmt.Sprintf("Balance sheet mismatch: Total Assets (%v) != Total Liabilities & Equity (%v) [diff: %v]", *totalAssets, *totalLiabAndEquity, diff),
				CreatedAt: time.Now().UTC(),
			})
		}
	}

	return flags
}

func validateIncomeStatement(reportID int64, itemMap map[string]*float64) []QualityFlag {
	var flags []QualityFlag

	rev := itemMap["operating_revenue"]
	cogs := itemMap["cogs"]
	gross := itemMap["gross_profit"]

	if rev != nil && cogs != nil && gross != nil {
		tol := math.Max(1000.0, math.Abs(*rev)*AccountingTolerancePct)
		// Note: in Codal cogs is typically reported as negative
		calculatedGross := *rev + *cogs
		if math.Abs(calculatedGross-*gross) > tol {
			flags = append(flags, QualityFlag{
				ReportID:  reportID,
				FlagType:  FlagGrossProfitMismatch,
				Severity:  "WARNING",
				Details:   fmt.Sprintf("Gross profit mismatch: Revenue (%v) + COGS (%v) != Reported Gross Profit (%v)", *rev, *cogs, *gross),
				CreatedAt: time.Now().UTC(),
			})
		}
	}

	preTax := itemMap["pre_tax_profit"]
	tax := itemMap["income_tax"]
	net := itemMap["net_income"]

	if preTax != nil && tax != nil && net != nil {
		tol := math.Max(1000.0, math.Abs(*preTax)*AccountingTolerancePct)
		calculatedNet := *preTax + *tax
		if math.Abs(calculatedNet-*net) > tol {
			flags = append(flags, QualityFlag{
				ReportID:  reportID,
				FlagType:  FlagNetIncomeMismatch,
				Severity:  "WARNING",
				Details:   fmt.Sprintf("Net income mismatch: Pre-tax profit (%v) + Tax (%v) != Reported Net Income (%v)", *preTax, *tax, *net),
				CreatedAt: time.Now().UTC(),
			})
		}
	}

	return flags
}

func validateScale(reportID int64, itemMap map[string]*float64) []QualityFlag {
	var flags []QualityFlag

	assets := itemMap["total_assets"]
	// Listed public companies in Iran have assets exceeding 1 billion Rials (100 million tomans)
	if assets != nil && *assets > 0 && *assets < 1e9 {
		flags = append(flags, QualityFlag{
			ReportID:  reportID,
			FlagType:  FlagScaleAnomaly,
			Severity:  "WARNING",
			Details:   fmt.Sprintf("Total assets (%v Rials) is unusually small for a public company; check scale factor", *assets),
			CreatedAt: time.Now().UTC(),
		})
	}

	return flags
}

func parsePublishDateTime(dtStr string) (time.Time, error) {
	// Codal datetime format: "1403/07/28 14:35:10" or ISO format
	return time.Parse("2006/01/02 15:04:05", dtStr)
}
