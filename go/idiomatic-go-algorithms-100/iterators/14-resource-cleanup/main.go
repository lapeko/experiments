package main

import (
	"fmt"
	"iter"
	"slices"
)

type Resource struct {
	values []int
}

func Open() *Resource {
	fmt.Println("Opened")
	return &Resource{
		values: []int{10, 20, 30},
	}
}

func (r *Resource) Close() {
	fmt.Println("Closed")
}

// Implement ReadValues here.
func ReadValues() iter.Seq[int] {
	return func(yield func(n int) bool) {
		r := Open()
		defer r.Close()

		for _, v := range r.values {
			if !yield(v) {
				return
			}
		}
	}
}

func main() {
	seq := ReadValues()

	fmt.Println("Iterator created")

	for v := range seq {
		fmt.Println(v)
		break
	}

	fmt.Println(slices.Collect(seq))
}
