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
		once sync.Once
		wg   sync.WaitGroup
		err  error
	)

	for _, t := range tasks {
		wg.Go(func() {
			if e := t(ctx); e != nil {
				once.Do(func() {
					cancel()
					err = e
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
