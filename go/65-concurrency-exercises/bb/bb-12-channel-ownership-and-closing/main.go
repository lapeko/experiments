package main

import (
	"context"
	"sync"
)

func generate(
	ctx context.Context,
	producers int,
	count int,
) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for range producers {
		wg.Go(func() {
			for i := range count {
				select {
				case <-ctx.Done():
					return
				case out <- i:
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {

}
