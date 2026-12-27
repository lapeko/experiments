package main

import (
	"fmt"
	"slices"
)

func Range(start, end int) func(yield func(int) bool) {
	return func(yield func(int) bool) {
		for i := start; i < end; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for n := range Range(2, 6) {
		fmt.Println(n)
	}
	// 2 3 4 5 (one per line)

	fmt.Println(slices.Collect(Range(1, 4)))  // [1 2 3]
	fmt.Println(slices.Collect(Range(-2, 2))) // [-2 -1 0 1]
	fmt.Println(slices.Collect(Range(5, 5)))  // []
	fmt.Println(slices.Collect(Range(7, 3)))  // []

	seq := Range(0, 3)

	fmt.Println(slices.Collect(seq)) // [0 1 2]
	fmt.Println(slices.Collect(seq)) // [0 1 2]

	for n := range Range(1, 100) {
		fmt.Println(n)
		if n == 3 {
			break
		}
	}
	// 1 2 3 (one per line)
}
