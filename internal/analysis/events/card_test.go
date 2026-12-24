package events

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validCard(now time.Time) EventCard {
	return EventCard{
		Title:       "  خبر   تست  ",
		Category:    CatGeopoliticalStress,
		AnnouncedAt: now.Add(-3 * time.Hour),
		Scope:       ScopeMarket,
		SourceName:  "wire",
		SourceURL:   "https://example.com/news/1",
	}
}

func TestEventCard_NormalizeAndValidate(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	c := validCard(now)
	c.Title = "  خبر   تستی  بازار "
	if err := c.NormalizeAndValidate(now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Title != "خبر تستی بازار" {
		t.Errorf("title=%q", c.Title)
	}
	if c.Verification != VerificationReported {
		t.Errorf("default verification=%q want reported", c.Verification)
	}
	if c.ExpectedDirection != DirectionUnknown {
		t.Errorf("default direction=%q want unknown", c.ExpectedDirection)
	}
	if !strings.HasPrefix(c.ID, "evt_") || len(c.ID) != len("evt_")+12 {
		t.Errorf("unexpected ID %q", c.ID)
	}
	if !c.AnnouncedAt.Equal(now.Add(-3*time.Hour)) || c.AnnouncedAt.Location() != time.UTC {
		t.Errorf("announced_at not normalized to UTC: %v", c.AnnouncedAt)
	}

	// Same event with different spacing/casing yields the same ID.
	c2 := validCard(now)
	c2.Title = "خبر تستی بازار"
	if err := c2.NormalizeAndValidate(now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c2.ID != c.ID {
		t.Errorf("deterministic ID mismatch: %s vs %s", c2.ID, c.ID)
	}
}

func TestEventCard_ValidationErrors(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(c *EventCard)
		want   string
	}{
		{"empty title", func(c *EventCard) { c.Title = "  " }, "title is required"},
		{"bad category", func(c *EventCard) { c.Category = "WEATHER" }, "unknown category"},
		{"missing time", func(c *EventCard) { c.AnnouncedAt = time.Time{} }, "announced_at is required"},
		{"future time", func(c *EventCard) { c.AnnouncedAt = now.Add(48 * time.Hour) }, "future"},
		{"bad scope", func(c *EventCard) { c.Scope = "planet" }, "scope must be one of"},
		{"sector without sector", func(c *EventCard) { c.Scope = ScopeSector }, "at least one sector"},
		{"symbols without symbol", func(c *EventCard) { c.Scope = ScopeSymbols }, "at least one symbol"},
		{"bad direction", func(c *EventCard) { c.ExpectedDirection = "up" }, "expected_direction"},
		{"bad verification", func(c *EventCard) { c.Verification = "trust-me" }, "verification must be"},
		{"no source", func(c *EventCard) { c.SourceName = ""; c.SourceURL = "" }, "at least one of source_name or source_url"},
		{"official without url", func(c *EventCard) { c.SourceURL = ""; c.Verification = VerificationOfficial }, "requires a source_url"},
		{"corroborated without url", func(c *EventCard) { c.SourceURL = ""; c.Verification = VerificationCorroborated }, "requires a source_url"},
		{"bad url", func(c *EventCard) { c.SourceURL = "ftp://example.com/x" }, "http(s) URL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validCard(now)
			c.Title = "خبر"
			tc.mutate(&c)
			err := c.NormalizeAndValidate(now)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error=%v want containing %q", err, tc.want)
			}
		})
	}
}

func TestEventStore_AddGetListPersist(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "nested", "market_events.json")
	st, err := NewEventStore(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if got := st.List(10); len(got) != 0 {
		t.Fatalf("fresh store should be empty, got %d", len(got))
	}

	c1 := validCard(now)
	c1.Title = "رویداد اول"
	if err := c1.NormalizeAndValidate(now); err != nil {
		t.Fatal(err)
	}
	stored, existed, err := st.Add(c1)
	if err != nil || existed || stored.ID != c1.ID {
		t.Fatalf("add c1: stored=%v existed=%v err=%v", stored.ID, existed, err)
	}

	again, existed, err := st.Add(c1)
	if err != nil || !existed || again.ID != c1.ID {
		t.Fatalf("re-add should be idempotent: existed=%v err=%v", existed, err)
	}

	c2 := validCard(now)
	c2.Title = "رویداد دوم"
	c2.AnnouncedAt = now.Add(-time.Hour)
	if err := c2.NormalizeAndValidate(now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Add(c2); err != nil {
		t.Fatal(err)
	}

	list := st.List(10)
	if len(list) != 2 {
		t.Fatalf("list len=%d want 2", len(list))
	}
	if list[0].ID != c2.ID {
		t.Errorf("expected newest announcement first, got %s", list[0].Title)
	}
	if lim := st.List(1); len(lim) != 1 {
		t.Errorf("limit ignored: %d", len(lim))
	}

	got, ok := st.Get(c1.ID)
	if !ok || got.Title != "رویداد اول" {
		t.Errorf("get failed: ok=%v title=%q", ok, got.Title)
	}

	// Reload from disk in a fresh store instance.
	reloaded, err := NewEventStore(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(reloaded.List(10)) != 2 {
		t.Errorf("persisted cards not reloaded")
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("store file missing: %v", err)
	}
	if _, err := NewEventStore(filepath.Join(t.TempDir(), "bad.json")); err != nil {
		t.Errorf("missing file should initialize empty store: %v", err)
	}
	badPath := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewEventStore(badPath); err == nil {
		t.Errorf("corrupt store should return an error")
	}
}
