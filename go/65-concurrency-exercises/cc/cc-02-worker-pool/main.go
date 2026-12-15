package main

import (
	"sync"
)

type WorkerPool struct {
	mu        *sync.Mutex
	once      sync.Once
	cond      sync.Cond
	workers   int
	queue     chan func()
	queueSize int
	shutdown  bool
	done      chan struct{}
}

func NewWorkerPool(workers int, queueSize int) *WorkerPool {
	mu := new(sync.Mutex)
	w := &WorkerPool{
		mu:        mu,
		cond:      *sync.NewCond(mu),
		workers:   workers,
		queue:     make(chan func(), queueSize),
		queueSize: queueSize,
		done:      make(chan struct{}),
	}
	w.run()
	return w
}

func (p *WorkerPool) Submit(job func()) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.shutdown {
		return false
	}

	for len(p.queue) == p.queueSize {
		p.cond.Wait()
		if p.shutdown {
			return false
		}
	}

	p.queue <- job

	return true
}

func (p *WorkerPool) Close() {
	p.once.Do(func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		p.cond.Broadcast()
		close(p.queue)
		p.shutdown = true
	})
	<-p.done
}

func (p *WorkerPool) run() {
	var wg sync.WaitGroup

	for range p.workers {
		wg.Go(func() {
			for j := range p.queue {
				p.mu.Lock()
				p.cond.Signal()
				p.mu.Unlock()
				j()
			}
		})
	}

	go func() {
		wg.Wait()
		close(p.done)
	}()
}
