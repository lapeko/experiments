package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Chunk here.
func Chunk[T any](iterator iter.Seq[T], size int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		chunk := make([]T, 0, size)

		for v := range iterator {
			chunk = append(chunk, v)
			if len(chunk) == size {
				if !yield(chunk) {
					return
				}
				chunk = make([]T, 0, size)
			}
		}

		if len(chunk) > 0 {
			yield(chunk)
		}
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7}

	batches := Chunk(slices.Values(nums), 3)

	fmt.Println(slices.Collect(batches))
	// [[1 2 3] [4 5 6] [7]]

	fmt.Println(slices.Collect(Chunk(slices.Values(nums), 2)))
	// [[1 2] [3 4] [5 6] [7]]

	fmt.Println(slices.Collect(Chunk(slices.Values(nums), 10)))
	// [[1 2 3 4 5 6 7]]

	fmt.Println(slices.Collect(Chunk(slices.Values([]int{}), 3)))
	// []

	words := []string{"Go", "Python", "Rust"}

	fmt.Println(slices.Collect(Chunk(slices.Values(words), 2)))
	// [[Go Python] [Rust]]

	for batch := range Chunk(slices.Values(nums), 2) {
		fmt.Println(batch)
		break
	}
	// [1 2]
}
