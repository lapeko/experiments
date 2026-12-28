package main

import "fmt"

func Update(nums []int, value int) []int {
	nums = append(nums, value)
	nums[0] = 100
	return nums
}

func main() {
	a := []int{1, 2, 3}
	fmt.Println(Update(a, 4)) // [100 2 3 4]

	b := make([]int, 3, 10)
	copy(b, []int{1, 2, 3})
	fmt.Println(Update(b, 4)) // [100 2 3 4]

	c := []int{42}
	fmt.Println(Update(c, 5)) // [100 5]
}
