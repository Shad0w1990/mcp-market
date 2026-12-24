package events

import (
	"math"
	"sort"
	"strings"

	"mcp-market/internal/normalizer"
)

// Fund category labels returned by ClassifyFund.
const (
	FundFixedIncome = "fixed_income"
	FundGold        = "gold"
	FundLeveraged   = "leveraged"
	FundEquity      = "equity"
	FundOther       = "other_fund"
)

// Instrument class labels used by ClassifyBoard.
const (
	ClassStock      = "stock"
	ClassRight      = "right"
	ClassFund       = "fund"
	ClassBond       = "bond"
	ClassDerivative = "derivative"
	ClassOther      = "other"
)

// Selling-pressure labels (descriptive, single session).
const (
	PressureLow      = "LOW"
	PressureModerate = "MODERATE"
	PressureElevated = "ELEVATED"
	PressureHigh     = "HIGH"
	PressureSevere   = "SEVERE"
)

var stockBoardsByFlow = map[int]map[string]bool{
	1: {"N1": true, "N2": true, "G1": true, "NS": true, "91": true, "1N": true},
	2: {"Z1": true, "1Z": true, "V1": true, "W1": true, "71": true, "D1": true, "19": true},
	4: {"P1": true, "P2": true, "C1": true, "L1": true},
}

var rightBoardsByFlow = map[int]map[string]bool{
	1: {"F3": true, "G3": true},
	2: {"U3": true, "K2": true, "2Z": true, "16": true},
	4: {"16": true},
}

var fundBoardsByFlow = map[int]map[string]bool{
	1: {"51": true, "52": true, "54": true, "5A": true, "5N": true, "5O": true, "H1": true, "H2": true, "H4": true, "HN": true},
	2: {"1A": true, "2A": true, "4A": true, "T1": true, "T2": true, "T4": true, "T5": true, "T6": true, "TA": true, "TJ": true, "TL": true, "TS": true},
}

var bondBoardsByFlow = map[int]map[string]bool{
	2: {"17": true, "27": true, "47": true, "I1": true, "I2": true, "I4": true},
}

// ClassifyBoard maps a TSETMC market watch (flow, board code) pair to an
// instrument class. It is a heuristic for scoping market breadth to stocks
// (Bourse main/second boards, FaraBourse first/second/innovator boards, and
// the FaraBourse base market tiers) while excluding rights, funds, bonds,
// and derivatives from stock statistics.
func ClassifyBoard(flow int, boardCode string) string {
	code := strings.ToUpper(strings.TrimSpace(boardCode))
	switch flow {
	case 1:
		if stockBoardsByFlow[1][code] {
			return ClassStock
		}
		if rightBoardsByFlow[1][code] {
			return ClassRight
		}
		if fundBoardsByFlow[1][code] {
			return ClassFund
		}
	case 2:
		if stockBoardsByFlow[2][code] {
			return ClassStock
		}
		if rightBoardsByFlow[2][code] {
			return ClassRight
		}
		if fundBoardsByFlow[2][code] {
			return ClassFund
		}
		if bondBoardsByFlow[2][code] {
			return ClassBond
		}
	case 4:
		if stockBoardsByFlow[4][code] {
			return ClassStock
		}
		if rightBoardsByFlow[4][code] {
			return ClassRight
		}
	case 3:
		return ClassDerivative
	}
	return ClassOther
}

// BreadthItem is one instrument's end-of-session snapshot, decoupled from any
// upstream provider model.
type BreadthItem struct {
	InsCode        string
	Symbol         string
	CompanyName    string
	Sector         string
	BoardCode      string
	YVal           string
	NAV            float64
	Class          string
	Close          float64 // closing price (PClosing)
	Last           float64 // last trade price
	YesterdayClose float64
	UpperLimit     float64
	LowerLimit     float64
	TotalShares    float64
	Volume         int64
	Value          float64 // turnover in Rials
}

// FlowInput holds today's cumulative real (individual) and legal
// (institutional) buy/sell share volumes and real participant counts for one instrument.
type FlowInput struct {
	BuyRealShares   int64
	SellRealShares  int64
	BuyLegalShares  int64
	SellLegalShares int64
	BuyRealCount    int64
	SellRealCount   int64
}

