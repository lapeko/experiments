package main

import (
	"fmt"
	"sync"
	"time"
)

// Task
// Implement a concurrent equivalent of the map operation that preserves the original order of elements.
//
// 	Requirements
// 	- Process input elements concurrently using up to workers goroutines for transformation.
// 	- Apply fn exactly once to every element.
// 	- Preserve the original order of elements in the result.
// 	- Handle empty input and workers > len(input).
// 	- No data races, deadlocks or goroutine leaks.
// 	Assumptions
// 	- workers >= 1.
// 	- fn is safe for concurrent calls.

type inChanItem struct {
	i int
	v int
}

func ConcurrentMap(
	input []int,
	workers int,
	fn func(int) int,
) []int {
	res := make([]int, len(input))
	in := make(chan inChanItem)
	var wg sync.WaitGroup

	go func() {
		defer close(in)

		for i, n := range input {
			in <- inChanItem{i: i, v: n}
		}
	}()

	for range min(workers, len(input)) {
		wg.Go(func() {
			for item := range in {
				res[item.i] = fn(item.v)
			}
		})
	}

	wg.Wait()

	return res
}

func main() {
	square := func(n int) int {
		return n * n
	}

	fmt.Println(ConcurrentMap([]int{1, 2, 3, 4, 5}, 3, square)) // [1 4 9 16 25]
	fmt.Println(ConcurrentMap([]int{2, 3}, 10, square))         // [4 9]
	fmt.Println(ConcurrentMap(nil, 4, square))                  // []
	fmt.Println(ConcurrentMap([]int{-3, 0, 2}, 1, square))      // [9 0 4]
	fmt.Println(ConcurrentMap([]int{3, 1, 2}, 3, func(n int) int {
		time.Sleep(time.Duration(n) * 100 * time.Millisecond)
		return n * 10
	})) // [30 10 20]
}
