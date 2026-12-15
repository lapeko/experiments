package main

import (
	"context"
	"time"
)

func runPeriodic(
	ctx context.Context,
	interval time.Duration,
	task func(),
) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				task()
			}
		}
	}()
}

func main() {

}
