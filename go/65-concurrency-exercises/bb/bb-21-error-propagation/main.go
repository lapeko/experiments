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
			e := t(ctx)
			if e != nil {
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
