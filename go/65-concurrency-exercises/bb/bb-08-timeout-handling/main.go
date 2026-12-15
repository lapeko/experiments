package main

import (
	"context"
	"time"
)

type result struct {
	value int
	err   error
}

func executeWithTimeout(
	ctx context.Context,
	timeout time.Duration,
	operation func(context.Context) (int, error),
) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	out := make(chan result, 1)

	go func() {
		v, e := operation(ctx)
		out <- result{value: v, err: e}
	}()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case r := <-out:
		return r.value, r.err
	}
}

func main() {

}
