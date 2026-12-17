package llm

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// AdvisoryPattern defines regex patterns for detecting buy/sell signals, price targets, or financial advice.
type AdvisoryPattern struct {
	Pattern     *regexp.Regexp
	Replacement string
	Warning     string
}

var prohibitedPatterns = []AdvisoryPattern{
	{
		Pattern:     regexp.MustCompile(`(?i)(بخرید|سیگنال\s*خرید|خرید\s*توصیه\s*می‌شود|فرصت\s*(طلایی|عالی)\s*خرید|خرید\s*(را\s*)?پیشنهاد|خرید\s*مناسب\s*است)`),
		Replacement: "[پالایش عبارت ورود]",
		Warning:     "سیگنال یا توصیه به خرید سهام بر اساس قوانین سلب مسئولیت حقوقی پالایش گردید.",
	},
	{
		Pattern:     regexp.MustCompile(`(?i)(بفروشید|سیگنال\s*فروش|فروش\s*توصیه\s*می‌شود|باید\s*فروخت|فروش\s*(را\s*)?پیشنهاد)`),
		Replacement: "[پالایش عبارت خروج]",
		Warning:     "سیگنال یا توصیه به فروش سهام بر اساس قوانین سلب مسئولیت حقوقی پالایش گردید.",
	},
	{
		Pattern:     regexp.MustCompile(`(?i)(هدف\s*قیمتی|تارگت\s*قیمتی|قیمت\s*خواهد\s*رسید\s*به)`),
		Replacement: "[پالایش پیش‌بینی عددی]",
		Warning:     "پیش‌بینی یا ادعای تارگت/هدف قیمتی پالایش گردید؛ محاسبات صرفاً آماری و گذشته‌نگر هستند.",
	},
	{
		Pattern:     regexp.MustCompile(`(?i)(توصیه\s*سرمایه‌گذاری|پیشنهاد\s*(مالی|معاملاتی))`),
		Replacement: "[پالایش مشاوره]",
		Warning:     "عبارت مشاوره یا توصیه سرمایه‌گذاری از متن پالایش شد.",
	},
	{
		Pattern:     regexp.MustCompile(`(?i)\b(strong\s*buy|strong\s*sell|buy\s*signal|sell\s*signal|price\s*target|investment\s*advice)\b`),
		Replacement: "[redacted advisory]",
		Warning:     "Unapproved trading signals or price targets were sanitized according to statutory compliance.",
	},
}

// SanitizeAdvisoryPhrases neutralizes all investment advice, price targets, and trading signals from text.
func SanitizeAdvisoryPhrases(text string) (string, []string) {
	sanitized := text
	var warnings []string
	seenWarnings := make(map[string]bool)

	for _, p := range prohibitedPatterns {
		if p.Pattern.MatchString(sanitized) {
			sanitized = p.Pattern.ReplaceAllString(sanitized, p.Replacement)
			if !seenWarnings[p.Warning] {
				warnings = append(warnings, p.Warning)
				seenWarnings[p.Warning] = true
			}
		}
	}

	return sanitized, warnings
}

// FactualMismatch records a number in the LLM text that has no match in the verified data table.
type FactualMismatch struct {
	Number   float64 `json:"number"`
	Context  string  `json:"context"`
	Message  string  `json:"message"`
}

var numberRegex = regexp.MustCompile(`[-+]?[۰-۹0-9]+([.,/][۰-۹0-9]+)?`)

// VerifyFactualAlignment compares numbers mentioned in text with verified allowed numbers in data context.
func VerifyFactualAlignment(text string, allowedNumbers []float64, relativeTolerance float64) []FactualMismatch {
	if len(allowedNumbers) == 0 {
		return nil
	}
	if relativeTolerance <= 0 {
		relativeTolerance = 0.02 // 2% relative tolerance
	}

	// Normalize Persian digits to standard ASCII (1-to-1 rune correspondence with text)
	normalizedText := convertPersianDigits(text)
	textRunes := []rune(text)
	matches := numberRegex.FindAllStringIndex(normalizedText, -1)
	var mismatches []FactualMismatch
	seenNumbers := make(map[float64]bool)

	for _, loc := range matches {
		rawStr := strings.TrimSpace(normalizedText[loc[0]:loc[1]])
		rawStr = strings.ReplaceAll(rawStr, "/", ".")
		rawStr = strings.ReplaceAll(rawStr, ",", "")

		num, err := strconv.ParseFloat(rawStr, 64)
		if err != nil {
			continue
		}

		// Skip common calendar years and trivial small numbers (0, 1, 2)
		if isCommonNonMetricNumber(num) {
			continue
		}

		if seenNumbers[num] {
			continue
		}
		seenNumbers[num] = true

		// Check if num matches any allowed number
		matched := false
		for _, allowed := range allowedNumbers {
			if math.Abs(num-allowed) < 1e-4 {
				matched = true
				break
			}
			// Relative tolerance check for larger numbers
			denom := math.Max(math.Abs(allowed), 1.0)
			if math.Abs(num-allowed)/denom <= relativeTolerance {
				matched = true
				break
			}
		}

		if !matched {
			// Map byte offsets from normalizedText to rune offsets in original text
			runeStart := utf8.RuneCountInString(normalizedText[:loc[0]])
			runeEnd := utf8.RuneCountInString(normalizedText[:loc[1]])
			ctxStart := runeStart - 25
			if ctxStart < 0 {
				ctxStart = 0
			}
			ctxEnd := runeEnd + 25
			if ctxEnd > len(textRunes) {
				ctxEnd = len(textRunes)
			}
			snippet := strings.TrimSpace(string(textRunes[ctxStart:ctxEnd]))

			mismatches = append(mismatches, FactualMismatch{
				Number:  num,
				Context: snippet,
				Message: fmt.Sprintf("عدد «%v» ذکر شده در متن با داده‌های جدول ورودی همخوانی ندارد (احتمال عدم تطابق یا توهم)", num),
			})
		}
	}

	return mismatches
}

func convertPersianDigits(s string) string {
	persian := []rune("۰۱۲۳۴۵۶۷۸۹")
	latin := []rune("0123456789")
	mapping := make(map[rune]rune)
	for i := range persian {
		mapping[persian[i]] = latin[i]
	}

	var sb strings.Builder
	for _, r := range s {
		if l, ok := mapping[r]; ok {
			sb.WriteRune(l)
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func isCommonNonMetricNumber(num float64) bool {
	// Skip 0, 1, 2, 3, 4, 5, 10, 100 (basic counts / rankings)
	if num == 0 || num == 1 || num == 2 || num == 3 || num == 4 || num == 5 || num == 10 || num == 100 {
		return true
	}
	// Skip Solar Hijri / Gregorian years
	intVal := int64(num)
	if (intVal >= 1380 && intVal <= 1420) || (intVal >= 2000 && intVal <= 2040) {
		return true
	}
	return false
}
