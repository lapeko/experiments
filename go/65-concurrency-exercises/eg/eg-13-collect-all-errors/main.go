package main

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func collectErrors(
	ctx context.Context,
	tasks []func(context.Context) error,
) ([]error, error) {
	var (
		g      errgroup.Group
		errors = make([]error, len(tasks))
	)

	for i, t := range tasks {
		g.Go(func() error {
			errors[i] = t(ctx)
			return nil
		})
	}

	g.Wait()

	i := 0
	for _, err := range errors {
		if err != nil {
			errors[i] = err
			i++
		}
	}
	errors = errors[:i]

	return errors, ctx.Err()
}
