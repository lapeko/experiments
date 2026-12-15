package main

import "sync"

type Executor struct {
	mu       sync.Mutex
	capacity int
	stop     chan struct{}
	done     chan struct{}
	tasks    chan func()
	once     sync.Once
}

func NewExecutor(capacity int) *Executor {
	e := &Executor{
		capacity: capacity,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		tasks:    make(chan func(), capacity),
	}
	e.run()
	return e
}

func (e *Executor) Submit(task func()) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	select {
	case <-e.stop:
		return false
	default:
		select {
		case <-e.stop:
			return false
		case e.tasks <- task:
			return true
		}
	}
}

func (e *Executor) Close() {
	e.once.Do(func() {
		close(e.stop)

		e.mu.Lock()
		close(e.tasks)
		e.mu.Unlock()
	})
	<-e.done
}

func (e *Executor) run() {
	go func() {
		defer close(e.done)
		for t := range e.tasks {
			t()
		}
	}()
}
