package main

import (
	"fmt"
	"sync"
)

// Task
// Implement a thread-safe in-memory key-value cache.
// Requirements
// - Support concurrent Set, Get and Delete calls.
// - Set inserts or overwrites a value.
// - Get returns the value and whether the key exists.
// - Delete removes the key.
// - No data races or deadlocks.
// API
type Cache struct {
	mu sync.RWMutex
	m  map[string]any
}

func (c *Cache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.m[key] = value
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	v, ok := c.m[key]
	return v, ok
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.m, key)
}

// Test cases
func main() {
	c := Cache{m: make(map[string]any)}
	var wg sync.WaitGroup

	c.Set("a", 10)
	fmt.Println(c.Get("a")) // 10 true

	c.Set("a", 20)
	fmt.Println(c.Get("a")) // 20 true

	c.Delete("a")
	fmt.Println(c.Get("a")) // <nil> false

	for i := range 1000 {
		wg.Go(func() {
			key := fmt.Sprintf("key-%d", i)
			c.Set(key, i)
		})
	}

	wg.Wait()

	for i := range 1000 {
		wg.Go(func() {
			key := fmt.Sprintf("key-%d", i)
			v, ok := c.Get(key)

			if !ok || v != i {
				panic("unexpected value")
			}

			c.Delete(key)
		})
	}

	wg.Wait()

	fmt.Println(c.Get("key-500")) // <nil> false
	fmt.Println("OK")
}
