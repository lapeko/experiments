package main

import (
	"sync"
	"time"
)

type Throttler struct {
	mu        sync.Mutex
	blockTill time.Time
	interval  time.Duration
	callback  func()
}

func NewThrottler(
	interval time.Duration,
	callback func(),
) *Throttler {
	return &Throttler{
		interval: interval,
		callback: callback,
	}
}

func (t *Throttler) Trigger() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	if t.blockTill.Before(now) {
		go t.callback()
		t.blockTill = now.Add(t.interval)
		return true
	}

	return false
}
