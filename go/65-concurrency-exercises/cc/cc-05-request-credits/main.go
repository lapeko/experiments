package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu          sync.Mutex
	maxCapacity int
	capacity    int
}

func NewRateLimiter(
	capacity int,
	interval time.Duration,
) *RateLimiter {
	r := &RateLimiter{
		maxCapacity: capacity,
		capacity:    capacity,
	}
	r.background(interval)
	return r
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.capacity == 0 {
		return false
	}

	r.capacity--

	return true
}

func (r *RateLimiter) background(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			r.mu.Lock()
			r.capacity = min(r.capacity+1, r.maxCapacity)
			r.mu.Unlock()
		}
	}()
}
