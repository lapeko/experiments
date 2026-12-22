package main

import (
	"context"
	"time"

	"golang.org/x/sync/errgroup"
)

func runWithTimeouts(
	ctx context.Context,
	timeout time.Duration,
	tasks []func(context.Context) error,
) error {
	g, gCtx := errgroup.WithContext(ctx)

	for _, t := range tasks {
		g.Go(func() error {
			lctx, cancel := context.WithTimeout(gCtx, timeout)
			defer cancel()

			e := t(lctx)

			if lctx.Err() != nil && gCtx.Err() == nil {
				return context.DeadlineExceeded
			}

			return e
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	return ctx.Err()
}
