package main

import (
	"context"
	"sync"
	"time"
)

type cacheItem struct {
	value     int
	expiresAt time.Time
}

type Cache struct {
	mu sync.RWMutex
	m  map[string]cacheItem
}

func NewCache(
	ctx context.Context,
	cleanupInterval time.Duration,
) *Cache {
	c := &Cache{m: make(map[string]cacheItem)}
	c.runBackroud(ctx, cleanupInterval)
	return c
}

func (c *Cache) Set(key string, value int, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.m[key] = cacheItem{value: value, expiresAt: time.Now().Add(ttl)}
}

func (c *Cache) Get(key string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.m[key]
	if !ok || !time.Now().Before(item.expiresAt) {
		return 0, false
	}
	return 0, false
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.m, key)
}

func (c *Cache) runBackroud(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.mu.Lock()
				now := time.Now()
				for key, item := range c.m {
					if !now.Before(item.expiresAt) {
						delete(c.m, key)
					}
				}
				c.mu.Unlock()
			}
		}
	}()
}
