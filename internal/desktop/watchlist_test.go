package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"mcp-market/internal/config"
	"mcp-market/internal/contract"
)

func TestFileWatchlistStore_CRUD(t *testing.T) {
	tempDir := t.TempDir()
	storeFile := filepath.Join(tempDir, "watchlists.json")

	store, err := NewFileWatchlistStore(storeFile)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Initial seed check
	lists := store.List()
	if len(lists) != 1 || lists[0].ID != "default" {
		t.Fatalf("expected 1 default watchlist, got %v", lists)
	}

	// 2. Create new watchlist
	wl, err := store.Create("فلزات و معدنی")
	if err != nil {
		t.Fatalf("failed to create watchlist: %v", err)
	}
	if wl.Name != "فلزات و معدنی" {
		t.Errorf("expected name 'فلزات و معدنی', got %s", wl.Name)
	}

	// 3. Name validation
	if _, err := store.Create("   "); err == nil {
		t.Fatal("expected error on empty watchlist name, got nil")
	}

	// 4. Add symbols
	wl, err = store.AddSymbol(wl.ID, "فولاد")
	if err != nil {
		t.Fatal(err)
	}
	if len(wl.Symbols) != 1 || wl.Symbols[0] != "فولاد" {
		t.Errorf("expected symbols ['فولاد'], got %v", wl.Symbols)
	}

	// Add duplicate (idempotent)
	wl, err = store.AddSymbol(wl.ID, "فولاد")
	if err != nil {
		t.Fatal(err)
	}
	if len(wl.Symbols) != 1 {
		t.Errorf("duplicate symbol should not increase count, got %d", len(wl.Symbols))
	}

	// Add second symbol
	wl, err = store.AddSymbol(wl.ID, "فملی")
	if err != nil {
		t.Fatal(err)
	}
	if len(wl.Symbols) != 2 {
		t.Errorf("expected 2 symbols, got %d", len(wl.Symbols))
	}

	// 5. Remove symbol
	wl, err = store.RemoveSymbol(wl.ID, "فولاد")
	if err != nil {
		t.Fatal(err)
	}
	if len(wl.Symbols) != 1 || wl.Symbols[0] != "فملی" {
		t.Errorf("expected ['فملی'], got %v", wl.Symbols)
	}

	// 6. Delete watchlist
	if err := store.Delete(wl.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(wl.ID); err == nil {
		t.Fatal("expected error getting deleted watchlist, got nil")
	}

	// 7. Cannot delete default watchlist
	if err := store.Delete("default"); err == nil {
		t.Fatal("expected error deleting default watchlist, got nil")
	}
}

func TestFileWatchlistStore_PersistenceAcrossReopen(t *testing.T) {
	tempAppData := t.TempDir()
	t.Setenv("APPDATA", tempAppData)

	// Default empty path should resolve to %APPDATA%\IranMarketMCP\watchlists.json
	store1, err := NewFileWatchlistStore("")
	if err != nil {
		t.Fatalf("NewFileWatchlistStore default failed: %v", err)
	}
	expectedPath := filepath.Join(tempAppData, "IranMarketMCP", "watchlists.json")
	if _, statErr := os.Stat(expectedPath); statErr != nil {
		t.Fatalf("expected watchlists.json at %s, got err: %v", expectedPath, statErr)
	}

	created, err := store1.Create("پتروشیمی")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if _, err := store1.AddSymbol(created.ID, "زاگرس"); err != nil {
		t.Fatalf("AddSymbol failed: %v", err)
	}

	// Reopen from disk to verify persistence across restarts
	store2, err := NewFileWatchlistStore("")
	if err != nil {
		t.Fatalf("reopen NewFileWatchlistStore failed: %v", err)
	}
	reloaded, err := store2.Get(created.ID)
	if err != nil {
		t.Fatalf("expected persisted watchlist %s after reopen: %v", created.ID, err)
	}
	if reloaded.Name != "پتروشیمی" || len(reloaded.Symbols) != 1 || reloaded.Symbols[0] != "زاگرس" {
		t.Fatalf("unexpected persisted watchlist payload: %+v", reloaded)
	}
}

func TestService_WatchlistIPC(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg := config.DefaultConfig()
	svc := NewService(cfg, nil)
	svc.Startup(context.Background())
	defer svc.Shutdown(context.Background())

	// 1. GetWatchlists
	resLists := svc.GetWatchlists()
	if resLists.Status != contract.StatusSuccess {
		t.Fatalf("expected status success, got %v", resLists.Status)
	}
	if resLists.Data == nil || len(*resLists.Data) == 0 {
		t.Fatal("expected default watchlist")
	}

	// 2. CreateWatchlist
	resCreate := svc.CreateWatchlist("بانک‌ها")
	if resCreate.Status != contract.StatusSuccess {
		t.Fatalf("expected status success, got %v", resCreate.Status)
	}
	wlID := resCreate.Data.ID

	// 3. AddSymbolToWatchlist
	resAdd := svc.AddSymbolToWatchlist(wlID, "وبملت")
	if resAdd.Status != contract.StatusSuccess {
		t.Fatalf("expected status success adding symbol, got %v", resAdd.Status)
	}
	if len(resAdd.Data.Symbols) != 1 {
		t.Errorf("expected 1 symbol, got %d", len(resAdd.Data.Symbols))
	}

	// 4. GetWatchlistItems (offline dev fallback)
	resItems := svc.GetWatchlistItems(wlID)
	if resItems.Status != contract.StatusSuccess {
		t.Fatalf("expected status success getting items, got %v", resItems.Status)
	}
	if resItems.Data == nil || len(*resItems.Data) != 1 {
		t.Fatalf("expected 1 item, got %v", resItems.Data)
	}
	item := (*resItems.Data)[0]
	if item.Symbol != "وبملت" {
		t.Errorf("expected symbol 'وبملت', got %s", item.Symbol)
	}
	if item.LastPrice <= 0 || item.ClosePrice <= 0 {
		t.Errorf("expected positive prices, got last=%v close=%v", item.LastPrice, item.ClosePrice)
	}

	// 5. RemoveSymbolFromWatchlist
	resRemove := svc.RemoveSymbolFromWatchlist(wlID, "وبملت")
	if resRemove.Status != contract.StatusSuccess {
		t.Fatalf("expected status success removing symbol, got %v", resRemove.Status)
	}
	if len(resRemove.Data.Symbols) != 0 {
		t.Errorf("expected 0 symbols after removal, got %d", len(resRemove.Data.Symbols))
	}

	// 6. DeleteWatchlist
	resDel := svc.DeleteWatchlist(wlID)
	if resDel.Status != contract.StatusSuccess {
		t.Fatalf("expected status success deleting watchlist, got %v", resDel.Status)
	}
}
