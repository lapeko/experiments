package main

import (
	"fmt"
	"iter"
	"slices"
)

// Your Filter implementation.
func filterSeq(seq iter.Seq[int], filter func(int) bool) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := range seq {
			if filter(n) && !yield(n) {
				return
			}
		}
	}
}

// Your Map implementation.
func mapSeq(seq iter.Seq[int], fn func(int) int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := range seq {
			if !yield(fn(n)) {
				return
			}
		}
	}
}

// Your Take implementation.
func takeSeq(seq iter.Seq[int], limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if limit <= 0 {
			return
		}
		for n := range seq {
			limit--
			if !yield(n) || limit <= 0 {
				return
			}
		}
	}
}

// Implement Process here.
func Process(seq iter.Seq[int], limit int) []int {
	seq = filterSeq(seq, func(n int) bool { return n%2 == 0 })
	seq = mapSeq(seq, func(n int) int { return n * n })
	return slices.Collect(takeSeq(seq, limit))
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}

	fmt.Println(Process(slices.Values(nums), 3))
	// [4 16 36]

	fmt.Println(Process(slices.Values(nums), 10))
	// [4 16 36 64]

	fmt.Println(Process(slices.Values(nums), 0))
	// []

	source := func(yield func(int) bool) {
		defer fmt.Println("Closed")

		for i := 1; i <= 100; i++ {
			fmt.Println("Produced:", i)
			if !yield(i) {
				return
			}
		}
	}

	fmt.Println(Process(source, 2))
	// Produced: 1
	// Produced: 2
	// Produced: 3
	// Produced: 4
	// Closed
	// [4 16]
}
