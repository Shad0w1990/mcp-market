package normalizer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// JalaliToGregorian converts a Jalali (Shamsi) year, month, and day into Gregorian year, month, day.
// Returns ok=false if month is not in 1..12 or day is not in 1..31.
func JalaliToGregorian(jy, jm, jd int) (gy, gm, gd int, ok bool) {
	if jm < 1 || jm > 12 || jd < 1 || jd > 31 {
		return 0, 0, 0, false
	}
	if jm > 6 && jd == 31 {
		return 0, 0, 0, false
	}

	jy += 1595
	days := -355668 + (365 * jy) + ((jy / 33) * 8) + (((jy % 33) + 3) / 4) + jd
	if jm < 7 {
		days += (jm - 1) * 31
	} else {
		days += ((jm - 7) * 30) + 186
	}

	gy = 400 * (days / 146097)
	days %= 146097
	if days > 36524 {
		days--
		gy += 100 * (days / 36524)
		days %= 36524
		if days >= 365 {
			days++
		}
	}

	gy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		gy += (days - 1) / 365
		days = (days - 1) % 365
	}

	gd = days + 1

	isLeap := ((gy%4 == 0 && gy%100 != 0) || (gy%400 == 0))
	salA := [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if isLeap {
		salA[2] = 29
	}

	gm = 1
	for gm <= 12 && gd > salA[gm] {
		gd -= salA[gm]
		gm++
	}

	return gy, gm, gd, true
}

// GregorianToJalali converts a Gregorian time.Time into Jalali year, month, day.
func GregorianToJalali(t time.Time) (jy, jm, jd int) {
	gy := t.Year()
	gm := int(t.Month())
	gd := t.Day()

	g_d_m := [13]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334, 365}
	var gy2 int
	if gm > 2 {
		gy2 = gy
	} else {
		gy2 = gy - 1
	}
	days := 355666 + (365 * gy) + ((gy2 + 3) / 4) - ((gy2 + 99) / 100) + ((gy2 + 399) / 400) + gd + g_d_m[gm-1]
	jy = -1595 + (33 * (days / 12053))
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	if days < 186 {
		jm = 1 + (days / 31)
		jd = 1 + (days % 31)
	} else {
		jm = 7 + ((days - 186) / 30)
		jd = 1 + ((days - 186) % 30)
	}
	return jy, jm, jd
}

// IranStandardLocation represents Iran Standard Time (IRST, UTC+03:30).
// Codal and Iranian financial systems operate natively in Asia/Tehran local time.
// Since 1402 (March 2023), Iran officially abolished daylight saving time.
var IranStandardLocation = time.FixedZone("Asia/Tehran", 12600)

