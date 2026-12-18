package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func runAvailable(
	ctx context.Context,
	tasks []func(context.Context) error,
	limit int,
) ([]int, error) {
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(limit)

	skiped := []int{}

	for i, t := range tasks {
		if gCtx.Err() != nil {
			break
		}
		if !g.TryGo(func() error { return t(gCtx) }) {
			skiped = append(skiped, i)
		}
	}

	if err := g.Wait(); err != nil {
		return skiped, err
	}

	return skiped, ctx.Err()
}
