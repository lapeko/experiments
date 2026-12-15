package main

import "sync"

type Counter struct {
	mu sync.RWMutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.n++
}

func (c *Counter) Dec() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.n--
}

func (c *Counter) Value() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.n
}
