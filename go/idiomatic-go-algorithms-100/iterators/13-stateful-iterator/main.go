package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement StatefulRange here.
func StatefulRange(a, b int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for ; a < b; a++ {
			if !yield(a) {
				a++
				return
			}
		}
	}
}

func main() {
	seq := StatefulRange(1, 7)

	for v := range seq {
		fmt.Println(v)
		if v == 2 {
			break
		}
	}
	// 1
	// 2

	for v := range seq {
		fmt.Println(v)
		if v == 4 {
			break
		}
	}
	// 3
	// 4

	fmt.Println(slices.Collect(seq)) // [5 6]
	fmt.Println(slices.Collect(seq)) // []

	a := StatefulRange(1, 4)
	b := StatefulRange(1, 4)

	for v := range a {
		fmt.Println(v)
		break
	}
	// 1

	fmt.Println(slices.Collect(a)) // [2 3]
	fmt.Println(slices.Collect(b)) // [1 2 3]
}
