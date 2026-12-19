package main

import "context"

func worker(
	ctx context.Context,
	input <-chan int,
	control <-chan bool,
) <-chan int {
	out := make(chan int)
	inputOriginal := input

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				return
			case resume, ok := <-control:
				if ok {
					if resume {
						input = inputOriginal
					} else {
						input = nil
					}
				} else {
					control = nil
				}
			case in, ok := <-input:
				if !ok {
					return
				}
				if ctx.Err() != nil {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- in:
				}
			}
		}
	}()

	return out
}
