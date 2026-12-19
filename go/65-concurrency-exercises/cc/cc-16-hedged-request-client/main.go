package main

import (
	"context"
	"errors"
	"time"
)

var ErrAllFailed = errors.New("all requests failed")

func hedgedRequest(
	ctx context.Context,
	delay time.Duration,
	primary func(context.Context) (string, error),
	backup func(context.Context) (string, error),
) (string, error) {
	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		r1, r2 = request(childCtx, 0, primary), request(childCtx, delay, backup)
		res    *string
	)

	for r1 != nil || r2 != nil {
		select {
		case r := <-r1:
			if r.err == nil {
				cancel()
				if res == nil {
					res = &r.val
				}
			}
			r1 = nil
		case r := <-r2:
			if r.err == nil {
				cancel()
				if res == nil {
					res = &r.val
				}
			}
			r2 = nil
		}
	}

	if res != nil {
		return *res, nil
	}

	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	return "", ErrAllFailed
}

type response struct {
	val string
	err error
}

func request(
	ctx context.Context,
	delay time.Duration,
	fn func(context.Context) (string, error),
) <-chan response {
	out := make(chan response, 1)

	go func() {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			out <- response{err: ctx.Err()}
		case <-timer.C:
			val, err := fn(ctx)
			out <- response{val: val, err: err}
		}
	}()

	return out
}
