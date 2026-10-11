package normalizer

import (
	"strconv"
	"strings"
	"unicode"
)

// NormalizePersian normalizes Persian and Arabic text:
// - Converts Arabic Yeh (ي, ى) to Persian Yeh (ی)
// - Converts Arabic Kaf (ك) to Persian Kaf (ک)
// - Converts Arabic Teh Marbuta (ة) to Heh (ه)
// - Converts Persian (۰-۹) and Arabic (٠-٩) digits to standard ASCII digits (0-9)
// - Strips Tatweel (ـ) and Arabic diacritics (harakat)
// - Normalizes Zero-Width Non-Joiner (ZWNJ \u200C) and collapses multiple spaces
func NormalizePersian(s string) string {
	if s == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(s))

	for _, r := range s {
		switch r {
		// Letters
		case '\u0643': // Arabic Kaf ك
			b.WriteRune('\u06A9') // Persian Kaf ک
		case '\u064A', '\u0649': // Arabic Yeh ي, ى
			b.WriteRune('\u06CC') // Persian Yeh ی
		case '\u0629': // Teh Marbuta ة
			b.WriteRune('\u0647') // Heh ه
		case '\u0640': // Tatweel ـ (skip)
			continue
		case '\u200C': // ZWNJ -> space
			b.WriteRune(' ')

		// Persian digits ۰-۹
		case '\u06F0':
			b.WriteRune('0')
		case '\u06F1':
			b.WriteRune('1')
		case '\u06F2':
			b.WriteRune('2')
		case '\u06F3':
			b.WriteRune('3')
		case '\u06F4':
			b.WriteRune('4')
		case '\u06F5':
			b.WriteRune('5')
		case '\u06F6':
			b.WriteRune('6')
		case '\u06F7':
			b.WriteRune('7')
		case '\u06F8':
			b.WriteRune('8')
		case '\u06F9':
			b.WriteRune('9')

		// Arabic digits ٠-٩
		case '\u0660':
			b.WriteRune('0')
		case '\u0661':
			b.WriteRune('1')
		case '\u0662':
			b.WriteRune('2')
		case '\u0663':
			b.WriteRune('3')
		case '\u0664':
			b.WriteRune('4')
		case '\u0665':
			b.WriteRune('5')
		case '\u0666':
			b.WriteRune('6')
		case '\u0667':
			b.WriteRune('7')
		case '\u0668':
			b.WriteRune('8')
		case '\u0669':
			b.WriteRune('9')

		default:
			// Skip diacritics (\u064B to \u0655)
			if r >= '\u064B' && r <= '\u0655' {
				continue
			}
			b.WriteRune(r)
		}
	}

	// Collapse multiple spaces and trim
	fields := strings.Fields(b.String())
	return strings.Join(fields, " ")
}

// ToArabicVariant converts Persian kaf and yeh to Arabic equivalents.
// TSETMC internal symbol database occasionally stores symbols with Arabic codepoints (e.g. كگل).
func ToArabicVariant(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u06A9': // Persian Kaf ک -> Arabic Kaf ك
			b.WriteRune('\u0643')
		case '\u06CC': // Persian Yeh ی -> Arabic Yeh ي
			b.WriteRune('\u064A')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeDigits converts Persian (۰-۹) and Arabic (٠-٩) digits to ASCII digits (0-9)
// without stripping any other characters (like '/', '-', ':', spaces, or letters).
func NormalizeDigits(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= '\u06F0' && r <= '\u06F9': // Persian ۰-۹
			b.WriteByte(byte('0' + (r - '\u06F0')))
		case r >= '\u0660' && r <= '\u0669': // Arabic ٠-٩
			b.WriteByte(byte('0' + (r - '\u0660')))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CleanDigits replaces Persian and Arabic digits with ASCII 0-9 and strips separators.
func CleanDigits(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= '\u06F0' && r <= '\u06F9': // Persian
			b.WriteByte(byte('0' + (r - '\u06F0')))
		case r >= '\u0660' && r <= '\u0669': // Arabic
			b.WriteByte(byte('0' + (r - '\u0660')))
		case r == ',' || r == '،': // Skip digit separators
			continue
		case unicode.IsDigit(r) || r == '-' || r == '.' || r == '+':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ParseFloatSafe parses a number string that may contain Persian/Arabic digits, commas, or whitespace.
// Returns 0.0 and false if string is empty or invalid.
func ParseFloatSafe(s string) (float64, bool) {
	cleaned := CleanDigits(strings.TrimSpace(s))
	if cleaned == "" {
		return 0.0, false
	}
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0.0, false
	}
	return val, true
}

// ParseIntSafe parses an integer string that may contain Persian/Arabic digits or commas.
// Returns 0 and false if string is empty or invalid.
func ParseIntSafe(s string) (int64, bool) {
	cleaned := CleanDigits(strings.TrimSpace(s))
	if cleaned == "" {
		return 0, false
	}
	// In case float string was provided (e.g. 1000.0)
	if strings.Contains(cleaned, ".") {
		f, ok := ParseFloatSafe(cleaned)
		if !ok {
			return 0, false
		}
		return int64(f), true
	}
	val, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0, false
	}
	return val, true
}
