package golden

import (
	"fmt"
	"math"

	"mcp-market/internal/analysis/technical"
)

// CandlestickPattern categorizes verified price action single and multi-candle formations.
type CandlestickPattern string

const (
	PatternHammerPinBar      CandlestickPattern = "HAMMER_PIN_BAR"       // چکش / پین‌بار صعودی با سایه پایینی بلند و رد قیمت‌های پایین
	PatternBullishEngulfing  CandlestickPattern = "BULLISH_ENGULFING"    // کندل پوشاننده صعودی
	PatternStoppingVolume    CandlestickPattern = "STOPPING_VOLUME"      // حجم متوقف‌کننده و جذب عرضه در کف (Wyckoff/VSA)
	PatternMorningStar       CandlestickPattern = "MORNING_STAR"         // ستاره صبحگاهی سه کندلی
	PatternShootingStar      CandlestickPattern = "SHOOTING_STAR"        // پین‌بار نزولی با سایه بالایی بلند در سقف
	PatternNeutralIndecision CandlestickPattern = "DOJI_INDECISION"      // دوجی و بلاتکلیفی معامله‌گران
	PatternStandardCandle    CandlestickPattern = "STANDARD_CANDLE"      // کندل استاندارد بدون الگوی خاص
)

// MarketStructureState categorizes SMC (Smart Money Concepts) market structure shifts.
type MarketStructureState string

const (
	StructureBullishCHoCH MarketStructureState = "BULLISH_CHOCH" // تغییر ماهیت روند از نزولی به صعودی (شکست آخرین سقف ماژور)
	StructureBullishBOS   MarketStructureState = "BULLISH_BOS"   // شکست ساختار صعودی در جهت تداوم روند
	StructureBearishBOS   MarketStructureState = "BEARISH_BOS"   // شکست ساختار نزولی و تشکیل کف جدید
	StructureConsolidation MarketStructureState = "CONSOLIDATION" // فشردگی و تراکم در محدوده رنج
)

// PriceActionMetrics encapsulates quantitative candlestick anatomy, patterns, and market structure.
type PriceActionMetrics struct {
	Symbol             string               `json:"symbol"`
	PrimaryPattern     CandlestickPattern   `json:"primary_pattern"`
	MarketStructure    MarketStructureState `json:"market_structure"`
	BodyRatioPct       float64              `json:"body_ratio_pct"`        // نسبت طول بدنه به کل دامنه کندل (۰ تا ۱۰۰٪)
	LowerWickRatioPct  float64              `json:"lower_wick_ratio_pct"`  // نسبت سایه پایینی به کل دامنه (نشانه تقاضای کف)
	UpperWickRatioPct  float64              `json:"upper_wick_ratio_pct"`  // نسبت سایه بالایی به کل دامنه (نشانه عرضه سقف)
	IsBullishRejection bool                 `json:"is_bullish_rejection"`  // ریجکت صعودی قیمت از کف (پین‌بار یا چکش)
	IsBearishRejection bool                 `json:"is_bearish_rejection"`  // ریجکت نزولی از سقف (Shooting Star)
	IsStoppingVolume   bool                 `json:"is_stopping_volume"`    // جذب حجم در کف بر مبنای VSA
	HasBullishFVG      bool                 `json:"has_bullish_fvg"`       // وجود خلاء نقدینگی و گپ ارزش منصفانه صعودی
	FVGSizePct         float64              `json:"fvg_size_pct"`          // اندازه گپ نقدینگی به درصد
	PriceActionScore   float64              `json:"price_action_score"`    // امتیاز ترکیبی پرایس اکشن (0.0 تا 1.0)
	PriceActionSignals []string             `json:"price_action_signals"`
}

