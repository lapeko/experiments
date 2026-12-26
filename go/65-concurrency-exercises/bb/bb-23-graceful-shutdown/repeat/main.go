package main

import (
	"sync"
)

// Requirements
// - Execute submitted jobs sequentially in a background worker using a bounded queue.
// - Submit() blocks when the queue is full and returns true when the job is accepted.
// - Once shutdown begins, Submit() returns false, including calls already blocked on a full queue.
// - Close() waits until all previously accepted jobs have been executed and the worker has finished.
// - Concurrent calls to Submit() and Close() are allowed. Multiple Close() calls must all wait for shutdown completion.

type Executor struct {
	mu           *sync.Mutex
	once         sync.Once
	producerCond *sync.Cond
	consumerCond *sync.Cond
	capacity     int
	queue        []func()
	shutdown     bool
	done         chan struct{}
}

func NewExecutor(capacity int) *Executor {
	mu := new(sync.Mutex)

	e := &Executor{
		mu:           mu,
		producerCond: sync.NewCond(mu),
		consumerCond: sync.NewCond(mu),
		capacity:     capacity,
		queue:        make([]func(), 0),
		done:         make(chan struct{}),
	}

	e.runInBackground()

	return e
}

func (e *Executor) Submit(job func()) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.shutdown {
		return false
	}

	for len(e.queue) == e.capacity {
		e.producerCond.Wait()

		if e.shutdown {
			return false
		}
	}

	e.queue = append(e.queue, job)
	e.consumerCond.Signal()
	return true
}

func (e *Executor) Close() {
	e.once.Do(func() {
		e.mu.Lock()
		defer e.mu.Unlock()

		e.shutdown = true
		e.producerCond.Broadcast()
		e.consumerCond.Signal()
	})
	<-e.done
}

func (e *Executor) runInBackground() {
	go func() {
		defer close(e.done)

		for {
			e.mu.Lock()

			for len(e.queue) == 0 {
				if e.shutdown {
					e.mu.Unlock()
					return
				}

				e.consumerCond.Wait()
			}

			j := e.queue[0]
			e.queue = e.queue[1:]
			e.producerCond.Signal()

			e.mu.Unlock()
			j()
		}
	}()
}
