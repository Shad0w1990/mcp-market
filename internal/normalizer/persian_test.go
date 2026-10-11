package normalizer

import (
	"testing"
)

func TestNormalizePersian(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"كگل", "کگل"},
		{"پتروشيمي", "پتروشیمی"},
		{"فـــولاد", "فولاد"},
		{"صندوق سرمایه‌گذاری", "صندوق سرمایه گذاری"},
		{"شرکت ۱۲۳", "شرکت 123"},
		{"شماره ٤٥٦", "شماره 456"},
		{"  ملی   مس  ", "ملی مس"},
		{"سَلَام", "سلام"},
		{"", ""},
	}

	for _, tt := range tests {
		got := NormalizePersian(tt.input)
		if got != tt.expected {
			t.Errorf("NormalizePersian(%q) = %q; expected %q", tt.input, got, tt.expected)
		}
	}
}

func TestToArabicVariant(t *testing.T) {
	input := "کگل و فولاد و شستا"
	expected := "كگل و فولاد و شستا"
	got := ToArabicVariant(input)
	if got != expected {
		t.Errorf("ToArabicVariant(%q) = %q; expected %q", input, got, expected)
	}
}

func TestCleanDigits(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"۱۲,۳۴۵", "12345"},
		{"٤٥،٦٧٨", "45678"},
		{"-۱,۲۵۰.۵", "-1250.5"},
		{"", ""},
	}

	for _, tt := range tests {
		got := CleanDigits(tt.input)
		if got != tt.expected {
			t.Errorf("CleanDigits(%q) = %q; expected %q", tt.input, got, tt.expected)
		}
	}
}

func TestParseFloatSafe(t *testing.T) {
	val, ok := ParseFloatSafe("۱۲,۵۰۰.۷۵")
	if !ok || val != 12500.75 {
		t.Errorf("expected 12500.75, got %v (ok=%v)", val, ok)
	}

	val, ok = ParseFloatSafe("invalid")
	if ok || val != 0.0 {
		t.Errorf("expected false, 0.0 for invalid string, got %v (ok=%v)", val, ok)
	}
}

func TestParseIntSafe(t *testing.T) {
	val, ok := ParseIntSafe("۴,۵۰۰,۰۰۰")
	if !ok || val != 4500000 {
		t.Errorf("expected 4500000, got %v (ok=%v)", val, ok)
	}

	val, ok = ParseIntSafe("۴۵۰۰.۰")
	if !ok || val != 4500 {
		t.Errorf("expected 4500, got %v (ok=%v)", val, ok)
	}
}
