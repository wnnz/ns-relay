package nodeseek

import (
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const maxCacheEntries = 512

type cacheEntry struct {
	value     any
	expiresAt time.Time
}

// TTLCache provides an in-memory expiring cache with singleflight deduplication.
type TTLCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	group   singleflight.Group
}

// NewTTLCache creates an empty TTLCache.
func NewTTLCache() *TTLCache {
	return &TTLCache{
		entries: make(map[string]cacheEntry),
	}
}

// Get retrieves a non-expired value from the cache.
func (c *TTLCache) Get(key string) (any, bool) {
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.value, true
}

// Set stores a value with the specified TTL and bounds memory growth.
func (c *TTLCache) Set(key string, val any, ttl time.Duration) {
	now := time.Now()
	c.mu.Lock()
	if _, exists := c.entries[key]; !exists && len(c.entries) >= maxCacheEntries {
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= maxCacheEntries {
			var oldestKey string
			var oldestExp time.Time
			for k, v := range c.entries {
				if oldestKey == "" || v.expiresAt.Before(oldestExp) {
					oldestKey = k
					oldestExp = v.expiresAt
				}
			}
			if oldestKey != "" {
				delete(c.entries, oldestKey)
			}
		}
	}
	c.entries[key] = cacheEntry{
		value:     val,
		expiresAt: now.Add(ttl),
	}
	c.mu.Unlock()
}

// Delete removes a key from the cache.
func (c *TTLCache) Delete(key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

// DeletePrefix removes all cached entries whose keys start with prefix.
func (c *TTLCache) DeletePrefix(prefix string) {
	c.mu.Lock()
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}

// Clear drops all cached entries.
func (c *TTLCache) Clear() {
	c.mu.Lock()
	c.entries = make(map[string]cacheEntry)
	c.mu.Unlock()
}

// Do returns a cached value or computes it once across concurrent callers.
func (c *TTLCache) Do(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}
	v, err, _ := c.group.Do(key, func() (any, error) {
		if existing, ok := c.Get(key); ok {
			return existing, nil
		}
		fresh, err := fn()
		if err != nil {
			return nil, err
		}
		c.Set(key, fresh, ttl)
		return fresh, nil
	})
	return v, err
}
