package main

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Problem statement
// Implement a function that fetches data for multiple IDs concurrently and collects results in the order they become available, rather than in input order.
// Requirements
// - Execute all fetch operations concurrently.
// - Collect successful results in completion order.
// - If any fetch fails or the parent context is cancelled, cancel remaining operations and discard all results.
// - Wait for all started operations to finish before returning.
// Use the errgroup package. All fetch operations respect context cancellation.

func fetchAll(
	ctx context.Context,
	ids []int,
	fetch func(context.Context, int) (string, error),
) ([]string, error) {
	g, gCtx := errgroup.WithContext(ctx)
	ch := make(chan string)

	for _, id := range ids {
		g.Go(func() error {
			r, e := fetch(gCtx, id)
			ch <- r
			return e
		})
	}

	var resultsWg sync.WaitGroup
	results := make([]string, 0)

	resultsWg.Go(func() {
		for res := range ch {
			results = append(results, res)
		}
	})

	err := g.Wait()
	close(ch)

	resultsWg.Wait()

	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return results, nil
}
