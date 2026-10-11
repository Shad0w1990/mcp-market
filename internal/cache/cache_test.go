package cache

import (
	"testing"
	"time"
)

func TestCache_SetAndGet(t *testing.T) {
	c := New[string]()

	c.Set("key1", "value1", 100*time.Millisecond)

	val, age, found := c.Get("key1")
	if !found {
		t.Fatalf("expected key1 to be found")
	}
	if val != "value1" {
		t.Errorf("expected 'value1', got '%s'", val)
	}
	if age < 0 {
		t.Errorf("expected positive age, got %v", age)
	}
}

func TestCache_Expiration(t *testing.T) {
	c := New[int]()

	c.Set("num", 42, 10*time.Millisecond)

	time.Sleep(20 * time.Millisecond)

	_, _, found := c.Get("num")
	if found {
		t.Fatalf("expected key to be expired and not found via Get()")
	}

	val, age, expired, exists := c.GetStale("num")
	if !exists {
		t.Fatalf("expected key to exist in stale lookup")
	}
	if !expired {
		t.Fatalf("expected key to be marked as expired")
	}
	if val != 42 {
		t.Errorf("expected 42, got %d", val)
	}
	if age < 0.02 {
		t.Errorf("expected age >= 0.02s, got %f", age)
	}
}

func TestCache_PurgeExpired(t *testing.T) {
	c := New[string]()

	c.Set("k1", "v1", 10*time.Millisecond)
	c.Set("k2", "v2", 1*time.Minute)

	time.Sleep(15 * time.Millisecond)

	purged := c.PurgeExpired()
	if purged != 1 {
		t.Errorf("expected 1 item purged, got %d", purged)
	}

	_, _, foundK1 := c.Get("k1")
	if foundK1 {
		t.Errorf("expected k1 to be purged")
	}

	_, _, foundK2 := c.Get("k2")
	if !foundK2 {
		t.Errorf("expected k2 to still exist")
	}
}
