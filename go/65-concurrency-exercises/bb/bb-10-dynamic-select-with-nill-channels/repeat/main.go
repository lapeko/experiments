package main

import "context"

func worker(
	ctx context.Context,
	input <-chan int,
	control <-chan bool,
) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		originInput := input

		for {
			select {
			case <-ctx.Done():
				return
			case active, ok := <-control:
				if !ok {
					control = nil
				} else {
					if active {
						input = originInput
					} else {
						input = nil
					}
				}
			case n, ok := <-input:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- n:
				}
			}
		}
	}()

	return out
}
