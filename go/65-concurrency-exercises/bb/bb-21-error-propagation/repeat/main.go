package main

import (
	"context"
	"sync"
)

func runAll(
	ctx context.Context,
	tasks []func(context.Context) error,
) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		err  error
		wg   sync.WaitGroup
		once sync.Once
	)

	for _, t := range tasks {
		wg.Go(func() {
			if e := t(ctx); e != nil {
				once.Do(func() {
					err = e
					cancel()
				})
			}
		})
	}

	wg.Wait()

	if err != nil {
		return err
	}
	return ctx.Err()
}
