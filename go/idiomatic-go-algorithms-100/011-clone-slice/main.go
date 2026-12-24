package main

import (
	"fmt"
	"slices"
)

func CloneCopy(nums []int) []int {
	cp := make([]int, len(nums))
	copy(cp, nums)
	return cp
}

func CloneAppend(nums []int) []int {
	return append([]int{}, nums...)
}

func CloneSlices(nums []int) []int {
	return slices.Clone(nums)
}

func main() {
	nums := []int{1, 2, 3}

	a := CloneCopy(nums)
	b := CloneAppend(nums)
	c := CloneSlices(nums)

	a[0] = 100
	b[1] = 200
	c[2] = 300

	fmt.Println(nums) // [1 2 3]
	fmt.Println(a)    // [100 2 3]
	fmt.Println(b)    // [1 200 3]
	fmt.Println(c)    // [1 2 300]

	fmt.Println(CloneCopy([]int{}))   // []
	fmt.Println(CloneAppend([]int{})) // []
	fmt.Println(CloneSlices([]int{})) // []
}
