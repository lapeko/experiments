package main

import "sync/atomic"

type Counter struct {
	max int64
	c   atomic.Int64
}

func NewCounter(max int64) *Counter {
	return &Counter{max: max}
}

func (c *Counter) TryInc() bool {
	for {
		n := c.c.Load()
		if n == c.max {
			return false
		}
		if c.c.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

func (c *Counter) TryDec() bool {
	for {
		n := c.c.Load()
		if n == 0 {
			return false
		}
		if c.c.CompareAndSwap(n, n-1) {
			return true
		}
	}
}

func (c *Counter) Value() int64 {
	return c.c.Load()
}
