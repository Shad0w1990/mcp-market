package events

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Event category label for events that do not fit the historical taxonomy.
const (
	CatOther              EventCategory = "OTHER"
	CatFiscalBudgetPolicy EventCategory = "FISCAL_BUDGET_POLICY"
)

// Verification labels describe how much evidence backs a recorded event card.
const (
	VerificationReported     = "reported"     // relayed by one source, not checked
	VerificationCorroborated = "corroborated" // reported independently by more than one source
	VerificationOfficial     = "official"     // backed by an official announcement (Codal, exchange, regulator)
)

// Expected direction recorded on the card by the person analysing the event.
const (
	DirectionNegative = "negative"
	DirectionPositive = "positive"
	DirectionMixed    = "mixed"
	DirectionUnknown  = "unknown"
)

// Event scope labels.
const (
	ScopeMarket  = "market"
	ScopeSector  = "sector"
	ScopeSymbols = "symbols"
)

var validCategories = map[EventCategory]bool{
	CatDividendCapital:    true,
	CatFXPolicy:           true,
	CatEnergyRationing:    true,
	CatGeopoliticalStress: true,
	CatInterestRateShift:  true,
	CatCommodityShock:     true,
	CatFiscalBudgetPolicy: true,
	CatOther:              true,
}

// EventCard is a locally recorded news or disclosure item with provenance,
// announcement time, scope, and an optional expected-direction hypothesis.
// It is the input layer only; it never scores or recommends stocks.
type EventCard struct {
	ID                string        `json:"id"`
	Title             string        `json:"title"`
	Category          EventCategory `json:"category"`
	AnnouncedAt       time.Time     `json:"announced_at"`
	Scope             string        `json:"scope"`
	Sectors           []string      `json:"sectors"`
	Symbols           []string      `json:"symbols"`
	ExpectedDirection string        `json:"expected_direction"`
	SourceName        string        `json:"source_name,omitempty"`
	SourceURL         string        `json:"source_url,omitempty"`
	SourceExcerpt     string        `json:"source_excerpt,omitempty"`
	Verification      string        `json:"verification"`
	VerificationNote  string        `json:"verification_note,omitempty"`
	RecordedAt        time.Time     `json:"recorded_at"`
}

// NormalizeAndValidate cleans string fields, assigns ID/RecordedAt, and
// enforces provenance rules. now is passed explicitly for deterministic tests.
func (c *EventCard) NormalizeAndValidate(now time.Time) error {
	c.Title = strings.Join(strings.Fields(c.Title), " ")
	if c.Title == "" {
		return errors.New("title is required")
	}
	if len([]rune(c.Title)) > 300 {
		return errors.New("title must be at most 300 characters")
	}
	c.Category = EventCategory(strings.ToUpper(strings.TrimSpace(string(c.Category))))
	if c.Category == "" {
		return errors.New("category is required")
	}
	if !validCategories[c.Category] {
		return fmt.Errorf("unknown category %q; allowed: DIVIDEND_CAPITAL, FX_POLICY, ENERGY_RATIONING, GEOPOLITICAL_STRESS, INTEREST_RATE_SHIFT, COMMODITY_SHOCK, FISCAL_BUDGET_POLICY, OTHER", c.Category)
	}
	if c.AnnouncedAt.IsZero() {
		return errors.New("announced_at is required (RFC3339 timestamp with timezone, e.g. 2026-12-20T10:00:00+03:30)")
	}
	c.AnnouncedAt = c.AnnouncedAt.UTC()
	if c.AnnouncedAt.After(now.Add(24 * time.Hour)) {
		return errors.New("announced_at is more than 24 hours in the future; check the timezone")
	}

	c.Scope = strings.ToLower(strings.TrimSpace(c.Scope))
	switch c.Scope {
	case ScopeMarket, ScopeSector, ScopeSymbols:
	default:
		return fmt.Errorf("scope must be one of market, sector, symbols (got %q)", c.Scope)
	}

	c.Sectors = cleanUniqueList(c.Sectors)
	c.Symbols = cleanUniqueList(c.Symbols)
	if c.Scope == ScopeSector && len(c.Sectors) == 0 {
		return errors.New("scope=sector requires at least one sector")
	}
	if c.Scope == ScopeSymbols && len(c.Symbols) == 0 {
		return errors.New("scope=symbols requires at least one symbol")
	}
	if len(c.Symbols) > 50 {
		return errors.New("at most 50 symbols are supported per event card")
	}

	c.ExpectedDirection = strings.ToLower(strings.TrimSpace(c.ExpectedDirection))
	if c.ExpectedDirection == "" {
		c.ExpectedDirection = DirectionUnknown
	}
	switch c.ExpectedDirection {
	case DirectionNegative, DirectionPositive, DirectionMixed, DirectionUnknown:
	default:
		return fmt.Errorf("expected_direction must be negative, positive, mixed, or unknown (got %q)", c.ExpectedDirection)
	}

	c.SourceName = strings.TrimSpace(c.SourceName)
	c.SourceURL = strings.TrimSpace(c.SourceURL)
	c.SourceExcerpt = strings.TrimSpace(c.SourceExcerpt)
	c.Verification = strings.ToLower(strings.TrimSpace(c.Verification))
	if c.Verification == "" {
		c.Verification = VerificationReported
	}
	switch c.Verification {
	case VerificationReported, VerificationCorroborated, VerificationOfficial:
	default:
		return fmt.Errorf("verification must be reported, corroborated, or official (got %q)", c.Verification)
	}
	if c.SourceURL != "" {
		u, err := url.Parse(c.SourceURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("source_url must be a valid http(s) URL")
		}
	}
	if c.SourceName == "" && c.SourceURL == "" {
		return errors.New("at least one of source_name or source_url is required; unverified hearsay without provenance cannot be recorded as an event")
	}
	if c.Verification != VerificationReported && c.SourceURL == "" {
		return fmt.Errorf("verification=%s requires a source_url to verify against", c.Verification)
	}

	c.VerificationNote = strings.TrimSpace(c.VerificationNote)
	if c.RecordedAt.IsZero() {
		c.RecordedAt = now.UTC()
	}
	c.ID = EventID(c.Title, c.AnnouncedAt)
	return nil
}

