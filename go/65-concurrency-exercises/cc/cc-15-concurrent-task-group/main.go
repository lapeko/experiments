package main

import (
	"context"
	"sync"
)

// Requirements
// - Go(task) starts a task. If limit tasks are already running, it blocks until a slot becomes available.
// - The first task error cancels the shared context passed to all tasks.
// - Wait() waits for all submitted tasks to finish and returns the first task error, or nil if all tasks succeeded.
// Do not use the errgroup package.
//
// Assume limit > 0, tasks respect context cancellation, and all Go() calls finish before Wait() is called.

type Group struct {
	ctx            context.Context
	wg             sync.WaitGroup
	ctxCancelCause context.CancelCauseFunc
	semaphore      chan struct{}
}

func NewGroup(limit int) *Group {
	ctx, cancel := context.WithCancelCause(context.Background())

	return &Group{
		ctx:            ctx,
		ctxCancelCause: cancel,
		semaphore:      make(chan struct{}, limit),
	}
}

func (g *Group) Go(task func(context.Context) error) {
	g.semaphore <- struct{}{}
	g.wg.Go(func() {
		if err := task(g.ctx); err != nil {
			g.ctxCancelCause(err)
		}
		<-g.semaphore
	})
}

func (g *Group) Wait() error {
	g.wg.Wait()
	return context.Cause(g.ctx)
}
