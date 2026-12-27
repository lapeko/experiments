package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Equal here.
func Equal[T comparable](a, b iter.Seq[T]) bool {
	aNext, aStop := iter.Pull(a)
	bNext, bStop := iter.Pull(b)
	defer aStop()
	defer bStop()

	for {
		aV, aOk := aNext()
		bV, bOk := bNext()

		if !aOk || !bOk {
			return aOk == bOk
		}

		if aV != bV {
			return false
		}
	}
}

func main() {
	a := slices.Values([]int{1, 2, 3})
	b := slices.Values([]int{1, 2, 3})
	c := slices.Values([]int{1, 2, 4})
	d := slices.Values([]int{1, 2})
	e := slices.Values([]int{})

	fmt.Println(Equal(a, b)) // true
	fmt.Println(Equal(a, c)) // false
	fmt.Println(Equal(a, d)) // false
	fmt.Println(Equal(d, a)) // false
	fmt.Println(Equal(e, e)) // true
	fmt.Println(Equal(a, e)) // false

	x := slices.Values([]string{"Go", "Rust"})
	y := slices.Values([]string{"Go", "Rust"})

	fmt.Println(Equal(x, y)) // true
}
