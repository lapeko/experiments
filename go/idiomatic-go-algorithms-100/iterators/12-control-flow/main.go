package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement CollectPositive here.
func CollectPositive(seq iter.Seq[int]) []int {
	res := []int{}

	seq(func(n int) bool {
		if n == 0 {
			return false
		}
		if n > 0 {
			res = append(res, n)
		}
		return true
	})

	return res
}

func main() {
	fmt.Println(CollectPositive(slices.Values([]int{1, -2, 3, 0, 5})))
	// [1 3]

	fmt.Println(CollectPositive(slices.Values([]int{-1, -2, 4, 5})))
	// [4 5]

	fmt.Println(CollectPositive(slices.Values([]int{0, 1, 2})))
	// []

	fmt.Println(CollectPositive(slices.Values([]int{})))
	// []

	source := func(yield func(int) bool) {
		for _, v := range []int{1, -2, 3, 0, 5} {
			fmt.Println("Produced:", v)
			if !yield(v) {
				return
			}
		}
	}

	fmt.Println(CollectPositive(source))
	// Produced: 1
	// Produced: -2
	// Produced: 3
	// Produced: 0
	// [1 3]
}
