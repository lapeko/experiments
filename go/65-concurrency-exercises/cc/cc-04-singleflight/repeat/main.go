package main

import "sync"

// Problem statement
// Implement a concurrency-safe component that eliminates duplicate concurrent function executions. Each request has a string key identifying the computation it wants to perform.
// Requirements
// - Do(key, fn) executes fn if no computation for that key is currently running.
// - Concurrent calls with the same key share the running computation. All callers receive its value and error.
// - Computations with different keys run independently.
// - Completed results are not cached. A subsequent call starts a new computation.

type execution struct {
	res  int
	err  error
	done chan struct{}
}

type Group struct {
	mu         sync.Mutex
	executions map[string]*execution
}

func NewGroup() *Group {
	return &Group{executions: make(map[string]*execution)}
}

func (g *Group) Do(
	key string,
	fn func() (int, error),
) (int, error) {
	g.mu.Lock()
	exn, ok := g.executions[key]

	if !ok {
		exn = &execution{done: make(chan struct{})}
		g.executions[key] = exn
		g.mu.Unlock()

		res, err := fn()

		g.mu.Lock()
		exn.res, exn.err = res, err
		close(exn.done)
		delete(g.executions, key)
		g.mu.Unlock()

		return res, err
	}

	g.mu.Unlock()

	<-exn.done

	return exn.res, exn.err
}
