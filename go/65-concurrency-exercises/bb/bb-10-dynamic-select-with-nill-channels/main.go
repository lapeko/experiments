package main

import "context"

func processor(
	ctx context.Context,
	input <-chan int,
	control <-chan bool,
) <-chan int {
	out := make(chan int)
	in := input

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				return
			case c, ok := <-control:
				if !ok {
					control = nil
					continue
				}
				if c {
					in = input
				} else {
					in = nil
				}
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- v:
				}
			}
		}
	}()

	return out
}
