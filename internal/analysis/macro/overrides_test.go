package macro

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOverrideStore_ValidateAndPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "macro_overrides.json")
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	ov := MacroOverride{
		ID:            "interbank_rate",
		Value:         24.10,
		PreviousValue: 23.95,
		PublishedAt:   now.Add(-24 * time.Hour),
		SourceName:    "Central Bank of Iran",
		SourceURL:     "https://www.cbi.ir/",
	}
	if err := ov.NormalizeAndValidate(now); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	st, err := NewOverrideStore(path)
	if err != nil {
		t.Fatalf("NewOverrideStore: %v", err)
	}
	if _, err := st.Set(ov); err != nil {
		t.Fatalf("Set: %v", err)
	}

	reloaded, err := NewOverrideStore(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got, ok := reloaded.Get("INTERBANK_RATE")
	if !ok || got.Value != 24.10 {
		t.Fatalf("expected persisted 24.10, got ok=%v ov=%+v", ok, got)
	}
}
