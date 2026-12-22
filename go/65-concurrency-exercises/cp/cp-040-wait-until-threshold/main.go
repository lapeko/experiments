package main

import "sync"

type Counter struct {
	mu      *sync.Mutex
	cond    sync.Cond
	counter int
}

func NewCounter() *Counter {
	mu := new(sync.Mutex)
	return &Counter{
		mu:   mu,
		cond: *sync.NewCond(mu),
	}
}

func (c *Counter) Add(delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.counter += delta
	c.cond.Broadcast()
}

func (c *Counter) WaitAtLeast(target int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for c.counter < target {
		c.cond.Wait()
	}
}
