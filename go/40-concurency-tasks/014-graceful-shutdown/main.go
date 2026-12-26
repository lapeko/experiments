package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Task
// - Implement a worker pool that supports graceful shutdown.
//
// Requirements
// - Execute at most workers jobs simultaneously.
// - Submit() accepts a job or returns an error if shutdown has begun.
// - Shutdown() stops accepting new jobs and waits for all accepted jobs
//   to complete.
// - If the shutdown context is cancelled, cancel running jobs through
//   their contexts, discard jobs that have not started, wait for
//   workers to stop and return ctx.Err().
// - Return nil if all accepted jobs complete before cancellation.
//
// Assumptions
// - workers >= 1.
// - Jobs do not panic and respect context cancellation.
// - Submit() may be called concurrently with other Submit() calls
//   and Shutdown().
// - Shutdown() is called exactly once.

type Job func(ctx context.Context)

type Pool struct {
	ctx       context.Context
	cancelCtx context.CancelFunc
	mu        *sync.Mutex
	cond      sync.Cond
	queue     []Job
	shutdown  bool
	done      chan struct{}
}

func NewPool(workers int) *Pool {
	mu := new(sync.Mutex)
	ctx, cancel := context.WithCancel(context.Background())

	p := &Pool{
		ctx:       ctx,
		cancelCtx: cancel,
		mu:        mu,
		cond:      *sync.NewCond(mu),
		queue:     make([]Job, 0),
		done:      make(chan struct{}),
	}

	p.runBackground(workers)

	return p
}

func (p *Pool) Submit(job Job) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.shutdown {
		return context.Canceled
	}

	p.queue = append(p.queue, job)
	p.cond.Signal()
	return nil
}

func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	p.shutdown = true
	p.cond.Broadcast()
	p.mu.Unlock()

	select {
	case <-p.done:
		return ctx.Err()
	case <-ctx.Done():
		p.cancelCtx()
		<-p.done
		return ctx.Err()
	}
}

func (p *Pool) runBackground(workers int) {
	var workerGroup sync.WaitGroup

	for range workers {
		workerGroup.Go(func() {
			for p.ctx.Err() == nil {
				p.mu.Lock()
				for len(p.queue) == 0 {
					if p.shutdown {
						p.mu.Unlock()
						return
					}
					p.cond.Wait()
				}

				j := p.queue[0]
				p.queue = p.queue[1:]
				p.mu.Unlock()

				j(p.ctx)
			}
		})
	}

	go func() {
		workerGroup.Wait()
		close(p.done)
	}()
}

func main() {
	// Test 1: Graceful shutdown

	p := NewPool(3)

	var completed atomic.Int64

	for range 10 {
		err := p.Submit(func(ctx context.Context) {
			time.Sleep(50 * time.Millisecond)
			completed.Add(1)
		})
		if err != nil {
			panic(err)
		}
	}

	fmt.Println(p.Shutdown(context.Background()))
	// <nil>

	fmt.Println("Completed:", completed.Load())
	// Completed: 10

	fmt.Println(p.Submit(func(ctx context.Context) {}))
	// non-nil error

	// Test 2: Shutdown with timeout

	p2 := NewPool(2)

	started := make(chan struct{})
	var cancelled atomic.Bool

	err := p2.Submit(func(ctx context.Context) {
		close(started)

		<-ctx.Done()
		cancelled.Store(true)
	})
	if err != nil {
		panic(err)
	}

	<-started

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	fmt.Println(p2.Shutdown(ctx))
	// context deadline exceeded

	fmt.Println("Cancelled:", cancelled.Load())
	// Cancelled: true

	fmt.Println(p2.Submit(func(ctx context.Context) {}))
	// non-nil error

	// Test 3: Shutdown without jobs

	p3 := NewPool(3)

	fmt.Println(p3.Shutdown(context.Background()))
	// <nil>
}
