package cache

import (
	"container/list"
	"sync"
	"time"
)

const (
	// DefaultMaxEntries caps memory growth when callers use cache.New().
	DefaultMaxEntries    = 1024
	defaultPurgeInterval = 1 * time.Minute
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

type cacheEntry[T any] struct {
	key  string
	item Item[T]
}

// Cache provides a thread-safe bounded in-memory cache with TTL and LRU eviction.
type Cache[T any] struct {
	mu            sync.Mutex
	items         map[string]*list.Element
	order         *list.List
	maxEntries    int
	lastPurge     time.Time
	purgeInterval time.Duration
}

// New creates a new bounded in-memory Cache instance with DefaultMaxEntries.
func New[T any]() *Cache[T] {
	return NewWithMaxEntries[T](DefaultMaxEntries)
}

// NewWithMaxEntries creates a bounded in-memory Cache with the given capacity.
// Non-positive values fall back to DefaultMaxEntries.
func NewWithMaxEntries[T any](maxEntries int) *Cache[T] {
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	return &Cache[T]{
		items:         make(map[string]*list.Element),
		order:         list.New(),
		maxEntries:    maxEntries,
		lastPurge:     time.Now(),
		purgeInterval: defaultPurgeInterval,
	}
}

// Set stores a value in the cache with the given TTL, purging expired entries
// periodically and evicting the least recently used entry when at capacity.
func (c *Cache[T]) Set(key string, value T, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	purgedThisCall := false
	if now.Sub(c.lastPurge) >= c.purgeInterval {
		c.purgeExpiredLocked(now)
		purgedThisCall = true
	}

	newItem := Item[T]{
		Value:     value,
		FetchedAt: now,
		ExpiresAt: now.Add(ttl),
	}

	if elem, exists := c.items[key]; exists {
		elem.Value.(*cacheEntry[T]).item = newItem
		c.order.MoveToFront(elem)
		return
	}

	if len(c.items) >= c.maxEntries {
		if !purgedThisCall {
			c.purgeExpiredLocked(now)
		}
		for len(c.items) >= c.maxEntries {
			oldest := c.order.Back()
			if oldest == nil {
				break
			}
			c.removeElementLocked(oldest)
		}
	}

	elem := c.order.PushFront(&cacheEntry[T]{key: key, item: newItem})
	c.items[key] = elem
}

// Get retrieves an item if it exists and has not expired.
// Returns value, age in seconds, and whether a valid unexpired item was found.
func (c *Cache[T]) Get(key string) (val T, ageSec float64, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, exists := c.items[key]
	if !exists {
		var zero T
		return zero, 0, false
	}

	entry := elem.Value.(*cacheEntry[T])
	if entry.item.IsExpired() {
		var zero T
		return zero, 0, false
	}

	c.order.MoveToFront(elem)
	return entry.item.Value, entry.item.Age().Seconds(), true
}

// GetStale retrieves an item even if it has expired (for fallback scenarios).
// Returns value, age in seconds, whether it is expired, and whether it exists at all.
func (c *Cache[T]) GetStale(key string) (val T, ageSec float64, expired bool, exists bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		var zero T
		return zero, 0, false, false
	}

	entry := elem.Value.(*cacheEntry[T])
	return entry.item.Value, entry.item.Age().Seconds(), entry.item.IsExpired(), true
}

// Delete removes an item from the cache.
func (c *Cache[T]) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, exists := c.items[key]; exists {
		c.removeElementLocked(elem)
	}
}

// Clear wipes all entries from the cache.
func (c *Cache[T]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*list.Element)
	c.order.Init()
}

// Len returns the current number of entries stored in the cache.
func (c *Cache[T]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// PurgeExpired cleans up all expired entries.
func (c *Cache[T]) PurgeExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.purgeExpiredLocked(time.Now())
}

func (c *Cache[T]) purgeExpiredLocked(now time.Time) int {
	purged := 0
	for elem := c.order.Back(); elem != nil; {
		prev := elem.Prev()
		entry := elem.Value.(*cacheEntry[T])
		if now.After(entry.item.ExpiresAt) {
			c.removeElementLocked(elem)
			purged++
		}
		elem = prev
	}
	c.lastPurge = now
	return purged
}

func (c *Cache[T]) removeElementLocked(elem *list.Element) {
	entry := elem.Value.(*cacheEntry[T])
	delete(c.items, entry.key)
	c.order.Remove(elem)
}
