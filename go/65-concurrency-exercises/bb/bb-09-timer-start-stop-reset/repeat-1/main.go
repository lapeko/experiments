package main

import (
	"context"
	"time"
)

func monitor(
	ctx context.Context,
	activity <-chan struct{},
	timeout time.Duration,
	onTimeout func(),
) {
	go func() {
		timer := time.NewTimer(timeout)
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				onTimeout()
			case _, ok := <-activity:
				if !ok {
					return
				}
				timer.Reset(timeout)
			}
		}
	}()
}
