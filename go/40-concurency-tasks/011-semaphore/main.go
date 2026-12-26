package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Task
// - Implement a concurrent semaphore that limits the number of simultaneously executing operations.
// Requirements
// - Allow at most limit simultaneous acquisitions.
// - Acquire() blocks when all permits are occupied.
// - Acquire() returns ctx.Err() if the context is cancelled while waiting.
// - Release() releases one permit.
// - All methods must be safe for concurrent calls.
// Assumptions
// - limit >= 1.
// - Every successful Acquire() has exactly one corresponding Release().
// - If cancellation and permit availability occur simultaneously, either outcome is acceptable.

type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(limit int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, limit)}
}

func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.ch <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Semaphore) Release() {
	<-s.ch
}

func main() {
	s := NewSemaphore(3)

	var wg sync.WaitGroup
	var active atomic.Int64

	for i := range 10 {
		wg.Go(func() {
			if err := s.Acquire(context.Background()); err != nil {
				panic(err)
			}
			defer s.Release()

			n := active.Add(1)
			defer active.Add(-1)

			if n > 3 {
				panic("semaphore limit exceeded")
			}

			fmt.Println("Worker:", i, "Active:", n)
			time.Sleep(100 * time.Millisecond)
		})
	}

	wg.Wait()

	// Cancellation while waiting
	s2 := NewSemaphore(1)

	if err := s2.Acquire(context.Background()); err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	fmt.Println(s2.Acquire(ctx))
	// context deadline exceeded

	s2.Release()

	fmt.Println(s2.Acquire(context.Background()))
	// <nil>

	s2.Release()
}
