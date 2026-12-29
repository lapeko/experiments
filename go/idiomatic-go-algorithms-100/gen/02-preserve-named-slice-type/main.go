package main

import (
	"fmt"
	"slices"
)

// Implement a generic Filter function that preserves the concrete type of the input slice.
//
// Requirements
// - Support slices of any element type.
// - Support user-defined slice types.
// - Preserve the original slice type in the return value.
// - Preserve element order.
// - Do not modify the input slice.

type Scores []int

func (s Scores) Total() int {
	total := 0
	for _, v := range s {
		total += v
	}
	return total
}

// Implement Filter here.
func Filter[S ~[]E, E any](slice S, fn func(E) bool) S {
	return slices.DeleteFunc(slices.Clone(slice), func(e E) bool {
		return !fn(e)
	})
}

func main() {
	scores := Scores{10, 20, 30, 40}

	filtered := Filter(scores, func(n int) bool {
		return n >= 20
	})

	fmt.Println(filtered)         // [20 30 40]
	fmt.Println(filtered.Total()) // 90
	fmt.Println(scores)           // [10 20 30 40]

	fmt.Println(Filter([]int{1, 2, 3, 4}, func(n int) bool {
		return n%2 == 0
	})) // [2 4]

	fmt.Println(Filter([]string{"go", "rust", "python"}, func(s string) bool {
		return len(s) > 2
	})) // [rust python]
}
