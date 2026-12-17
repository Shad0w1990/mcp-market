package golden

import (
	"fmt"
	"math"
	"strings"
	"time"

	"mcp-market/internal/normalizer"
)

// AssetClass represents the regulatory trading instrument classification in TSE/IFB.
type AssetClass string

const (
	AssetOrdinaryStock     AssetClass = "سهام عادی"
	AssetLeveragedFund     AssetClass = "صندوق اهرمی"
	AssetGoldFund          AssetClass = "صندوق طلا"
	AssetPayeYellow        AssetClass = "بازار پایه زرد"
	AssetPayeOrange        AssetClass = "بازار پایه نارنجی"
	AssetPayeRed           AssetClass = "بازار پایه قرمز"
	AssetUncappedAuction   AssetClass = "حراج بازگشایی بدون دامنه"
)

// DynamicMarketRegime captures auto-detected point-in-time regulatory trading limits.
type DynamicMarketRegime struct {
	AssetClass               AssetClass `json:"asset_class"`
	DetectedLimitPct         float64    `json:"detected_limit_pct"`          // Symmetrical/max detected daily limit pct (e.g. 3.0%, 10.0%)
	UpperLimitPct            float64    `json:"upper_limit_pct"`             // PermittedMax vs Yesterday
	LowerLimitPct            float64    `json:"lower_limit_pct"`             // PermittedMin vs Yesterday
	IsAsymmetricBand         bool       `json:"is_asymmetric_band"`          // True if upper != lower (e.g. +3% / -1%)
	IsRestrictedEmergency    bool       `json:"is_restricted_emergency"`     // True if daily limit is reduced by SEO emergency decree (<= 3%)
	HasBaseVolume            bool       `json:"has_base_volume"`             // True for ordinary stocks, false for funds
	VolumeFillRatio          float64    `json:"volume_fill_ratio"`           // Traded volume / BaseVolume (shows closing price fill)
	IsLikelyClosingStarved   bool       `json:"is_likely_closing_starved"`   // Locked without traded volume to satisfy base volume
	NextTradingSessionDate   string     `json:"next_trading_session_date"`   // Shamsi date of next trading day
	DaysUntilNextSession     int        `json:"days_until_next_session"`     // 1 for Sun-Tue, 3 for Wed (weekend risk gap)
	WeekendRiskPenaltyFactor float64    `json:"weekend_risk_penalty_factor"` // Penalty discount for Wed session recommendations
	MarketPhase              string     `json:"market_phase"`                // PRE_OPEN, CONTINUOUS, CLOSED
}

// DetectDynamicMarketRegime inspects prices, thresholds, base volume, and calendar to auto-discover current market rules.
func DetectDynamicMarketRegime(sym GoldenSymbolInput, evalDate time.Time) DynamicMarketRegime {
	qm := sym.Queue

	// 1. Calculate Real Dynamic Price Limits from TSETMC live thresholds
	upperLimit := 0.0
	lowerLimit := 0.0
	if sym.YesterdayPrice > 0 && qm.PermittedMaxPrice > 0 {
		upperLimit = ((qm.PermittedMaxPrice - sym.YesterdayPrice) / sym.YesterdayPrice) * 100.0
		upperLimit = math.Round(upperLimit*10) / 10
	}
	if sym.YesterdayPrice > 0 && qm.PermittedMinPrice > 0 {
		lowerLimit = ((sym.YesterdayPrice - qm.PermittedMinPrice) / sym.YesterdayPrice) * 100.0
		lowerLimit = math.Round(lowerLimit*10) / 10
	}

	detectedLimit := upperLimit
	if detectedLimit == 0 && lowerLimit > 0 {
		detectedLimit = lowerLimit
	}

	isAsymmetric := false
	if upperLimit > 0 && lowerLimit > 0 && math.Abs(upperLimit-lowerLimit) > 0.5 {
		isAsymmetric = true
	}

	// 2. Identify Asset Class dynamically
	assetClass := classifyAsset(sym, detectedLimit)

	// 3. Check Base Volume and Volume Filling
	hasBaseVol := qm.BaseVolume > 1 && assetClass != AssetLeveragedFund && assetClass != AssetGoldFund
	fillRatio := 1.0
	if hasBaseVol && qm.BaseVolume > 0 {
		fillRatio = float64(sym.Volume) / float64(qm.BaseVolume)
		fillRatio = math.Round(fillRatio*100) / 100
	}

	// Starved closing price check: If locked at upper limit but volume hasn't filled base volume
	isClosingStarved := false
	if qm.IsAtUpperLimit && hasBaseVol && fillRatio < 0.80 {
		isClosingStarved = true
	}

	// 4. Calendar & Next Trading Session Calculation
	nextDate, daysGap, isWeekendGap := ResolveNextTradingSession(evalDate)
	nextShamsi := formatShamsiDate(nextDate)

	// Apply weekend news penalty (if evaluating on Wednesday or right before extended holiday)
	weekendPenalty := 1.0
	if isWeekendGap || daysGap >= 3 {
		// 15% discount for holding risk over multi-day closures (geopolitical/news risk)
		weekendPenalty = 0.85
	}

	isRestrictedEmergency := false
	if assetClass == AssetOrdinaryStock && detectedLimit <= 3.1 && detectedLimit >= 1.0 {
		isRestrictedEmergency = true
	}

	phase := determineMarketPhase(evalDate)

	return DynamicMarketRegime{
		AssetClass:               assetClass,
		DetectedLimitPct:         detectedLimit,
		UpperLimitPct:            upperLimit,
		LowerLimitPct:            lowerLimit,
		IsAsymmetricBand:         isAsymmetric,
		IsRestrictedEmergency:    isRestrictedEmergency,
		HasBaseVolume:            hasBaseVol,
		VolumeFillRatio:          fillRatio,
		IsLikelyClosingStarved:   isClosingStarved,
		NextTradingSessionDate:   nextShamsi,
		DaysUntilNextSession:     daysGap,
		WeekendRiskPenaltyFactor: weekendPenalty,
		MarketPhase:              phase,
	}
}