// ConvertShamsiToGregorian converts a Shamsi date string (e.g. "۱۴۰۳/۰۶/۳۱" or "1403/07/28 14:35:10")
// to an ISO-8601 formatted Gregorian date string (e.g. "2024-09-21" or "2024-10-19T14:35:10+03:30").
// Returns empty string and false if the input is not a valid Shamsi date.
func ConvertShamsiToGregorian(shamsiStr string) (string, bool) {
	trimmed := strings.TrimSpace(shamsiStr)
	if trimmed == "" {
		return "", false
	}

	cleaned := NormalizeDigits(trimmed)
	parts := strings.Fields(cleaned)
	if len(parts) == 0 {
		return "", false
	}

	datePart := parts[0]
	timePart := ""
	if len(parts) > 1 {
		timePart = parts[1]
	}

	var dateTokens []string
	if strings.Contains(datePart, "/") {
		dateTokens = strings.Split(datePart, "/")
	} else if strings.Contains(datePart, "-") {
		dateTokens = strings.Split(datePart, "-")
	} else {
		return "", false
	}

	if len(dateTokens) != 3 {
		return "", false
	}

	jy, err1 := strconv.Atoi(dateTokens[0])
	jm, err2 := strconv.Atoi(dateTokens[1])
	jd, err3 := strconv.Atoi(dateTokens[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return "", false
	}

	gy, gm, gd, ok := JalaliToGregorian(jy, jm, jd)
	if !ok {
		return "", false
	}

	if timePart != "" {
		// Format time cleanly (HH:MM:SS)
		tTokens := strings.Split(timePart, ":")
		hour, min, sec := 0, 0, 0
		if len(tTokens) >= 1 {
			hour, _ = strconv.Atoi(tTokens[0])
		}
		if len(tTokens) >= 2 {
			min, _ = strconv.Atoi(tTokens[1])
		}
		if len(tTokens) >= 3 {
			sec, _ = strconv.Atoi(tTokens[2])
		}
		return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d+03:30", gy, gm, gd, hour, min, sec), true
	}

	return fmt.Sprintf("%04d-%02d-%02d", gy, gm, gd), true
}

// ParseJalaliDateTime parses raw Shamsi date/datetime and returns normalized Shamsi string and parsed Iran-localized time.
func ParseJalaliDateTime(raw string) (shamsiNorm string, greg time.Time, err error) {
	cleaned := NormalizeDigits(strings.TrimSpace(raw))
	if cleaned == "" {
		return "", time.Time{}, errors.New("empty date string")
	}

	parts := strings.Fields(cleaned)
	datePart := parts[0]
	timePart := "00:00:00"
	if len(parts) > 1 {
		timePart = parts[1]
	}

	var dateTokens []string
	if strings.Contains(datePart, "/") {
		dateTokens = strings.Split(datePart, "/")
	} else if strings.Contains(datePart, "-") {
		dateTokens = strings.Split(datePart, "-")
	} else {
		return "", time.Time{}, fmt.Errorf("unrecognized date format: %s", raw)
	}

	if len(dateTokens) != 3 {
		return "", time.Time{}, fmt.Errorf("invalid date tokens count: %s", raw)
	}

	jy, err1 := strconv.Atoi(dateTokens[0])
	jm, err2 := strconv.Atoi(dateTokens[1])
	jd, err3 := strconv.Atoi(dateTokens[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return "", time.Time{}, fmt.Errorf("invalid date numbers: %s", raw)
	}

	gy, gm, gd, ok := JalaliToGregorian(jy, jm, jd)
	if !ok {
		return "", time.Time{}, fmt.Errorf("invalid Jalali date values: %d/%d/%d", jy, jm, jd)
	}

	// Format timePart nicely if it lacks seconds
	tTokens := strings.Split(timePart, ":")
	hour, min, sec := 0, 0, 0
	if len(tTokens) >= 1 {
		hour, _ = strconv.Atoi(tTokens[0])
	}
	if len(tTokens) >= 2 {
		min, _ = strconv.Atoi(tTokens[1])
	}
	if len(tTokens) >= 3 {
		sec, _ = strconv.Atoi(tTokens[2])
	}
	normTime := fmt.Sprintf("%02d:%02d:%02d", hour, min, sec)

	shamsiNorm = fmt.Sprintf("%04d/%02d/%02d %s", jy, jm, jd, normTime)
	greg = time.Date(gy, time.Month(gm), gd, hour, min, sec, 0, IranStandardLocation)
	return shamsiNorm, greg, nil
}

// ValidateShamsiDate validates and standardizes a Shamsi date query parameter (YYYY/MM/DD).
// Returns standardized "YYYY/MM/DD" or empty string if input is empty.
func ValidateShamsiDate(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}
	cleaned := NormalizeDigits(trimmed)
	var tokens []string
	if strings.Contains(cleaned, "/") {
		tokens = strings.Split(cleaned, "/")
	} else if strings.Contains(cleaned, "-") {
		tokens = strings.Split(cleaned, "-")
	} else {
		return "", fmt.Errorf("invalid Shamsi date format (expected YYYY/MM/DD): %s", input)
	}

	if len(tokens) != 3 {
		return "", fmt.Errorf("invalid Shamsi date format (expected YYYY/MM/DD): %s", input)
	}

	jy, err1 := strconv.Atoi(tokens[0])
	jm, err2 := strconv.Atoi(tokens[1])
	jd, err3 := strconv.Atoi(tokens[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return "", fmt.Errorf("invalid date digits: %s", input)
	}

	if jy < 1300 || jy > 1500 {
		return "", fmt.Errorf("year out of range (1300-1500): %d", jy)
	}
	if jm < 1 || jm > 12 {
		return "", fmt.Errorf("month out of range (1-12): %d", jm)
	}
	if jd < 1 || jd > 31 {
		return "", fmt.Errorf("day out of range (1-31): %d", jd)
	}
	if jm > 6 && jd == 31 {
		return "", fmt.Errorf("month %d has at most 30 days", jm)
	}

	return fmt.Sprintf("%04d/%02d/%02d", jy, jm, jd), nil
}

// FormatDateSafe checks if input is ISO or Shamsi, and returns both original and converted if possible.
func FormatDateSafe(rawDate string) (orig string, iso string) {
	orig = strings.TrimSpace(rawDate)
	if orig == "" {
		return "", ""
	}
	if isoStr, ok := ConvertShamsiToGregorian(orig); ok {
		return orig, isoStr
	}
	// If already in ISO-like YYYY-MM-DD
	if _, err := time.Parse("2006-01-02", orig); err == nil {
		return orig, orig
	}
	return orig, ""
}
