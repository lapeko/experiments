package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type MutexCounter struct {
	mu    sync.RWMutex
	count int64
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.count++
}

func (c *MutexCounter) Value() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.count
}

type AtomicCounter struct {
	count atomic.Int64
}

func (c *AtomicCounter) Inc() {
	c.count.Add(1)
}

func (c *AtomicCounter) Value() int64 {
	return c.count.Load()
}

func main() {
	mc := MutexCounter{}
	ac := AtomicCounter{}
	var wg sync.WaitGroup

	for range 100 {
		wg.Go(func() {
			for range 1000 {
				mc.Inc()
			}
		})
	}

	for range 100 {
		wg.Go(func() {
			for range 1000 {
				ac.Inc()
			}
		})
	}

	wg.Wait()

	fmt.Println("mc", mc.Value())
	fmt.Println("ac", ac.Value())
}
