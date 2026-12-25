package main

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

func runTasks(
	ctx context.Context,
	tasks []func(context.Context) error,
	isFatal func(error) bool,
) ([]error, error) {
	var (
		g, gCtx = errgroup.WithContext(ctx)
		mu      sync.Mutex
		errors  = make([]error, 0)
	)

	for _, t := range tasks {
		g.Go(func() error {
			e := t(gCtx)
			if e == nil {
				return nil
			}
			if isFatal(e) {
				return e
			}
			mu.Lock()
			errors = append(errors, e)
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return errors, err
	}

	return errors, ctx.Err()
}