// EvaluatePriceAction analyzes single-bar anatomy, multi-bar structure, and VSA absorption.
func EvaluatePriceAction(sym GoldenSymbolInput) PriceActionMetrics {
	// 1. Establish OHLC for current day
	open := sym.OpenPrice
	if open <= 0 {
		open = sym.YesterdayPrice
	}
	if open <= 0 {
		open = sym.LastPrice
	}

	high := sym.HighPrice
	if high <= 0 {
		high = math.Max(open, math.Max(sym.LastPrice, sym.ClosePrice))
		if sym.Queue.PermittedMaxPrice > 0 && high > sym.Queue.PermittedMaxPrice {
			high = sym.Queue.PermittedMaxPrice
		}
	}

	low := sym.LowPrice
	if low <= 0 {
		low = math.Min(open, math.Min(sym.LastPrice, sym.ClosePrice))
		if sym.Queue.PermittedMinPrice > 0 && low < sym.Queue.PermittedMinPrice {
			low = sym.Queue.PermittedMinPrice
		}
	}

	closePrice := sym.LastPrice
	if closePrice <= 0 {
		closePrice = sym.ClosePrice
	}

	candleRange := high - low
	if candleRange <= 0 {
		candleRange = 1.0
	}

	body := math.Abs(closePrice - open)
	upperWick := high - math.Max(open, closePrice)
	lowerWick := math.Min(open, closePrice) - low

	if upperWick < 0 {
		upperWick = 0
	}
	if lowerWick < 0 {
		lowerWick = 0
	}

	bodyRatio := math.Round((body/candleRange)*1000) / 10
	upperWickRatio := math.Round((upperWick/candleRange)*1000) / 10
	lowerWickRatio := math.Round((lowerWick/candleRange)*1000) / 10

	pattern := PatternStandardCandle
	isBullishRejection := false
	isBearishRejection := false
	isStoppingVol := false
	signals := make([]string, 0, 4)

	// 2. Single-bar Candlestick Anatomy
	// Hammer / Bullish Pin Bar: Lower wick >= 45% of range, upper wick <= 20%
	if lowerWickRatio >= 45.0 && upperWickRatio <= 20.0 {
		pattern = PatternHammerPinBar
		isBullishRejection = true
		signals = append(signals, fmt.Sprintf("پین‌بار و چکش صعودی با سایه پایینی %.1f٪ (ریجکت پرقدرت از کف)", lowerWickRatio))
	} else if upperWickRatio >= 45.0 && lowerWickRatio <= 20.0 && closePrice < open {
		pattern = PatternShootingStar
		isBearishRejection = true
		signals = append(signals, fmt.Sprintf("پین‌بار نزولی و ستاره ثاقب با سایه بالایی %.1f٪ (ریجکت از سقف)", upperWickRatio))
	} else if bodyRatio <= 10.0 {
		pattern = PatternNeutralIndecision
		signals = append(signals, "کندل دوجی و بلاتکلیفی کامل معامله‌گران در قیمت جاری")
	}

	// 3. Volume Spread Analysis (VSA) Stopping Volume
	// High volume at bottom + narrow spread or long lower wick + close in upper half
	if sym.VolumeRatio >= 1.30 && (lowerWickRatio >= 35.0 || closePrice >= open) {
		isStoppingVol = true
		if pattern == PatternStandardCandle {
			pattern = PatternStoppingVolume
		}
		signals = append(signals, fmt.Sprintf("جذب حجم در کف (Stopping Volume) با حجم %.1f برابر میانگین", sym.VolumeRatio))
	}

	// 4. Multi-bar Candlestick & Market Structure Analysis
	structure := StructureConsolidation
	hasFVG := false
	fvgSize := 0.0

	candles := sym.RecentCandles
	if len(candles) >= 3 {
		n := len(candles)
		curr := candles[n-1]
		prev := candles[n-2]

		// Bullish Engulfing
		if prev.Close < prev.Open && curr.Close > curr.Open {
			if curr.Open <= prev.Close && curr.Close >= prev.Open {
				pattern = PatternBullishEngulfing
				isBullishRejection = true
				signals = append(signals, "الگوی پوشاننده صعودی (Bullish Engulfing) با بلعیدن بدنه کندل نزولی قبل")
			}
		}

		// Fair Value Gap (Bullish FVG): Low(curr) > High(candles[n-3])
		if len(candles) >= 3 {
			cFirst := candles[n-3]
			if curr.Low > cFirst.High {
				hasFVG = true
				fvgSize = ((curr.Low - cFirst.High) / cFirst.High) * 100.0
				fvgSize = math.Round(fvgSize*100) / 100
				signals = append(signals, fmt.Sprintf("خلاء نقدینگی و گپ ارزش منصفانه صعودی (FVG: +%.2f٪)", fvgSize))
			}
		}

		// Market Structure (CHoCH / BOS)
		// Detect Swing Highs and Swing Lows over available window
		structure = detectMarketStructure(candles)
		if structure == StructureBullishCHoCH {
			signals = append(signals, "شکست سقف ماژور و تغییر ماهیت روند به صعودی (Bullish CHoCH)")
		} else if structure == StructureBullishBOS {
			signals = append(signals, "شکست ساختار صعودی و تایید ادامه روند (Bullish BOS)")
		}
	} else {
		// Single-bar fallback for market structure
		if isBullishRejection && sym.ClosePrice > sym.YesterdayPrice {
			structure = StructureBullishCHoCH
		}
	}

	// 5. Composite Price Action Score (0.0 to 1.0)
	score := 0.50
	if isBullishRejection {
		score += 0.25
	}
	if isStoppingVol {
		score += 0.15
	}
	if pattern == PatternBullishEngulfing {
		score += 0.20
	}
	if structure == StructureBullishCHoCH {
		score += 0.15
	} else if structure == StructureBullishBOS {
		score += 0.10
	}
	if hasFVG {
		score += 0.10
	}
	if isBearishRejection {
		score -= 0.35
	}

	score = math.Round(math.Max(0.05, math.Min(0.98, score))*100) / 100

	return PriceActionMetrics{
		Symbol:             sym.Symbol,
		PrimaryPattern:     pattern,
		MarketStructure:    structure,
		BodyRatioPct:       bodyRatio,
		LowerWickRatioPct:  lowerWickRatio,
		UpperWickRatioPct:  upperWickRatio,
		IsBullishRejection: isBullishRejection,
		IsBearishRejection: isBearishRejection,
		IsStoppingVolume:   isStoppingVol,
		HasBullishFVG:      hasFVG,
		FVGSizePct:         fvgSize,
		PriceActionScore:   score,
		PriceActionSignals: signals,
	}
}

// detectMarketStructure identifies pivot swing highs and checks for Bullish CHoCH / BOS.
func detectMarketStructure(candles []technical.Candle) MarketStructureState {
	if len(candles) < 4 {
		return StructureConsolidation
	}

	n := len(candles)
	lastClose := candles[n-1].Close

	// Find the most prominent swing high in the prior candles (excluding the last one)
	swingHigh := 0.0
	for i := 0; i < n-1; i++ {
		h := candles[i].High
		if h > swingHigh {
			swingHigh = h
		}
	}

	if swingHigh > 0 && lastClose > swingHigh {
		return StructureBullishCHoCH
	}

	// Check if higher highs and higher lows
	if candles[n-1].High > candles[n-2].High && candles[n-1].Low > candles[n-2].Low {
		return StructureBullishBOS
	} else if candles[n-1].Low < candles[n-2].Low && candles[n-1].High < candles[n-2].High {
		return StructureBearishBOS
	}

	return StructureConsolidation
}
