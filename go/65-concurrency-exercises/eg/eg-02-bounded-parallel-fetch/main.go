package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func FetchAll(
	ctx context.Context,
	ids []int,
	limit int,
	fetch func(context.Context, int) (string, error),
) ([]string, error) {
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(limit)

	res := make([]string, len(ids))

	for i, id := range ids {
		g.Go(func() error {
			if gCtx.Err() != nil {
				return nil
			}
			r, err := fetch(gCtx, id)
			if err == nil {
				res[i] = r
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

	return res, nil
}
