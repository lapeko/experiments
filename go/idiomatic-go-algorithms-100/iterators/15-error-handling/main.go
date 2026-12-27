package main

import (
	"errors"
	"fmt"
	"iter"
)

var ErrRead = errors.New("read failed")

func Source(failAt int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		defer fmt.Println("Closed")

		for i := 1; i <= 5; i++ {
			if i == failAt {
				if !yield(0, ErrRead) {
					return
				}
				continue
			}

			if !yield(i, nil) {
				return
			}
		}
	}
}

// Implement CollectUntilError here.
func CollectUntilError(seq iter.Seq2[int, error]) ([]int, error) {
	res := []int{}

	for v, err := range seq {
		if err != nil {
			return res, err
		}
		res = append(res, v)
	}

	return res, nil
}

func main() {
	values, err := CollectUntilError(Source(3))

	fmt.Println(values)                  // [1 2]
	fmt.Println(errors.Is(err, ErrRead)) // true

	values, err = CollectUntilError(Source(1))

	fmt.Println(values)                  // []
	fmt.Println(errors.Is(err, ErrRead)) // true

	values, err = CollectUntilError(Source(-1))

	fmt.Println(values) // [1 2 3 4 5]
	fmt.Println(err)    // <nil>
}
