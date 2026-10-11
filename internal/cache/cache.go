package cache

import (
	"sync"
	"time"
)

// Item represents a cached entry with expiration and fetch metadata.
type Item[T any] struct {
	Value     T
	FetchedAt time.Time
	ExpiresAt time.Time
}

// Age returns the duration elapsed since this item was originally fetched.
func (i Item[T]) Age() time.Duration {
	return time.Since(i.FetchedAt)
}

// IsExpired checks if the item is older than its TTL.
func (i Item[T]) IsExpired() bool {
	return time.Now().After(i.ExpiresAt)
}

// Cache provides a thread-safe in-memory cache with TTL.
type Cache[T any] struct {
	mu    sync.RWMutex
	items map[string]Item[T]
}

// New creates a new in-memory Cache instance.
func New[T any]() *Cache[T] {
	return &Cache[T]{
		items: make(map[string]Item[T]),
	}
}

// Set stores a value in the cache with the given TTL.
func (c *Cache[T]) Set(key string, value T, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.items[key] = Item[T]{
		Value:     value,
		FetchedAt: now,
		ExpiresAt: now.Add(ttl),
	}
}

// Get retrieves an item if it exists and has not expired.
// Returns value, age in seconds, and whether a valid unexpired item was found.
func (c *Cache[T]) Get(key string) (val T, ageSec float64, found bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		var zero T
		return zero, 0, false
	}

	return item.Value, item.Age().Seconds(), true
}

// GetStale retrieves an item even if it has expired (for fallback scenarios).
// Returns value, age in seconds, whether it is expired, and whether it exists at all.
func (c *Cache[T]) GetStale(key string) (val T, ageSec float64, expired bool, exists bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.items[key]
	if !ok {
		var zero T
		return zero, 0, false, false
	}

	return item.Value, item.Age().Seconds(), item.IsExpired(), true
}

// Delete removes an item from the cache.
func (c *Cache[T]) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// Clear wipes all entries from the cache.
func (c *Cache[T]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]Item[T])
}

// PurgeExpired cleans up all expired entries.
func (c *Cache[T]) PurgeExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	purged := 0
	now := time.Now()
	for k, v := range c.items {
		if now.After(v.ExpiresAt) {
			delete(c.items, k)
			purged++
		}
	}
	return purged
}
