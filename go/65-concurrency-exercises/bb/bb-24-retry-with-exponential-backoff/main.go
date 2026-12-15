package main

import (
	"context"
	"time"
)

func retry(
	ctx context.Context,
	maxAttempts int,
	initialDelay time.Duration,
	maxDelay time.Duration,
	operation func(context.Context) error,
) error {
	var (
		delay   = initialDelay
		lastErr error
	)

	for attempt := range maxAttempts {
		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = operation(ctx)
		if lastErr == nil {
			return nil
		}

		if attempt+1 == maxAttempts {
			break
		}

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		delay = min(maxDelay, 2*delay)
	}

	return lastErr
}
