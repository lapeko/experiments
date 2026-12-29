package main

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Implement a function that executes multiple tasks concurrently. Each task returns a map of counters. Combine these maps into a single map by summing values with matching keys.
// Requirements
// - Execute all tasks concurrently.
// - Aggregate results by summing values for identical keys.
// - If any task fails, cancel the remaining tasks. Parent context cancellation must propagate to all tasks.
// - Wait for all started tasks to finish before returning.
// - Return the aggregated map and nil on success; return nil and the first task error on failure, or nil and ctx.Err() if the parent context is cancelled and no task returned an error.

func aggregate(
	ctx context.Context,
	tasks []func(context.Context) (map[string]int, error),
) (map[string]int, error) {
	mu := new(sync.Mutex)
	result := make(map[string]int)
	g, gCtx := errgroup.WithContext(ctx)

	for _, t := range tasks {
		g.Go(func() error {
			m, err := t(gCtx)
			if err == nil {
				mu.Lock()
				for k, v := range m {
					result[k] += v
				}
				mu.Unlock()
			}
			return err
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return result, nil
}
