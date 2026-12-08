// Package cache implements a tiny in-memory, TTL-based cache, standing in
// for Symfony's CacheInterface (used for the /api/publicKey response cache
// and the QR-code private-key transfer cache).
package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     string
	expiresAt time.Time
}

// TTLCache is a thread-safe in-memory key/value store with per-entry
// expiration.
type TTLCache struct {
	mu      sync.RWMutex
	entries map[string]entry
}

// NewTTLCache creates an empty cache and starts a background janitor that
// periodically evicts expired entries.
func NewTTLCache() *TTLCache {
	c := &TTLCache{entries: make(map[string]entry)}
	go c.janitor()
	return c
}

// Get returns the cached value for key, and whether it was found and still
// valid.
func (c *TTLCache) Get(key string) (string, bool) {
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expiresAt) {
		return "", false
	}
	return e.value, true
}

// Set stores value under key for the given duration.
func (c *TTLCache) Set(key, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}
}

// Delete removes key from the cache.
func (c *TTLCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
}

// GetOrSet returns the cached value for key, or computes it with compute,
// stores it for ttl and returns it.
func (c *TTLCache) GetOrSet(key string, ttl time.Duration, compute func() (string, error)) (string, error) {
	if value, ok := c.Get(key); ok {
		return value, nil
	}
	value, err := compute()
	if err != nil {
		return "", err
	}
	c.Set(key, value, ttl)
	return value, nil
}

func (c *TTLCache) janitor() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.mu.Lock()
		for key, e := range c.entries {
			if now.After(e.expiresAt) {
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}
