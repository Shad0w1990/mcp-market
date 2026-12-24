// Package adjust back-adjusts historical price series for Iranian corporate
// actions (capital increases from revaluation or cash, cash dividends, and
// combinations) and flags remaining unexplained price gaps.
package adjust

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Corporate action kinds.
const (
	KindCapitalIncrease = "capital_increase"
	KindCashDividend    = "cash_dividend"
	KindCombined        = "combined"
)

// DefaultGapThresholdPct is the close-to-close move considered beyond normal
// daily bands after recorded actions are applied. It is deliberately generous
// (wider than the 8 percent leveraged-stock band) so that only large breaks,
// the typical footprint of an unrecorded corporate action, are flagged.
const DefaultGapThresholdPct = 10.0

// CorporateAction describes one price-adjusting action for a symbol. All
// amounts are per existing share in Rials.
//
// Theoretical ex-date price for a symbol that closed at P on the day before
// the ex-date:
//
//	P_ex = (P - DPS + r*S) / (1 + r),   r = IncreasePct / 100
//
// where DPS is the cash dividend, r the number of new shares per existing
// share, and S the subscription price per new share (0 for bonus shares issued
// from revaluation reserves).
type CorporateAction struct {
	ID                    string    `json:"id"`
	Symbol                string    `json:"symbol,omitempty"`
	InsCode               string    `json:"ins_code,omitempty"`
	ExDate                string    `json:"ex_date"` // YYYY-MM-DD (Gregorian); the first trading session on the adjusted basis
	Kind                  string    `json:"kind"`    // capital_increase | cash_dividend | combined
	IncreasePct           float64   `json:"increase_pct"`
	SubscriptionPriceRial float64   `json:"subscription_price_rial"`
	CashDividendRial      float64   `json:"cash_dividend_rial"`
	SourceURL             string    `json:"source_url,omitempty"`
	SourceNote            string    `json:"source_note,omitempty"`
	RecordedAt            time.Time `json:"recorded_at"`
}

// NormalizeAndValidate cleans and checks the action, assigning ID and
// RecordedAt when empty. now is explicit for deterministic tests.
func (a *CorporateAction) NormalizeAndValidate(now time.Time) error {
	a.Symbol = strings.TrimSpace(a.Symbol)
	a.InsCode = strings.TrimSpace(a.InsCode)
	if a.Symbol == "" && a.InsCode == "" {
		return errors.New("at least one of symbol or ins_code is required")
	}
	a.ExDate = strings.TrimSpace(a.ExDate)
	exDate, err := time.Parse("2006-01-02", a.ExDate)
	if err != nil {
		return errors.New("ex_date must be a Gregorian date in YYYY-MM-DD format (the first session trading on the adjusted basis)")
	}
	if exDate.After(now.Add(370 * 24 * time.Hour)) {
		return errors.New("ex_date is more than a year in the future; check the date")
	}

	a.Kind = strings.ToLower(strings.TrimSpace(a.Kind))
	if a.IncreasePct < 0 || a.SubscriptionPriceRial < 0 || a.CashDividendRial < 0 {
		return errors.New("increase_pct, subscription_price_rial, and cash_dividend_rial must be non-negative")
	}
	switch a.Kind {
	case KindCapitalIncrease:
		if a.IncreasePct <= 0 {
			return errors.New("capital_increase requires increase_pct greater than zero")
		}
		if a.CashDividendRial != 0 {
			return errors.New("capital_increase must not carry cash_dividend_rial; use kind=combined for both")
		}
	case KindCashDividend:
		if a.CashDividendRial <= 0 {
			return errors.New("cash_dividend requires cash_dividend_rial greater than zero")
		}
		if a.IncreasePct != 0 {
			return errors.New("cash_dividend must not carry increase_pct; use kind=combined for both")
		}
	case KindCombined:
		if a.IncreasePct <= 0 || a.CashDividendRial <= 0 {
			return errors.New("combined requires both increase_pct and cash_dividend_rial greater than zero")
		}
	default:
		return fmt.Errorf("kind must be capital_increase, cash_dividend, or combined (got %q)", a.Kind)
	}

	a.SourceURL = strings.TrimSpace(a.SourceURL)
	a.SourceNote = strings.TrimSpace(a.SourceNote)
	if a.SourceURL == "" && a.SourceNote == "" {
		return errors.New("at least one of source_url or source_note is required (e.g. the Codal letter link or assembly approval note)")
	}
	if a.SourceURL != "" {
		u, err := url.Parse(a.SourceURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("source_url must be a valid http(s) URL")
		}
	}

	if a.RecordedAt.IsZero() {
		a.RecordedAt = now.UTC()
	}
	a.ID = ActionID(*a)
	return nil
}

// ActionID is a stable content-addressed key for one action.
func ActionID(a CorporateAction) string {
	key := strings.Join([]string{
		strings.ToUpper(strings.TrimSpace(a.InsCode)),
		strings.TrimSpace(a.Symbol),
		strings.TrimSpace(a.ExDate),
		strings.ToLower(strings.TrimSpace(a.Kind)),
	}, "|")
	sum := sha256.Sum256([]byte(key))
	return "act_" + hex.EncodeToString(sum[:6])
}
