package main

import (
	"fmt"
)

func RemoveElement(nums []int, target int) []int {
	res := nums[:0]
	for _, n := range nums {
		if n != target {
			res = append(res, n)
		}
	}
	return res
}

func main() {
	fmt.Println(RemoveElement([]int{3, 2, 2, 3}, 3))    // [2 2]
	fmt.Println(RemoveElement([]int{1, 2, 3, 2, 4}, 2)) // [1 3 4]
	fmt.Println(RemoveElement([]int{1, 1, 1}, 1))       // []
	fmt.Println(RemoveElement([]int{1, 2, 3}, 4))       // [1 2 3]
	fmt.Println(RemoveElement([]int{}, 1))              // []
}
