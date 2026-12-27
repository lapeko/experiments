package main

import (
	"context"
	"time"

	"golang.org/x/sync/errgroup"
)

// Problem statement
// Implement a function that executes multiple tasks concurrently within a single shared time budget.
// Requirements
// - Run all tasks concurrently. The timeout applies to the entire group, not to individual tasks.
// - Cancel remaining tasks if any task fails, the timeout expires, or the parent context is cancelled.
// - Wait for all tasks to finish.
// - Return the first reported task error, otherwise the context error if cancelled or timed out, otherwise nil.

func runWithTimeout(
	ctx context.Context,
	timeout time.Duration,
	tasks []func(context.Context) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	g, gctx := errgroup.WithContext(ctx)

	for _, task := range tasks {
		g.Go(func() error {
			return task(gctx)
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	return ctx.Err()
}
