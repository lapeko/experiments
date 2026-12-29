package main

import (
	"sync"
	"time"
)

// Problem statement
// Implement a concurrency-safe cache with expiring entries that prevents duplicate loading of the same key.
// Requirements
// - GetOrLoad(key, loader) returns the cached value if it exists and has not expired. Otherwise, execute loader.
// - Concurrent calls for the same missing or expired key must share a single loader execution and receive its result and error.
// - Loaders for different keys must be able to execute concurrently.
// - Cache successful results for ttl, measured from the moment the loader completes.
// - If the loader fails, return its error without caching the result.
// Assume ttl > 0. Loaders do not call the cache's methods. Background cleanup is not required.

type cacheItem struct {
	val       string
	err       error
	loaded    bool
	createdAt time.Time
	done      chan struct{}
}

type Cache struct {
	mu  sync.Mutex
	m   map[string]*cacheItem
	ttl time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		m:   make(map[string]*cacheItem),
		ttl: ttl,
	}
}

func (c *Cache) GetOrLoad(
	key string,
	loader func() (string, error),
) (string, error) {
	c.mu.Lock()
	item, ok := c.m[key]

	if !ok || item.loaded && !item.createdAt.Add(c.ttl).After(time.Now()) {
		item = &cacheItem{done: make(chan struct{})}
		c.m[key] = item

		c.mu.Unlock()
		val, err := loader()
		c.mu.Lock()

		item.val, item.err, item.createdAt, item.loaded = val, err, time.Now(), true
		close(item.done)

		if item.err != nil {
			delete(c.m, key)
		}

		c.mu.Unlock()

		return item.val, item.err
	}

	c.mu.Unlock()
	<-item.done

	return item.val, item.err
}