// EventID derives a stable, content-addressed identifier from the normalized
// title and announcement instant, so re-recording the same event is idempotent.
func EventID(title string, announcedAt time.Time) string {
	key := strings.ToLower(strings.Join(strings.Fields(title), " ")) + "|" + announcedAt.UTC().Format(time.RFC3339)
	sum := sha256.Sum256([]byte(key))
	return "evt_" + hex.EncodeToString(sum[:6])
}

func cleanUniqueList(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		v := strings.Join(strings.Fields(raw), " ")
		if v == "" {
			continue
		}
		key := strings.ToLower(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	return out
}

// EventStore is an atomic, JSON-file backed registry of event cards.
type EventStore struct {
	mu       sync.RWMutex
	filePath string
	cards    map[string]EventCard
}

// DefaultEventStorePath returns MCP_EVENT_STORE_PATH when set, otherwise
// %APPDATA%\IranMarketMCP\market_events.json (same folder as watchlists).
func DefaultEventStorePath() string {
	if p := strings.TrimSpace(os.Getenv("MCP_EVENT_STORE_PATH")); p != "" {
		return p
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	return filepath.Join(appData, "IranMarketMCP", "market_events.json")
}

// NewEventStore loads (or initializes an empty) store at filePath.
func NewEventStore(filePath string) (*EventStore, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, errors.New("event store path is required")
	}
	s := &EventStore{filePath: filePath, cards: map[string]EventCard{}}
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, fmt.Errorf("read event store: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return s, nil
	}
	var list []EventCard
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("parse event store: %w", err)
	}
	for _, c := range list {
		if c.ID != "" {
			s.cards[c.ID] = c
		}
	}
	return s, nil
}

// Add stores a validated card. If the same ID already exists it returns the
// stored card and existed=true without overwriting the original record.
func (s *EventStore) Add(card EventCard) (EventCard, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.cards[card.ID]; ok {
		return existing, true, nil
	}
	s.cards[card.ID] = card
	if err := s.saveLocked(); err != nil {
		delete(s.cards, card.ID)
		return EventCard{}, false, err
	}
	return card, false, nil
}

// Get returns one card by ID.
func (s *EventStore) Get(id string) (EventCard, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.cards[strings.TrimSpace(id)]
	return c, ok
}

// List returns cards newest first (by announcement time, then recorded time).
func (s *EventStore) List(limit int) []EventCard {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]EventCard, 0, len(s.cards))
	for _, c := range s.cards {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].AnnouncedAt.Equal(out[j].AnnouncedAt) {
			return out[i].AnnouncedAt.After(out[j].AnnouncedAt)
		}
		return out[i].ID < out[j].ID
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *EventStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return fmt.Errorf("create event store folder: %w", err)
	}
	list := make([]EventCard, 0, len(s.cards))
	for _, c := range s.cards {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].RecordedAt.Before(list[j].RecordedAt) })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode event store: %w", err)
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write event store: %w", err)
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace event store: %w", err)
	}
	return nil
}

var (
	sharedStoreMu   sync.Mutex
	sharedStorePath string
	sharedStore     *EventStore
)

// SharedEventStore returns a process-wide store bound to DefaultEventStorePath.
// It is re-opened when the configured path changes (for example in tests).
func SharedEventStore() (*EventStore, error) {
	path := DefaultEventStorePath()
	sharedStoreMu.Lock()
	defer sharedStoreMu.Unlock()
	if sharedStore != nil && sharedStorePath == path {
		return sharedStore, nil
	}
	st, err := NewEventStore(path)
	if err != nil {
		return nil, err
	}
	sharedStore, sharedStorePath = st, path
	return st, nil
}
