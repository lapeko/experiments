package main

import (
	"fmt"
)

//	func Branch(nums []int, x, y int) ([]int, []int) {
//		return append(slices.Clip(nums), x), append(slices.Clip(nums), y)
//	}
func Branch(nums []int, x, y int) ([]int, []int) {
	size := len(nums)
	return append(nums[:size:size], x), append(nums[:size:size], y)
}

func main() {
	a := make([]int, 3, 10)
	a[0], a[1], a[2] = 1, 2, 3

	b, c := Branch(a, 4, 5)

	fmt.Println(a) // [1 2 3]
	fmt.Println(b) // [1 2 3 4]
	fmt.Println(c) // [1 2 3 5]

	b[0] = 100
	c[1] = 200

	fmt.Println(a) // [1 2 3]
	fmt.Println(b) // [100 2 3 4]
	fmt.Println(c) // [1 200 3 5]
}
