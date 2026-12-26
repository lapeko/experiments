package main

import (
	"context"
	"fmt"
	"time"
)

// Task
// Implement a function that simulates work for a specified duration and supports context cancellation.
//
// Requirements
// - Simulate work for the specified duration.
// - Return nil if the work completes successfully.
// - Return ctx.Err() if the context is cancelled before completion.
// - No goroutine leaks.

func DoWork(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	// Successful completion
	fmt.Println(DoWork(
		context.Background(),
		100*time.Millisecond,
	)) // nil

	// Deadline exceeded
	ctx1, cancel1 := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel1()

	fmt.Println(DoWork(
		ctx1,
		500*time.Millisecond,
	)) // context deadline exceeded

	// Cancellation during execution
	ctx2, cancel2 := context.WithCancel(context.Background())

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel2()
	}()

	fmt.Println(DoWork(
		ctx2,
		time.Second,
	)) // context canceled

	// Already cancelled context
	ctx3, cancel3 := context.WithCancel(context.Background())
	cancel3()

	fmt.Println(DoWork(
		ctx3,
		time.Second,
	)) // context canceled
}
