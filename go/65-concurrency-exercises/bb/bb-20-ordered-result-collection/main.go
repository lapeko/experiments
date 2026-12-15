package main

import "sync"

func transformAll(
	input []int,
	transform func(int) int,
) []int {
	var wg sync.WaitGroup

	res := make([]int, len(input))
	for i, inpt := range input {
		wg.Go(func() {
			res[i] = transform(inpt)
		})
	}

	wg.Wait()

	return res
}
