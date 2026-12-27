package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Values here.
func Values[T any](values []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

func main() {
	fmt.Println(slices.Collect(Values([]int{1, 2, 3})))
	// [1 2 3]

	fmt.Println(slices.Collect(Values([]string{"Go", "Rust"})))
	// [Go Rust]

	fmt.Println(slices.Collect(Values([]bool{true, false})))
	// [true false]

	fmt.Println(slices.Collect(Values([]int{})))
	// []

	seq := Values([]int{10, 20, 30})

	for v := range seq {
		fmt.Println(v)
		if v == 20 {
			break
		}
	}
	// 10
	// 20

	fmt.Println(slices.Collect(seq))
	// [10 20 30]
}
