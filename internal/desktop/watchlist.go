package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Watchlist represents a user-defined collection of symbols.
type Watchlist struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Symbols   []string  `json:"symbols"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WatchlistItemData represents the market board snapshot of a symbol in a watchlist.
type WatchlistItemData struct {
	Symbol           string   `json:"symbol"`
	InsCode          string   `json:"ins_code,omitempty"`
	CompanyName      string   `json:"company_name"`
	LastPrice        float64  `json:"last_price"`
	ClosePrice       float64  `json:"close_price"`
	YesterdayPrice   float64  `json:"yesterday_price"`
	PriceChange      float64  `json:"price_change"`
	PriceChangePct   float64  `json:"price_change_pct"`
	CloseChangePct   float64  `json:"close_change_pct"`
	HighPrice        float64  `json:"high_price"`
	LowPrice         float64  `json:"low_price"`
	Volume           int64    `json:"volume"`
	Value            float64  `json:"value"`
	TradesCount      int64    `json:"trades_count"`
	Status           string   `json:"status"` // "مجاز", "مجاز-متوقف", "ممنوع-متوقف"
	BuyerPowerRatio  *float64 `json:"buyer_power_ratio,omitempty"`
	HasError         bool     `json:"has_error,omitempty"`
	ErrorMessage     string   `json:"error_message,omitempty"`
}

// WatchlistStore defines the contract for persisting and managing watchlists.
type WatchlistStore interface {
	List() []Watchlist
	Get(id string) (*Watchlist, error)
	Create(name string) (*Watchlist, error)
	Delete(id string) error
	AddSymbol(id string, symbol string) (*Watchlist, error)
	RemoveSymbol(id string, symbol string) (*Watchlist, error)
}

// FileWatchlistStore provides an atomic JSON-file backed implementation of WatchlistStore.
type FileWatchlistStore struct {
	mu       sync.RWMutex
	filePath string
	lists    map[string]*Watchlist
}

// NewFileWatchlistStore initializes a new FileWatchlistStore at the given path.
func NewFileWatchlistStore(filePath string) (*FileWatchlistStore, error) {
	store := &FileWatchlistStore{
		filePath: filePath,
		lists:    make(map[string]*Watchlist),
	}

	if filePath != "" {
		if err := store.load(); err != nil {
			// If file doesn't exist, create default watchlist
			if os.IsNotExist(err) {
				store.seedDefault()
				_ = store.save()
			} else {
				return nil, fmt.Errorf("failed to load watchlists: %w", err)
			}
		}
	} else {
		store.seedDefault()
	}

	return store, nil
}

func (s *FileWatchlistStore) seedDefault() {
	now := time.Now()
	def := &Watchlist{
		ID:        "default",
		Name:      "دیده‌بان اصلی",
		Symbols:   []string{"فولاد", "فملی", "شستا", "وبملت", "خودرو"},
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.lists[def.ID] = def
}

func (s *FileWatchlistStore) load() error {
	if s.filePath == "" {
		return nil
	}

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	var listArray []Watchlist
	if err := json.Unmarshal(data, &listArray); err != nil {
		return err
	}

	s.lists = make(map[string]*Watchlist, len(listArray))
	for i := range listArray {
		item := listArray[i]
		s.lists[item.ID] = &item
	}

	if len(s.lists) == 0 {
		s.seedDefault()
	}

	return nil
}

func (s *FileWatchlistStore) save() error {
	if s.filePath == "" {
		return nil
	}

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	listArray := make([]Watchlist, 0, len(s.lists))
	for _, l := range s.lists {
		listArray = append(listArray, *l)
	}

	data, err := json.MarshalIndent(listArray, "", "  ")
	if err != nil {
		return err
	}

	// Atomic write via temp file
	tmpPath := s.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.filePath)
}

// List returns all watchlists.
func (s *FileWatchlistStore) List() []Watchlist {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Watchlist, 0, len(s.lists))
	for _, l := range s.lists {
		out = append(out, *l)
	}
	return out
}

// Get returns a single watchlist by ID.
func (s *FileWatchlistStore) Get(id string) (*Watchlist, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.lists[id]
	if !ok {
		return nil, fmt.Errorf("watchlist not found: %s", id)
	}
	return l, nil
}

// Create adds a new watchlist.
func (s *FileWatchlistStore) Create(name string) (*Watchlist, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, errors.New("نام دیده‌بان نمی‌تواند خالی باشد (Watchlist name cannot be empty)")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := fmt.Sprintf("wl_%d", time.Now().UnixNano())
	now := time.Now()
	wl := &Watchlist{
		ID:        id,
		Name:      trimmed,
		Symbols:   []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.lists[id] = wl
	_ = s.save()
	return wl, nil
}

// Delete removes a watchlist by ID. Cannot delete the default watchlist.
func (s *FileWatchlistStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if id == "default" {
		return errors.New("دیده‌بان اصلی قابل حذف نیست (Cannot delete default watchlist)")
	}

	if _, ok := s.lists[id]; !ok {
		return fmt.Errorf("watchlist not found: %s", id)
	}

	delete(s.lists, id)
	_ = s.save()
	return nil
}

// AddSymbol adds a symbol to a watchlist if not already present.
func (s *FileWatchlistStore) AddSymbol(id string, symbol string) (*Watchlist, error) {
	sym := strings.TrimSpace(symbol)
	if sym == "" {
		return nil, errors.New("نماد نمی‌تواند خالی باشد (Symbol cannot be empty)")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	wl, ok := s.lists[id]
	if !ok {
		return nil, fmt.Errorf("watchlist not found: %s", id)
	}

	for _, existing := range wl.Symbols {
		if strings.EqualFold(existing, sym) {
			return wl, nil // Already present, idempotent
		}
	}

	wl.Symbols = append(wl.Symbols, sym)
	wl.UpdatedAt = time.Now()
	_ = s.save()
	return wl, nil
}

// RemoveSymbol removes a symbol from a watchlist.
func (s *FileWatchlistStore) RemoveSymbol(id string, symbol string) (*Watchlist, error) {
	sym := strings.TrimSpace(symbol)
	if sym == "" {
		return nil, errors.New("نماد نمی‌تواند خالی باشد (Symbol cannot be empty)")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	wl, ok := s.lists[id]
	if !ok {
		return nil, fmt.Errorf("watchlist not found: %s", id)
	}

	filtered := make([]string, 0, len(wl.Symbols))
	for _, existing := range wl.Symbols {
		if !strings.EqualFold(existing, sym) {
			filtered = append(filtered, existing)
		}
	}

	wl.Symbols = filtered
	wl.UpdatedAt = time.Now()
	_ = s.save()
	return wl, nil
}
