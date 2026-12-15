package main

import (
	"context"
	"errors"
	"sync"
)

var ErrAllFailed = errors.New("all operations failed")

func firstSuccessful(
	ctx context.Context,
	operations []func(context.Context) (int, error),
) (int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg        sync.WaitGroup
		once      sync.Once
		successCh = make(chan int, 1)
	)

	for _, op := range operations {
		wg.Go(func() {
			v, err := op(ctx)
			if err == nil {
				once.Do(func() {
					successCh <- v
				})
			}
		})
	}

	go func() {
		wg.Wait()
		close(successCh)
	}()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case v, ok := <-successCh:
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if !ok {
			return 0, ErrAllFailed
		}
		cancel()
		return v, nil
	}
}
