package main

import (
	"context"
	"sync"
	"time"
)

func runWorkers(
	ctx context.Context,
	workers int,
	work func(workerID int),
) {
	if workers < 1 {
		return
	}

	var wg sync.WaitGroup

	for id := range workers {
		wg.Go(func() {
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					work(id)
				}
			}
		})
	}

	wg.Wait()
}

func main() {

}
