package adjust

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ActionStore is an atomic JSON-file backed registry of corporate actions.
type ActionStore struct {
	mu       sync.RWMutex
	filePath string
	actions  map[string]CorporateAction
}

// DefaultActionStorePath returns MCP_CORPORATE_ACTIONS_PATH when set,
// otherwise %APPDATA%\IranMarketMCP\corporate_actions.json.
func DefaultActionStorePath() string {
	if p := strings.TrimSpace(os.Getenv("MCP_CORPORATE_ACTIONS_PATH")); p != "" {
		return p
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	return filepath.Join(appData, "IranMarketMCP", "corporate_actions.json")
}

// NewActionStore loads (or initializes an empty) store at filePath.
func NewActionStore(filePath string) (*ActionStore, error) {
	if strings.TrimSpace(filePath) == "" {
		return nil, errors.New("action store path is required")
	}
	s := &ActionStore{filePath: filePath, actions: map[string]CorporateAction{}}
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, fmt.Errorf("read action store: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return s, nil
	}
	var list []CorporateAction
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("parse action store: %w", err)
	}
	for _, a := range list {
		if a.ID != "" {
			s.actions[a.ID] = a
		}
	}
	return s, nil
}

// Add stores a validated action. Re-adding the same ID returns the stored
// record with existed=true unchanged.
func (s *ActionStore) Add(a CorporateAction) (CorporateAction, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.actions[a.ID]; ok {
		return existing, true, nil
	}
	s.actions[a.ID] = a
	if err := s.saveLocked(); err != nil {
		delete(s.actions, a.ID)
		return CorporateAction{}, false, err
	}
	return a, false, nil
}

// Get returns one action by ID.
func (s *ActionStore) Get(id string) (CorporateAction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.actions[strings.TrimSpace(id)]
	return a, ok
}

// ForSymbol returns all actions recorded for a symbol and/or InsCode, oldest
// ex-date first, so the adjustment engine can apply them chronologically.
func (s *ActionStore) ForSymbol(symbol, insCode string) []CorporateAction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sym := strings.ToLower(strings.TrimSpace(symbol))
	ins := strings.TrimSpace(insCode)
	out := []CorporateAction{}
	for _, a := range s.actions {
		match := false
		if ins != "" && strings.EqualFold(strings.TrimSpace(a.InsCode), ins) {
			match = true
		}
		if !match && sym != "" && strings.ToLower(strings.TrimSpace(a.Symbol)) == sym {
			if ins == "" || strings.TrimSpace(a.InsCode) == "" {
				match = true
			}
		}
		if match {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ExDate != out[j].ExDate {
			return out[i].ExDate < out[j].ExDate
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// List returns actions newest ex-date first, optionally filtered by symbol or
// InsCode (empty filter returns everything).
func (s *ActionStore) List(filter string, limit int) []CorporateAction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f := strings.ToLower(strings.TrimSpace(filter))
	out := make([]CorporateAction, 0, len(s.actions))
	for _, a := range s.actions {
		if f != "" &&
			strings.ToLower(strings.TrimSpace(a.Symbol)) != f &&
			!strings.EqualFold(strings.TrimSpace(a.InsCode), f) {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ExDate != out[j].ExDate {
			return out[i].ExDate > out[j].ExDate
		}
		return out[i].ID < out[j].ID
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *ActionStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return fmt.Errorf("create action store folder: %w", err)
	}
	list := make([]CorporateAction, 0, len(s.actions))
	for _, a := range s.actions {
		list = append(list, a)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].RecordedAt.Before(list[j].RecordedAt) })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode action store: %w", err)
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write action store: %w", err)
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace action store: %w", err)
	}
	return nil
}

var (
	sharedActionStoreMu   sync.Mutex
	sharedActionStorePath string
	sharedActionStore     *ActionStore
)

// SharedActionStore returns a process-wide store bound to
// DefaultActionStorePath, re-opened when the configured path changes.
func SharedActionStore() (*ActionStore, error) {
	path := DefaultActionStorePath()
	sharedActionStoreMu.Lock()
	defer sharedActionStoreMu.Unlock()
	if sharedActionStore != nil && sharedActionStorePath == path {
		return sharedActionStore, nil
	}
	st, err := NewActionStore(path)
	if err != nil {
		return nil, err
	}
	sharedActionStore, sharedActionStorePath = st, path
	return st, nil
}
