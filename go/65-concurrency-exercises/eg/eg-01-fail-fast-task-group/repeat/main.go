package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func runAll(
	ctx context.Context,
	tasks []func(context.Context) error,
) error {
	g, gCtx := errgroup.WithContext(ctx)

	for _, t := range tasks {
		g.Go(func() error {
			return t(gCtx)
		})
	}

	if e := g.Wait(); e != nil {
		return e
	}

	return ctx.Err()
}
