package main

import (
	"fmt"
	"slices"
)

func Batch(nums []int, size int) [][]int {
	return slices.Collect(slices.Chunk(nums, size))
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7}

	batches := Batch(nums, 3)

	fmt.Println(batches) // [[1 2 3] [4 5 6] [7]]

	batches[0][0] = 100
	fmt.Println(nums) // [100 2 3 4 5 6 7]

	batches[0] = append(batches[0], 999)

	fmt.Println(batches) // [[100 2 3 999] [4 5 6] [7]]
	fmt.Println(nums)    // [100 2 3 4 5 6 7]

	fmt.Println(Batch([]int{1, 2}, 5)) // [[1 2]]
	fmt.Println(Batch([]int{}, 3))     // []
}
