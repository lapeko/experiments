package main

import "sync"

func transformAll(
	input []int,
	transform func(int) int,
) []int {
	output := make([]int, len(input))
	var wg sync.WaitGroup

	for i, val := range input {
		wg.Go(func() {
			output[i] = transform(val)
		})
	}

	wg.Wait()

	return output
}
