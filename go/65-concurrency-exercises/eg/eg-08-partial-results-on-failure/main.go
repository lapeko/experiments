package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type Result struct {
	Index int
	Value string
}

func fetchPartial(
	ctx context.Context,
	ids []int,
	fetch func(context.Context, int) (string, error),
) ([]Result, error) {
	var (
		g, gCtx = errgroup.WithContext(ctx)
		tempRes = make([]*string, len(ids))
		res     = make([]Result, 0, len(ids))
	)

	for i, id := range ids {
		g.Go(func() error {
			val, e := fetch(gCtx, id)
			if e == nil {
				tempRes[i] = &val
			}
			return e
		})
	}

	err := g.Wait()

	for i, val := range tempRes {
		if val != nil {
			res = append(res, Result{Index: i, Value: *val})
		}
	}

	if err != nil {
		return res, err
	}

	return res, ctx.Err()
}
