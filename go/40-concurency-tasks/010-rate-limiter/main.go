package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Task
// Implement a concurrent rate limiter that controls how frequently callers can perform operations.
// API
// Requirements
// - Allow one operation every 1 second / rate, without bursts.
// - Support concurrent calls to Wait().
// - Return nil when permission is granted.
// - Return ctx.Err() if the caller's context is cancelled while waiting.
// - Close() releases pending callers with an error and stops the limiter.
// Assumptions
// - rate > 0.
// - Close() is called once.
// - The first operation may be permitted immediately or after the first interval.

type RateLimiter struct {
	rate   int
	buffer chan struct{}
	cancel chan struct{}
}

func NewRateLimiter(rate int) *RateLimiter {
	r := &RateLimiter{
		rate:   rate,
		buffer: make(chan struct{}, 1),
		cancel: make(chan struct{}),
	}
	r.run()
	return r
}

func (r *RateLimiter) Wait(ctx context.Context) error {
	select {
	case r.buffer <- struct{}{}:
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-r.cancel:
			return context.Canceled
		default:
			return nil
		}
	case <-ctx.Done():
		return ctx.Err()
	case <-r.cancel:
		return context.Canceled
	}
}

func (r *RateLimiter) Close() {
	close(r.cancel)
}

func (r *RateLimiter) run() {
	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(r.rate))
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				select {
				case <-r.buffer:
				default:
				}
			case <-r.cancel:
				return
			}
		}
	}()
}

func main() {
	r := NewRateLimiter(5)
	var wg sync.WaitGroup

	start := time.Now()

	for i := range 10 {
		wg.Go(func() {
			err := r.Wait(context.Background())
			fmt.Println(i, time.Since(start), err)
		})
	}

	wg.Wait()

	// Approximately 1.8–2 seconds.
	// Permissions granted at 200 ms intervals.
	fmt.Println("Elapsed:", time.Since(start))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fmt.Println(r.Wait(ctx))
	// context canceled

	r.Close()

	fmt.Println(r.Wait(context.Background()))
	// non-nil error
}
