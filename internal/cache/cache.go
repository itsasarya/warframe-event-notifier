package cache

import (
	"maps"
	"sync"
	"time"
)

// Cache stores seen fissure metadata.
// It is safe for concurrent use.
type Cache struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func New() *Cache {
	return &Cache{m: make(map[string]time.Time)}
}

// Seen reports whether the event exists and has not expired.
// Expired entries are removed automatically.
func (c *Cache) Seen(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	expiry, ok := c.m[id]
	if !ok {
		return false
	}
	if time.Now().After(expiry) {
		delete(c.m, id)
		return false
	}
	return true
}

// Mark records an event with its expiration time.
func (c *Cache) Mark(id string, expiry time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[id] = expiry
}

// Cleanup removes all expired entries.
func (c *Cache) Cleanup(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, expiry := range c.m {
		if expiry.Before(now) {
			delete(c.m, id)
		}
	}
}

// Snapshot returns a copy of the current cache.
// The returned map can safely be persisted.
func (c *Cache) Snapshot() map[string]time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	snapshot := make(map[string]time.Time, len(c.m))
	maps.Copy(snapshot, c.m)

	return snapshot
}

// Restore replaces the cache with previously persisted data.
// Expired entries are ignored.
func (c *Cache) Restore(data map[string]time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()

	c.m = make(map[string]time.Time, len(data))

	for id, expiry := range data {
		if expiry.After(now) {
			c.m[id] = expiry
		}
	}
}
