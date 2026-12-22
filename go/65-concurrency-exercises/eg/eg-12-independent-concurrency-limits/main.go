package main

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

func runGroups(
	ctx context.Context,
	tasksA, tasksB []func(context.Context) error,
	limitA, limitB int,
) (error, error) {
	var wg sync.WaitGroup
	g1, g1Ctx := errgroup.WithContext(ctx)
	g1.SetLimit(limitA)
	g2, g2Ctx := errgroup.WithContext(ctx)
	g2.SetLimit(limitB)

	wg.Go(func() {
		for _, t := range tasksA {
			g1.Go(func() error {
				return t(g1Ctx)
			})
		}
	})

	wg.Go(func() {
		for _, t := range tasksB {
			g2.Go(func() error {
				return t(g2Ctx)
			})
		}
	})

	wg.Wait()
	err1 := g1.Wait()
	err2 := g2.Wait()

	return err1, err2
}
