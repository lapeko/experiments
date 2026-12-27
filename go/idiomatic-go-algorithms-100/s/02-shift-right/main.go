package main

import "fmt"

func ShiftRight(nums []int, k int) {
	copy(nums[k:], nums)
	clear(nums[:k])
}

func main() {
	a := []int{1, 2, 3, 4, 5}
	ShiftRight(a, 2)
	fmt.Println(a) // [0 0 1 2 3]

	b := []int{1, 2, 3}
	ShiftRight(b, 1)
	fmt.Println(b) // [0 1 2]

	c := []int{1, 2, 3}
	ShiftRight(c, 3)
	fmt.Println(c) // [0 0 0]

	d := []int{1, 2, 3}
	ShiftRight(d, 0)
	fmt.Println(d) // [1 2 3]
}