func determineMarketPhase(t time.Time) string {
	loc := normalizer.IranStandardLocation
	local := t.In(loc)
	weekday := local.Weekday()

	if weekday == time.Thursday || weekday == time.Friday || isTSEHoliday(local) {
		return "CLOSED"
	}

	hour := local.Hour()
	min := local.Minute()
	timeMinutes := hour*60 + min

	// 08:45 = 525, 09:00 = 540, 12:30 = 750, 15:00 = 900
	if timeMinutes >= 525 && timeMinutes < 540 {
		return "PRE_OPEN"
	}
	if timeMinutes >= 540 && timeMinutes <= 750 {
		return "CONTINUOUS"
	}
	if timeMinutes > 750 && timeMinutes <= 900 {
		return "AFTERNOON_FUNDS"
	}
	return "CLOSED"
}

func classifyAsset(sym GoldenSymbolInput, detectedLimit float64) AssetClass {
	s := strings.TrimSpace(sym.Symbol)
	c := strings.TrimSpace(sym.CompanyName)
	b := strings.TrimSpace(sym.MarketBoard)

	// Leveraged Funds check (اهرم، توان، جهش، موج، شتاب، بیدار، ...)
	if strings.Contains(s, "اهرم") || strings.Contains(s, "توان") || strings.Contains(s, "جهش") ||
		strings.Contains(s, "موج") || strings.Contains(s, "شتاب") || strings.Contains(c, "اهرمی") ||
		strings.Contains(b, "اهرمی") {
		return AssetLeveragedFund
	}

	// Gold Funds check (طلا، عیار، کهربا، زر، زرفام، گوهر، تابش، ...)
	if strings.Contains(s, "طلا") || strings.Contains(s, "عیار") || strings.Contains(s, "کهربا") ||
		strings.Contains(s, "زر") || strings.Contains(c, "طلای") || strings.Contains(b, "طلا") {
		return AssetGoldFund
	}

	// Market Paye boards check
	if strings.Contains(b, "زرد") {
		return AssetPayeYellow
	}
	if strings.Contains(b, "نارنجی") {
		return AssetPayeOrange
	}
	if strings.Contains(b, "قرمز") {
		return AssetPayeRed
	}

	// Uncapped Auction opening (after assembly or disclosure A)
	if detectedLimit > 16.0 {
		return AssetUncappedAuction
	}

	return AssetOrdinaryStock
}

// ResolveNextTradingSession calculates the next active TSE trading session (Saturday to Wednesday).
// Skips Thursday (پنج‌شنبه), Friday (جمعه), and recognized national capital market holidays.
func ResolveNextTradingSession(t time.Time) (nextSession time.Time, gapDays int, isWeekendRisk bool) {
	loc := normalizer.IranStandardLocation
	current := t.In(loc)

	// Step forward day by day until finding an active trading day (Saturday to Wednesday, not a holiday)
	candidate := current.AddDate(0, 0, 1)
	gapDays = 1

	for {
		weekday := candidate.Weekday()

		// Thursday (time.Thursday) or Friday (time.Friday) are weekend days in Iran
		isWeekend := (weekday == time.Thursday || weekday == time.Friday)
		isHoliday := isTSEHoliday(candidate)

		if !isWeekend && !isHoliday {
			break
		}

		candidate = candidate.AddDate(0, 0, 1)
		gapDays++
	}

	// If evaluating on Wednesday (Day 3 in Iranian week), gapDays is at least 3
	if current.Weekday() == time.Wednesday {
		isWeekendRisk = true
	}

	return candidate, gapDays, isWeekendRisk
}

// isTSEHoliday checks static list of Iranian capital market bank/exchange holidays.
// Format: Gregorian MM-DD or specific solar dates.
func isTSEHoliday(t time.Time) bool {
	jy, jm, jd := normalizer.GregorianToJalali(t)

	// Fixed solar national holidays:
	// نوروز: ۰۱/۰۱ تا ۰۱/۰۴
	if jm == 1 && jd >= 1 && jd <= 4 {
		return true
	}
	// ۱۲ و ۱۳ فروردین
	if jm == 1 && (jd == 12 || jd == 13) {
		return true
	}
	// ۱۴ و ۱۵ خرداد
	if jm == 3 && (jd == 14 || jd == 15) {
		return true
	}
	// ۲۲ بهمن
	if jm == 11 && jd == 22 {
		return true
	}
	// ۲۹ اسفند (ملی شدن صنعت نفت)
	if jm == 12 && jd == 29 {
		return true
	}

	_ = jy
	return false
}

func formatShamsiDate(t time.Time) string {
	jy, jm, jd := normalizer.GregorianToJalali(t)
	return fmt.Sprintf("%04d/%02d/%02d", jy, jm, jd)
}
