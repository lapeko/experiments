package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement a generic function that appends all elements of an iterator to an existing slice.
//
// Requirements
// - Preserve existing elements and their order.
// - Append elements in iteration order.
// - Reuse the backing array when sufficient capacity is available.
// - Do not create intermediate slices.
// - Do not use explicit loops.

// Implement Extend here.
func Extend[T any](s []T, iterator iter.Seq[T]) []T {
	return slices.AppendSeq(s, iterator)
}

func main() {
	a := make([]int, 2, 10)
	a[0], a[1] = 1, 2

	b := Extend(a, slices.Values([]int{3, 4, 5}))

	fmt.Println(b) // [1 2 3 4 5]

	fmt.Println(&a[0] == &b[0]) // true

	fmt.Println(Extend([]int{1, 2}, slices.Values([]int{})))
	// [1 2]

	fmt.Println(Extend(
		[]string{"Go"},
		slices.Values([]string{"Rust", "Python"}),
	))
	// [Go Rust Python]
}
