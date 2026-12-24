package fundamentals

import "fmt"

// PiotroskiSignal represents one of the 9 binary Piotroski F-Score checks.
// Passed is nil when the required line items or prior-period report are missing.
type PiotroskiSignal struct {
	Key    string `json:"key"`
	Group  string `json:"group"` // profitability, leverage_liquidity, efficiency
	Passed *bool  `json:"passed"`
	Detail string `json:"detail"`
}

// PiotroskiResult holds the computed Piotroski F-Score (0-9) and explicit coverage.
// Never treats missing items as failures; callers should inspect AvailableCount/IsComplete.
type PiotroskiResult struct {
	Score          int               `json:"score"`
	AvailableCount int               `json:"available_count"`
	MaxScore       int               `json:"max_score"`
	IsComplete     bool              `json:"is_complete"`
	Signals        []PiotroskiSignal `json:"signals"`
}

func boolPtr(v bool) *bool { return &v }

func getPeriodFactor(r *ParsedReport) float64 {
	if r != nil && r.Metadata.PeriodMonths > 0 && r.Metadata.PeriodMonths < 12 {
		return 12.0 / float64(r.Metadata.PeriodMonths)
	}
	return 1.0
}

// ComputePiotroskiFScore evaluates the 9 standard Piotroski F-Score criteria from two
// comparable ParsedReports (current and prior year / equivalent period).
// When curShares and prevShares are both > 0 they are used for the dilution check;
// otherwise stated_capital is used as a proxy (flagged in Detail).
func ComputePiotroskiFScore(cur, prev *ParsedReport, curShares, prevShares int64) PiotroskiResult {
	res := PiotroskiResult{MaxScore: 9, Signals: make([]PiotroskiSignal, 0, 9)}
	add := func(key, group string, passed *bool, detail string) {
		res.Signals = append(res.Signals, PiotroskiSignal{Key: key, Group: group, Passed: passed, Detail: detail})
		if passed != nil {
			res.AvailableCount++
			if *passed {
				res.Score++
			}
		}
	}

	if cur == nil {
		return res
	}

	curAnn := getPeriodFactor(cur)
	prevAnn := getPeriodFactor(prev)

	curNI := cur.GetItem("net_income")
	curOCF := cur.GetItem("operating_cash_flow")
	curAssets := cur.GetItem("total_assets")
	curRev := cur.GetItem("operating_revenue")
	curGP := cur.GetItem("gross_profit")
	curLTB := cur.GetItem("long_term_borrowings")
	curCA := cur.GetItem("total_current_assets")
	if curCA == nil {
		curCA = cur.GetItem("current_assets")
	}
	curCL := cur.GetItem("total_current_liabilities")
	if curCL == nil {
		curCL = cur.GetItem("current_liabilities")
	}
	curCap := cur.GetItem("stated_capital")

	var curROA, prevROA *float64
	if curNI != nil && curAssets != nil && *curAssets > 0 {
		v := (*curNI * curAnn) / *curAssets
		curROA = &v
	}

	// 1. Positive ROA
	if curROA != nil {
		add("roa_positive", "profitability", boolPtr(*curROA > 0), fmt.Sprintf("annualized ROA=%.4f", *curROA))
	} else {
		add("roa_positive", "profitability", nil, "missing net_income or total_assets")
	}

	// 2. Positive Operating Cash Flow
	if curOCF != nil {
		add("ocf_positive", "profitability", boolPtr(*curOCF > 0), fmt.Sprintf("OCF=%.0f", *curOCF))
	} else {
		add("ocf_positive", "profitability", nil, "missing operating_cash_flow")
	}

	// 3. Delta ROA > 0 (year-over-year)
	if prev != nil {
		prevNI := prev.GetItem("net_income")
		prevAssets := prev.GetItem("total_assets")
		if prevNI != nil && prevAssets != nil && *prevAssets > 0 {
			v := (*prevNI * prevAnn) / *prevAssets
			prevROA = &v
		}
	}
	if curROA != nil && prevROA != nil {
		add("delta_roa_positive", "profitability", boolPtr(*curROA > *prevROA), fmt.Sprintf("cur=%.4f prev=%.4f", *curROA, *prevROA))
	} else {
		add("delta_roa_positive", "profitability", nil, "missing current or prior ROA")
	}

	// 4. Accruals / Cash Quality: OCF > Net Income
	if curOCF != nil && curNI != nil {
		add("ocf_gt_net_income", "profitability", boolPtr(*curOCF > *curNI), fmt.Sprintf("OCF=%.0f NI=%.0f", *curOCF, *curNI))
	} else {
		add("ocf_gt_net_income", "profitability", nil, "missing operating_cash_flow or net_income")
	}

	// 5. Lower Leverage (long-term debt / total assets decreased)
	if curLTB != nil && curAssets != nil && *curAssets > 0 && prev != nil {
		prevLTB := prev.GetItem("long_term_borrowings")
		prevAssets := prev.GetItem("total_assets")
		if prevLTB != nil && prevAssets != nil && *prevAssets > 0 {
			curLev := *curLTB / *curAssets
			prevLev := *prevLTB / *prevAssets
			add("delta_leverage_down", "leverage_liquidity", boolPtr(curLev <= prevLev), fmt.Sprintf("cur=%.4f prev=%.4f", curLev, prevLev))
		} else {
			add("delta_leverage_down", "leverage_liquidity", nil, "missing prior long_term_borrowings or total_assets")
		}
	} else {
		add("delta_leverage_down", "leverage_liquidity", nil, "missing leverage inputs or prior report")
	}

	// 6. Higher Liquidity (current ratio increased)
	if curCA != nil && curCL != nil && *curCL > 0 && prev != nil {
		prevCA := prev.GetItem("total_current_assets")
		if prevCA == nil {
			prevCA = prev.GetItem("current_assets")
		}
		prevCL := prev.GetItem("total_current_liabilities")
		if prevCL == nil {
			prevCL = prev.GetItem("current_liabilities")
		}
		if prevCA != nil && prevCL != nil && *prevCL > 0 {
			curCR := *curCA / *curCL
			prevCR := *prevCA / *prevCL
			add("delta_current_ratio_up", "leverage_liquidity", boolPtr(curCR > prevCR), fmt.Sprintf("cur=%.4f prev=%.4f", curCR, prevCR))
		} else {
			add("delta_current_ratio_up", "leverage_liquidity", nil, "missing prior current assets/liabilities")
		}
	} else {
		add("delta_current_ratio_up", "leverage_liquidity", nil, "missing current ratio inputs or prior report")
	}

	// 7. No Equity Dilution
	switch {
	case curShares > 0 && prevShares > 0:
		add("no_dilution", "leverage_liquidity", boolPtr(curShares <= prevShares), fmt.Sprintf("shares cur=%d prev=%d", curShares, prevShares))
	case curCap != nil && prev != nil && prev.GetItem("stated_capital") != nil:
		prevCap := prev.GetItem("stated_capital")
		add("no_dilution", "leverage_liquidity", boolPtr(*curCap <= *prevCap), fmt.Sprintf("stated_capital proxy cur=%.0f prev=%.0f", *curCap, *prevCap))
	default:
		add("no_dilution", "leverage_liquidity", nil, "missing share counts and prior stated_capital")
	}

	// 8. Higher Gross Margin
	if curGP != nil && curRev != nil && *curRev > 0 && prev != nil {
		prevGP := prev.GetItem("gross_profit")
		prevRev := prev.GetItem("operating_revenue")
		if prevGP != nil && prevRev != nil && *prevRev > 0 {
			curGM := *curGP / *curRev
			prevGM := *prevGP / *prevRev
			add("delta_gross_margin_up", "efficiency", boolPtr(curGM > prevGM), fmt.Sprintf("cur=%.4f prev=%.4f", curGM, prevGM))
		} else {
			add("delta_gross_margin_up", "efficiency", nil, "missing prior gross_profit or operating_revenue")
		}
	} else {
		add("delta_gross_margin_up", "efficiency", nil, "missing gross margin inputs or prior report")
	}

	// 9. Higher Asset Turnover
	if curRev != nil && curAssets != nil && *curAssets > 0 && prev != nil {
		prevRev := prev.GetItem("operating_revenue")
		prevAssets := prev.GetItem("total_assets")
		if prevRev != nil && prevAssets != nil && *prevAssets > 0 {
			curAT := (*curRev * curAnn) / *curAssets
			prevAT := (*prevRev * prevAnn) / *prevAssets
			add("delta_asset_turnover_up", "efficiency", boolPtr(curAT > prevAT), fmt.Sprintf("cur=%.4f prev=%.4f", curAT, prevAT))
		} else {
			add("delta_asset_turnover_up", "efficiency", nil, "missing prior operating_revenue or total_assets")
		}
	} else {
		add("delta_asset_turnover_up", "efficiency", nil, "missing asset turnover inputs or prior report")
	}

	res.IsComplete = res.AvailableCount == res.MaxScore
	return res
}
