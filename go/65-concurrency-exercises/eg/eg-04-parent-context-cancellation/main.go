package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// Requirements
// - Run all tasks concurrently.
// - If the parent context is cancelled, cancellation must reach every task.
// - Wait for all tasks to finish before returning.
// - Return the parent context error if cancelled, otherwise nil.

func runTasks(
	ctx context.Context,
	tasks []func(context.Context),
) error {
	g, gCtx := errgroup.WithContext(ctx)

	for _, f := range tasks {
		g.Go(func() error {
			f(gCtx)
			return nil
		})
	}

	g.Wait()

	return ctx.Err()
}
