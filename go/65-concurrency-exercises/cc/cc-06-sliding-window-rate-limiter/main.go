package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	expirations []time.Time
}

func NewRateLimiter(
	limit int,
	window time.Duration,
) *RateLimiter {
	return &RateLimiter{
		limit:       limit,
		window:      window,
		expirations: make([]time.Time, 0, limit),
	}
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()

	i := 0
	for ; i < len(r.expirations); i++ {
		if now.Before(r.expirations[i]) {
			break
		}
	}
	r.expirations = r.expirations[i:]

	if len(r.expirations) == r.limit {
		return false
	}

	r.expirations = append(r.expirations, time.Now().Add(r.window))
	return true
}
