package main

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
)

// Implement Map here.
func Map[T, K any](iterator iter.Seq[T], f func(v T) K) iter.Seq[K] {
	return func(yield func(K) bool) {
		for i := range iterator {
			if !yield(f(i)) {
				return
			}
		}
	}
}

func main() {
	nums := []int{1, 2, 3}

	doubled := Map(slices.Values(nums), func(n int) int {
		return n * 2
	})

	fmt.Println(slices.Collect(doubled))
	// [2 4 6]

	words := []string{"Go", "Python", "Rust"}

	lengths := Map(slices.Values(words), func(s string) int {
		return len(s)
	})

	fmt.Println(slices.Collect(lengths))
	// [2 6 4]

	strs := Map(slices.Values(nums), strconv.Itoa)

	fmt.Println(slices.Collect(strs))
	// [1 2 3]

	for v := range doubled {
		fmt.Println(v)
		break
	}
	// 2
}
