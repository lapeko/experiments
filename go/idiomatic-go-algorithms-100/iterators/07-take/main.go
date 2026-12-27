package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Take here.
func Take[T any](iterator iter.Seq[T], limit int) iter.Seq[T] {
	return func(yield func(T) bool) {
		i := 0
		if limit <= 0 {
			return
		}
		for v := range iterator {
			if !yield(v) {
				return
			}
			i++
			if i == limit {
				return
			}
		}
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	fmt.Println(slices.Collect(Take(slices.Values(nums), 3)))
	// [1 2 3]

	fmt.Println(slices.Collect(Take(slices.Values(nums), 10)))
	// [1 2 3 4 5]

	fmt.Println(slices.Collect(Take(slices.Values(nums), 0)))
	// []

	words := []string{"Go", "Python", "Rust"}

	fmt.Println(slices.Collect(Take(slices.Values(words), 2)))
	// [Go Python]

	source := func(yield func(int) bool) {
		for i := 1; i <= 5; i++ {
			fmt.Println("Produced:", i)
			if !yield(i) {
				return
			}
		}
	}

	fmt.Println(slices.Collect(Take(source, 2)))
	// Produced: 1
	// Produced: 2
	// [1 2]

	for v := range Take(source, 5) {
		fmt.Println(v)
		break
	}
	// Produced: 1
	// 1
}
