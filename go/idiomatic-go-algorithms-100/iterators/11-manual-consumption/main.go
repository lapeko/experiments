package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement SumUntilNegative here.
func SumUntilNegative(seq iter.Seq[int]) int {
	sum := 0

	seq(func(v int) bool {
		if v < 0 {
			return false
		}
		sum += v
		return true
	})

	return sum
}

func main() {
	fmt.Println(SumUntilNegative(slices.Values([]int{1, 2, 3})))
	// 6

	fmt.Println(SumUntilNegative(slices.Values([]int{1, 2, -3, 4})))
	// 3

	fmt.Println(SumUntilNegative(slices.Values([]int{-1, 2, 3})))
	// 0

	fmt.Println(SumUntilNegative(slices.Values([]int{})))
	// 0

	source := func(yield func(int) bool) {
		defer fmt.Println("Resource released")

		for _, v := range []int{10, 20, -1, 30, 40} {
			fmt.Println("Produced:", v)

			if !yield(v) {
				return
			}
		}
	}

	fmt.Println(SumUntilNegative(source))

	// Produced: 10
	// Produced: 20
	// Produced: -1
	// Resource released
	// 30
}
