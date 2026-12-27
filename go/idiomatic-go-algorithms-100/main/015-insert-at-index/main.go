package main

import (
	"fmt"
	"slices"
)

func InsertAt(nums []int, index, value int) []int {
	return slices.Insert(nums, index, value)
}

func main() {
	fmt.Println(InsertAt([]int{1, 2, 4}, 2, 3)) // [1 2 3 4]
	fmt.Println(InsertAt([]int{2, 3}, 0, 1))    // [1 2 3]
	fmt.Println(InsertAt([]int{1, 2}, 2, 3))    // [1 2 3]
	fmt.Println(InsertAt([]int{}, 0, 42))       // [42]
}
