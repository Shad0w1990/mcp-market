package normalizer

import (
	"testing"
	"time"
)

func TestJalaliToGregorian(t *testing.T) {
	tests := []struct {
		name       string
		jy, jm, jd int
		wantYear   int
		wantMonth  int
		wantDay    int
		wantOk     bool
	}{
		{"Nowruz 1403", 1403, 1, 1, 2024, 3, 20, true},
		{"Mid-year 1403", 1403, 6, 31, 2024, 9, 21, true},
		{"End-year 1403 (leap)", 1403, 12, 30, 2025, 3, 20, true},
		{"Start 1404", 1404, 1, 1, 2025, 3, 21, true},
		{"Historic 1390", 1390, 1, 1, 2011, 3, 21, true},
		{"Invalid Month", 1403, 13, 1, 0, 0, 0, false},
		{"Invalid Day", 1403, 7, 31, 0, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gy, gm, gd, ok := JalaliToGregorian(tt.jy, tt.jm, tt.jd)
			if ok != tt.wantOk {
				t.Fatalf("JalaliToGregorian(%d, %d, %d) ok = %v, want %v", tt.jy, tt.jm, tt.jd, ok, tt.wantOk)
			}
			if ok {
				if gy != tt.wantYear || gm != tt.wantMonth || gd != tt.wantDay {
					t.Errorf("JalaliToGregorian(%d, %d, %d) = %04d-%02d-%02d, want %04d-%02d-%02d",
						tt.jy, tt.jm, tt.jd, gy, gm, gd, tt.wantYear, tt.wantMonth, tt.wantDay)
				}
			}
		})
	}
}

func TestGregorianToJalali(t *testing.T) {
	tests := []struct {
		name   string
		t      time.Time
		wantJY int
		wantJM int
		wantJD int
	}{
		{"2024-03-21", time.Date(2024, 3, 21, 0, 0, 0, 0, time.UTC), 1403, 1, 1},
		{"2024-09-22", time.Date(2024, 9, 22, 0, 0, 0, 0, time.UTC), 1403, 6, 31},
		{"2025-03-20", time.Date(2025, 3, 20, 0, 0, 0, 0, time.UTC), 1403, 12, 30},
		{"2025-03-21", time.Date(2025, 3, 21, 0, 0, 0, 0, time.UTC), 1404, 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jy, jm, jd := GregorianToJalali(tt.t)
			if jy != tt.wantJY || jm != tt.wantJM || jd != tt.wantJD {
				t.Errorf("GregorianToJalali(%v) = %d/%d/%d, want %d/%d/%d",
					tt.t.Format("2006-01-02"), jy, jm, jd, tt.wantJY, tt.wantJM, tt.wantJD)
			}
		})
	}
}

func TestConvertShamsiToGregorian(t *testing.T) {
	tests := []struct {
		input   string
		wantISO string
		wantOk  bool
	}{
		{"1403/01/01", "2024-03-20", true},
		{"۱۴۰۳/۰۶/۳۱", "2024-09-21", true},
		{"1403/12/30", "2025-03-20", true}, // Leap year in Solar Hijri
		{"1404/01/01", "2025-03-21", true},
		{"1399/12/30", "2021-03-20", true}, // Leap year 1399
		{"1395/12/30", "2017-03-20", true}, // Leap year 1395
		{"1405/07/07 18:55:34", "2026-09-29T18:55:34+03:30", true},
		{"1403/07/28 14:35:10", "2024-10-19T14:35:10+03:30", true}, // Codal sample
		{"invalid", "", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			gotISO, ok := ConvertShamsiToGregorian(tt.input)
			if ok != tt.wantOk || gotISO != tt.wantISO {
				t.Errorf("ConvertShamsiToGregorian(%q) = (%q, %v), want (%q, %v)",
					tt.input, gotISO, ok, tt.wantISO, tt.wantOk)
			}
		})
	}
}

func TestParseJalaliDateTime(t *testing.T) {
	tests := []struct {
		input      string
		wantShamsi string
		wantGreg   string
		wantErr    bool
	}{
		{
			input:      "1403/07/07 10:30:15",
			wantShamsi: "1403/07/07 10:30:15",
			wantGreg:   "2024-09-28T10:30:15+03:30",
			wantErr:    false,
		},
		{
			input:      "۱۴۰۳/۰۱/۰۱ ۱۲:۰۰:۰۰", // Persian digits
			wantShamsi: "1403/01/01 12:00:00",
			wantGreg:   "2024-03-20T12:00:00+03:30",
			wantErr:    false,
		},
		{
			input:      "1403/06/31",
			wantShamsi: "1403/06/31 00:00:00",
			wantGreg:   "2024-09-21T00:00:00+03:30",
			wantErr:    false,
		},
		{
			input:      "1403-01-01",
			wantShamsi: "1403/01/01 00:00:00",
			wantGreg:   "2024-03-20T00:00:00+03:30",
			wantErr:    false,
		},
		{
			input:      "invalid date",
			wantShamsi: "",
			wantGreg:   "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			shamsi, greg, err := ParseJalaliDateTime(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseJalaliDateTime(%q) unexpected error: %v", tt.input, err)
			}
			if !tt.wantErr {
				if shamsi != tt.wantShamsi {
					t.Errorf("shamsi = %q, want %q", shamsi, tt.wantShamsi)
				}
				if greg.Format(time.RFC3339) != tt.wantGreg {
					t.Errorf("greg = %q, want %q", greg.Format(time.RFC3339), tt.wantGreg)
				}
			}
		})
	}
}

func TestValidateShamsiDate(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"1403/01/15", "1403/01/15", false},
		{"۱۴۰۳/۰۷/۰۱", "1403/07/01", false},
		{"1403-05-20", "1403/05/20", false},
		{"1403/13/01", "", true}, // Invalid month
		{"1403/01/32", "", true}, // Invalid day
		{"invalid", "", true},
		{"", "", false}, // Empty is allowed as optional parameter
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ValidateShamsiDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateShamsiDate(%q) error: %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
