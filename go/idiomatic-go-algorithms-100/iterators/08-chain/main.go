package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Chain here.
func Chain[T any](iterators ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, iterator := range iterators {
			for v := range iterator {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func main() {
	a := slices.Values([]int{1, 2})
	b := slices.Values([]int{3, 4})
	c := slices.Values([]int{5, 6})

	fmt.Println(slices.Collect(Chain(a, b, c)))
	// [1 2 3 4 5 6]

	fmt.Println(slices.Collect(Chain(a, slices.Values([]int{}), b)))
	// [1 2 3 4]

	fmt.Println(slices.Collect(Chain[int]()))
	// []

	words := Chain(
		slices.Values([]string{"Go", "Python"}),
		slices.Values([]string{"Rust", "C"}),
	)

	fmt.Println(slices.Collect(words))
	// [Go Python Rust C]

	for v := range Chain(a, b, c) {
		fmt.Println(v)
		if v == 3 {
			break
		}
	}
	// 1 2 3
}
