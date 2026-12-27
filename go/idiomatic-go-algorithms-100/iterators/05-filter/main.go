package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Filter here.
func Filter[T any](iterator iter.Seq[T], filter func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range iterator {
			if filter(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}

	even := Filter(slices.Values(nums), func(n int) bool {
		return n%2 == 0
	})

	fmt.Println(slices.Collect(even))
	// [2 4 6]

	words := []string{"Go", "Python", "C", "Rust"}

	long := Filter(slices.Values(words), func(s string) bool {
		return len(s) > 2
	})

	fmt.Println(slices.Collect(long))
	// [Python Rust]

	for v := range even {
		fmt.Println(v)
		break
	}
	// 2
}
