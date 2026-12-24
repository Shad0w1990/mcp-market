package macro

import (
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

// MacroOverride stores a user-verified manual observation (e.g. official CBI
// interbank rate) for indicators without a reachable live feed.
type MacroOverride struct {
	ID            string    `json:"id"`
	Value         float64   `json:"value"`
	PreviousValue float64   `json:"previous_value,omitempty"`
	Unit          string    `json:"unit,omitempty"`
	PublishedAt   time.Time `json:"published_at"`
	SourceName    string    `json:"source_name"`
	SourceURL     string    `json:"source_url,omitempty"`
	Note          string    `json:"note,omitempty"`
	RecordedAt    time.Time `json:"recorded_at"`
}

// NormalizeAndValidate cleans and checks provenance rules for a manual override.
func (o *MacroOverride) NormalizeAndValidate(now time.Time) error {
	o.ID = strings.ToUpper(strings.TrimSpace(o.ID))
	valid := false
	for _, id := range canonicalIndicatorOrder {
		if o.ID == id {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("unknown macro indicator id %q", o.ID)
	}
	if o.Value <= 0 {
		return errors.New("value must be strictly positive")
	}
	if o.PublishedAt.IsZero() {
		return errors.New("published_at is required (RFC3339 with timezone)")
	}
	o.PublishedAt = o.PublishedAt.UTC()
	if o.PublishedAt.After(now.Add(24 * time.Hour)) {
		return errors.New("published_at is more than 24 hours in the future")
	}
	o.SourceName = strings.TrimSpace(o.SourceName)
	o.SourceURL = strings.TrimSpace(o.SourceURL)
	if o.SourceName == "" && o.SourceURL == "" {
		return errors.New("at least one of source_name or source_url is required")
	}
	if o.SourceURL != "" {
		u, err := url.Parse(o.SourceURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("source_url must be a valid http(s) URL")
		}
	}
	o.Note = strings.TrimSpace(o.Note)
	if o.RecordedAt.IsZero() {
		o.RecordedAt = now.UTC()
	}
	return nil
}

// DefaultOverrideStorePath returns MCP_MACRO_OVERRIDES_PATH when set, otherwise
// %APPDATA%\IranMarketMCP\macro_overrides.json.
func DefaultOverrideStorePath() string {
	if p := strings.TrimSpace(os.Getenv("MCP_MACRO_OVERRIDES_PATH")); p != "" {
		return p
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	return filepath.Join(appData, "IranMarketMCP", "macro_overrides.json")
}

// OverrideStore persists manual macro overrides atomically to JSON.
type OverrideStore struct {
	mu       sync.RWMutex
	filePath string
	items    map[string]MacroOverride
}

// NewOverrideStore loads (or initializes empty) overrides from filePath.
func NewOverrideStore(filePath string) (*OverrideStore, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, errors.New("override store path is required")
	}
	s := &OverrideStore{filePath: filePath, items: map[string]MacroOverride{}}
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, fmt.Errorf("read macro overrides: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return s, nil
	}
	var list []MacroOverride
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("parse macro overrides: %w", err)
	}
	for _, item := range list {
		if item.ID != "" {
			s.items[strings.ToUpper(item.ID)] = item
		}
	}
	return s, nil
}

// Set atomically stores or updates an override by indicator ID.
func (s *OverrideStore) Set(ov MacroOverride) (MacroOverride, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, hadPrev := s.items[ov.ID]
	s.items[ov.ID] = ov
	if err := s.saveLocked(); err != nil {
		if hadPrev {
			s.items[ov.ID] = prev
		} else {
			delete(s.items, ov.ID)
		}
		return MacroOverride{}, err
	}
	return ov, nil
}

// Get returns the stored override for an indicator ID.
func (s *OverrideStore) Get(id string) (MacroOverride, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ov, ok := s.items[strings.ToUpper(strings.TrimSpace(id))]
	return ov, ok
}

// Snapshot returns a copy of all stored overrides.
func (s *OverrideStore) Snapshot() map[string]MacroOverride {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]MacroOverride, len(s.items))
	for k, v := range s.items {
		out[k] = v
	}
	return out
}

func (s *OverrideStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return fmt.Errorf("create macro override folder: %w", err)
	}
	list := make([]MacroOverride, 0, len(s.items))
	for _, ov := range s.items {
		list = append(list, ov)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode macro overrides: %w", err)
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write macro overrides: %w", err)
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace macro overrides: %w", err)
	}
	return nil
}

var (
	sharedOvMu   sync.Mutex
	sharedOvPath string
	sharedOv     *OverrideStore
)

// SharedOverrideStore returns the process-wide store bound to DefaultOverrideStorePath.
func SharedOverrideStore() (*OverrideStore, error) {
	path := DefaultOverrideStorePath()
	sharedOvMu.Lock()
	defer sharedOvMu.Unlock()
	if sharedOv != nil && sharedOvPath == path {
		return sharedOv, nil
	}
	st, err := NewOverrideStore(path)
	if err != nil {
		return nil, err
	}
	sharedOv, sharedOvPath = st, path
	return st, nil
}