// ClassifyFund buckets an ETF/fund instrument into fixed_income, gold, leveraged,
// equity, or other_fund using TSETMC instrument metadata and normalized Persian text.
// Ambiguous funds fall into other_fund rather than polluting a target bucket.
func ClassifyFund(it BreadthItem) string {
	name := normalizer.NormalizePersian(it.CompanyName + " " + it.Symbol)
	switch {
	case strings.Contains(name, "اهرمی"):
		return FundLeveraged
	case strings.Contains(name, "طلا") || strings.Contains(name, "سکه"):
		return FundGold
	case strings.Contains(name, "مختلط"):
		return FundOther
	case strings.Contains(name, "درآمد ثابت") || strings.Contains(name, "ثابت"):
		return FundFixedIncome
	case strings.Contains(name, "سهامی") || strings.Contains(name, "شاخصی") || strings.Contains(name, "سهام"):
		return FundEquity
	default:
		return FundOther
	}
}

// FundFlowBucket aggregates turnover, net real flow, and average NAV spread for one fund category.
type FundFlowBucket struct {
	Count             int     `json:"count"`
	TradedCount       int     `json:"traded_count"`
	TurnoverRial      float64 `json:"turnover_rial"`
	RealNetValueRial  float64 `json:"real_net_value_rial"`
	FlowToTurnoverPct float64 `json:"flow_to_turnover_pct,omitempty"`
	AvgNAVSpreadPct   float64 `json:"avg_nav_spread_pct,omitempty"`
	NAVSpreadSamples  int     `json:"nav_spread_samples,omitempty"`
}

// BreadthSummary covers advancers/decliners, price-limit locks, return
// dispersion, and turnover for the stock scope.
type BreadthSummary struct {
	UniverseCount        int     `json:"universe_count"`
	ActiveCount          int     `json:"active_count"`
	TradedCount          int     `json:"traded_count"`
	NoTradeCount         int     `json:"no_trade_count"`
	Advancing            int     `json:"advancing"`
	Declining            int     `json:"declining"`
	Unchanged            int     `json:"unchanged"`
	AdvancingPct         float64 `json:"advancing_pct"`
	DecliningPct         float64 `json:"declining_pct"`
	UnchangedPct         float64 `json:"unchanged_pct"`
	ClosedAtUpperLimit   int     `json:"closed_at_upper_limit"`
	ClosedAtLowerLimit   int     `json:"closed_at_lower_limit"`
	UpperLimitPct        float64 `json:"upper_limit_locked_pct"`
	LowerLimitPct        float64 `json:"lower_limit_locked_pct"`
	EqualWeightChangePct float64 `json:"equal_weight_mean_change_pct"`
	MedianChangePct      float64 `json:"median_change_pct"`
	CapWeightedChangePct float64 `json:"cap_weighted_change_pct"`
	EquityTurnoverRial   float64 `json:"equity_turnover_rial"`
	PriceBasis           string  `json:"price_basis"`
}

// FlowSummary aggregates real-vs-legal net share flow across the stock scope.
type FlowSummary struct {
	CoveredSymbols     int     `json:"covered_symbols"`
	RealNetShares      int64   `json:"real_net_shares"`
	RealNetValueRial   float64 `json:"real_net_value_rial"`
	LegalNetShares     int64   `json:"legal_net_shares"`
	LegalNetValueRial  float64 `json:"legal_net_value_rial"`
	SymbolsRealNetBuy  int     `json:"symbols_real_net_buy"`
	SymbolsRealNetSell int     `json:"symbols_real_net_sell"`
	SymbolsRealNetZero int     `json:"symbols_real_net_zero"`
}

// SectorSummary is one sector's single-session reaction.
type SectorSummary struct {
	Sector           string  `json:"sector"`
	Count            int     `json:"count"`
	TradedCount      int     `json:"traded_count"`
	MedianChangePct  float64 `json:"median_change_pct"`
	TurnoverRial     float64 `json:"turnover_rial"`
	TurnoverSharePct float64 `json:"turnover_share_pct,omitempty"`
	RealNetValueRial float64 `json:"real_net_value_rial,omitempty"`
	BuyerPowerRatio  float64 `json:"buyer_power_ratio,omitempty"`
	ClosedAtLower    int     `json:"closed_at_lower_limit"`
	ClosedAtUpper    int     `json:"closed_at_upper_limit"`
}

