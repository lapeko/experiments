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
		t := time.NewTimer(timeout)
		defer t.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-activity:
				if ok {
					t.Reset(timeout)
				} else {
					return
				}
			case <-t.C:
				onTimeout()
			}
		}
	}()
}

func main() {

}
