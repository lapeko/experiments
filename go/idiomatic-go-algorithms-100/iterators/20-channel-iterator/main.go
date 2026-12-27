package main

import (
	"context"
	"fmt"
	"iter"
	"slices"
)

// Implement FromChannel here.
func FromChannel[T any](ctx context.Context, ch <-chan T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			select {
			case v, ok := <-ch:
				if !ok || !yield(v) {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}
}

func main() {
	ctx := context.Background()

	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	ch <- 30
	close(ch)

	fmt.Println(slices.Collect(FromChannel(ctx, ch)))
	// [10 20 30]

	words := make(chan string, 2)
	words <- "Go"
	words <- "Rust"
	close(words)

	fmt.Println(slices.Collect(FromChannel(ctx, words)))
	// [Go Rust]

	empty := make(chan int)
	close(empty)

	fmt.Println(slices.Collect(FromChannel(ctx, empty)))
	// []

	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()

	blocked := make(chan int)

	fmt.Println(slices.Collect(FromChannel(cancelCtx, blocked)))
	// []

	early := make(chan int, 3)
	early <- 1
	early <- 2
	early <- 3

	for v := range FromChannel(ctx, early) {
		fmt.Println(v)
		break
	}
	// 1

	fmt.Println(len(early)) // 2
}