// BreadthSnapshot is the full single-session reaction measurement.
type BreadthSnapshot struct {
	Scope           string                    `json:"scope"`
	Breadth         BreadthSummary            `json:"breadth"`
	Flows           *FlowSummary              `json:"flows,omitempty"`
	FundFlows       map[string]FundFlowBucket `json:"fund_flows,omitempty"`
	SectorWeakest   []SectorSummary           `json:"sector_weakest"`
	SectorStrongest []SectorSummary           `json:"sector_strongest"`
	SectorCount     int                       `json:"sector_count"`
	// SectorStats exposes every qualifying sector (at least 3 active stocks)
	// for lookups by other analysis steps. It is not serialized so tool output
	// stays compact.
	SectorStats     map[string]SectorSummary `json:"-"`
	SellingPressure float64                  `json:"selling_pressure_score"`
	PressureLabel   string                   `json:"selling_pressure_label"`
	ExcludedByClass map[string]int           `json:"excluded_by_class"`
	Notes           []string                 `json:"notes"`
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// ComputeBreadth measures how the stock market actually traded in one
// session. It is strictly descriptive: the selling-pressure score summarizes
// observed breadth, limit locks, and dispersion; it is not a forecast and not
// a trading signal.
func ComputeBreadth(items []BreadthItem, flows map[string]FlowInput) BreadthSnapshot {
	snap := BreadthSnapshot{
		Scope:           "stocks (Bourse main/second, FaraBourse first/second/innovator, FaraBourse base market)",
		SectorWeakest:   []SectorSummary{},
		SectorStrongest: []SectorSummary{},
		ExcludedByClass: map[string]int{},
		Notes:           []string{},
	}

	type activeItem struct {
		item        BreadthItem
		change      float64
		lockedUpper bool
		lockedLower bool
		traded      bool
	}

	var active []activeItem
	var changes []float64
	fundBuckets := map[string]*FundFlowBucket{}
	fundNAVSpreadSum := map[string]float64{}

	for _, it := range items {
		class := it.Class
		if class == "" {
			class = ClassOther
		}
		if class != ClassStock {
			snap.ExcludedByClass[class]++
			if class == ClassFund || it.YVal == "305" {
				cat := ClassifyFund(it)
				fb, ok := fundBuckets[cat]
				if !ok {
					fb = &FundFlowBucket{}
					fundBuckets[cat] = fb
				}
				fb.Count++
				if it.Volume > 0 {
					fb.TradedCount++
					fb.TurnoverRial += it.Value
					if it.NAV > 0 && it.Last > 0 {
						fundNAVSpreadSum[cat] += (it.Last - it.NAV) / it.NAV * 100
						fb.NAVSpreadSamples++
					}
				}
				if f, ok := flows[it.InsCode]; ok && it.Close > 0 {
					fb.RealNetValueRial += float64(f.BuyRealShares-f.SellRealShares) * it.Close
				}
			}
			continue
		}
		snap.Breadth.UniverseCount++
		if it.Close <= 0 || it.YesterdayClose <= 0 {
			continue
		}
		change := (it.Close/it.YesterdayClose - 1) * 100
		traded := it.Volume > 0
		lockedUpper := traded && it.UpperLimit > 0 && it.Last > 0 && it.Last >= it.UpperLimit-0.5
		lockedLower := traded && it.LowerLimit > 0 && it.Last > 0 && it.Last <= it.LowerLimit+0.5
		// A symbol cannot be locked at both limits.
		if lockedUpper && lockedLower {
			lockedLower = false
		}
		active = append(active, activeItem{item: it, change: change, lockedUpper: lockedUpper, lockedLower: lockedLower, traded: traded})
		changes = append(changes, change)
	}

	b := &snap.Breadth
	b.PriceBasis = "PClosing vs previous PClosing"
	b.ActiveCount = len(active)
	if b.ActiveCount == 0 {
		snap.PressureLabel = "UNKNOWN"
		snap.Notes = append(snap.Notes, "No active stock quotes in snapshot.")
		return snap
	}

	var (
		sumChange      float64
		capWeightSum   float64
		capWeightedRet float64
		turnover       float64
	)

	if len(fundBuckets) > 0 {
		snap.FundFlows = make(map[string]FundFlowBucket, len(fundBuckets))
		for cat, fb := range fundBuckets {
			fb.TurnoverRial = math.Round(fb.TurnoverRial)
			fb.RealNetValueRial = math.Round(fb.RealNetValueRial)
			if fb.TurnoverRial > 0 {
				fb.FlowToTurnoverPct = round2(fb.RealNetValueRial / fb.TurnoverRial * 100)
			}
			if fb.NAVSpreadSamples > 0 {
				fb.AvgNAVSpreadPct = round2(fundNAVSpreadSum[cat] / float64(fb.NAVSpreadSamples))
			}
			snap.FundFlows[cat] = *fb
		}
	}

	sectorAcc := map[string]*SectorSummary{}
	sectorChanges := map[string][]float64{}
	type sectorFlowAcc struct {
		realNetValue float64
		buyShares    int64
		sellShares   int64
		buyCount     int64
		sellCount    int64
	}
	sectorFlows := map[string]*sectorFlowAcc{}

	for _, a := range active {
		it := a.item
		if a.traded {
			b.TradedCount++
			turnover += it.Value
		}
		switch {
		case it.Close > it.YesterdayClose:
			b.Advancing++
		case it.Close < it.YesterdayClose:
			b.Declining++
		default:
			b.Unchanged++
		}
		if a.lockedUpper {
			b.ClosedAtUpperLimit++
		}
		if a.lockedLower {
			b.ClosedAtLowerLimit++
		}
		sumChange += a.change
		if it.TotalShares > 0 {
			w := it.TotalShares * it.Close
			capWeightSum += w
			capWeightedRet += w * a.change
		}

		secName := strings.TrimSpace(it.Sector)
		if secName != "" {
			s, ok := sectorAcc[secName]
			if !ok {
				s = &SectorSummary{Sector: secName}
				sectorAcc[secName] = s
			}
			s.Count++
			if a.traded {
				s.TradedCount++
				s.TurnoverRial += it.Value
			}
			if a.lockedLower {
				s.ClosedAtLower++
			}
			if a.lockedUpper {
				s.ClosedAtUpper++
			}
			sectorChanges[secName] = append(sectorChanges[secName], a.change)
			if f, ok := flows[it.InsCode]; ok {
				sf, ok := sectorFlows[secName]
				if !ok {
					sf = &sectorFlowAcc{}
					sectorFlows[secName] = sf
				}
				sf.realNetValue += float64(f.BuyRealShares-f.SellRealShares) * it.Close
				sf.buyShares += f.BuyRealShares
				sf.sellShares += f.SellRealShares
				sf.buyCount += f.BuyRealCount
				sf.sellCount += f.SellRealCount
			}
		}
	}

	b.NoTradeCount = b.ActiveCount - b.TradedCount
	b.EquityTurnoverRial = math.Round(turnover)
	b.AdvancingPct = round2(float64(b.Advancing) / float64(b.ActiveCount) * 100)
	b.DecliningPct = round2(float64(b.Declining) / float64(b.ActiveCount) * 100)
	b.UnchangedPct = round2(float64(b.Unchanged) / float64(b.ActiveCount) * 100)
	b.UpperLimitPct = round2(float64(b.ClosedAtUpperLimit) / float64(b.ActiveCount) * 100)
	b.LowerLimitPct = round2(float64(b.ClosedAtLowerLimit) / float64(b.ActiveCount) * 100)
	b.EqualWeightChangePct = round2(sumChange / float64(b.ActiveCount))
	sortedChanges := append([]float64(nil), changes...)
	sort.Float64s(sortedChanges)
	b.MedianChangePct = round2(median(sortedChanges))
	if capWeightSum > 0 {
		b.CapWeightedChangePct = round2(capWeightedRet / capWeightSum)
	}

	// Sector league table: only sectors with a meaningful cross-section.
	var sectors []SectorSummary
	for name, s := range sectorAcc {
		if s.Count < 3 {
			continue
		}
		sc := append([]float64(nil), sectorChanges[name]...)
		sort.Float64s(sc)
		s.MedianChangePct = round2(median(sc))
		s.TurnoverRial = math.Round(s.TurnoverRial)
		if b.EquityTurnoverRial > 0 {
			s.TurnoverSharePct = round2(s.TurnoverRial / b.EquityTurnoverRial * 100)
		}
		if sf, ok := sectorFlows[name]; ok {
			s.RealNetValueRial = math.Round(sf.realNetValue)
			if sf.buyCount > 0 && sf.sellCount > 0 && sf.sellShares > 0 && sf.buyShares > 0 {
				perBuyer := float64(sf.buyShares) / float64(sf.buyCount)
				perSeller := float64(sf.sellShares) / float64(sf.sellCount)
				if perSeller > 0 {
					s.BuyerPowerRatio = round2(perBuyer / perSeller)
				}
			}
		}
		sectors = append(sectors, *s)
	}
	sort.Slice(sectors, func(i, j int) bool {
		if sectors[i].MedianChangePct != sectors[j].MedianChangePct {
			return sectors[i].MedianChangePct < sectors[j].MedianChangePct
		}
		if sectors[i].TurnoverRial != sectors[j].TurnoverRial {
			return sectors[i].TurnoverRial > sectors[j].TurnoverRial
		}
		return sectors[i].Sector < sectors[j].Sector
	})
	snap.SectorCount = len(sectors)
	snap.SectorStats = make(map[string]SectorSummary, len(sectors))
	for _, s := range sectors {
		snap.SectorStats[s.Sector] = s
	}
	weakN := 7
	if len(sectors) < weakN {
		weakN = len(sectors)
	}
	snap.SectorWeakest = append(snap.SectorWeakest, sectors[:weakN]...)
	strongN := 5
	if len(sectors) < strongN {
		strongN = len(sectors)
	}
	for i := len(sectors) - 1; i >= len(sectors)-strongN; i-- {
		snap.SectorStrongest = append(snap.SectorStrongest, sectors[i])
	}

	// Real vs legal net flow over the stock scope.
	if len(flows) > 0 {
		fs := &FlowSummary{}
		for _, a := range active {
			f, ok := flows[a.item.InsCode]
			if !ok {
				continue
			}
			fs.CoveredSymbols++
			realNet := f.BuyRealShares - f.SellRealShares
			legalNet := f.BuyLegalShares - f.SellLegalShares
			fs.RealNetShares += realNet
			fs.LegalNetShares += legalNet
			fs.RealNetValueRial += float64(realNet) * a.item.Close
			fs.LegalNetValueRial += float64(legalNet) * a.item.Close
			switch {
			case realNet > 0:
				fs.SymbolsRealNetBuy++
			case realNet < 0:
				fs.SymbolsRealNetSell++
			default:
				fs.SymbolsRealNetZero++
			}
		}
		if fs.CoveredSymbols > 0 {
			fs.RealNetValueRial = math.Round(fs.RealNetValueRial)
			fs.LegalNetValueRial = math.Round(fs.LegalNetValueRial)
			snap.Flows = fs
		} else {
			snap.Notes = append(snap.Notes, "Client-type flows were fetched but no stock InsCodes matched.")
		}
	} else {
		snap.Notes = append(snap.Notes, "Real/legal flow was not available for this snapshot.")
	}

	// Descriptive selling-pressure score (0 = calm, 100 = heavy sell pressure).
	decliningShare := float64(b.Declining) / float64(b.ActiveCount)
	locks := b.ClosedAtLowerLimit + b.ClosedAtUpperLimit
	lockComponent := 0.0
	if locks > 0 {
		lockIntensity := clamp01((float64(locks) / float64(b.ActiveCount)) / 0.10)
		lockComponent = lockIntensity * (float64(b.ClosedAtLowerLimit) / float64(locks))
	}
	// Use the median change for the drop term: mean change can be distorted by a
	// small number of small caps locking up while most of the market sits at its floor.
	dropComponent := clamp01(-b.MedianChangePct / 3.0)
	score := 100 * (0.55*decliningShare + 0.25*lockComponent + 0.20*dropComponent)
	snap.SellingPressure = round2(score)
	switch {
	case score < 25:
		snap.PressureLabel = PressureLow
	case score < 45:
		snap.PressureLabel = PressureModerate
	case score < 60:
		snap.PressureLabel = PressureElevated
	case score < 75:
		snap.PressureLabel = PressureHigh
	default:
		snap.PressureLabel = PressureSevere
	}

	snap.Notes = append(snap.Notes,
		"Breadth uses PClosing versus previous PClosing across stock boards only.",
		"Closed-at-limit is detected from LastPrice equal to the permitted daily limit; remaining queue size is not part of this snapshot.",
		"The selling-pressure score is a descriptive single-session summary, not a forecast or signal.",
	)
	return snap
}
