package main

import "context"

func worker(ctx context.Context, input <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case in, ok := <-input:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- in * 2:
				}
			}
		}
	}()

	return out
}

func main() {

}
