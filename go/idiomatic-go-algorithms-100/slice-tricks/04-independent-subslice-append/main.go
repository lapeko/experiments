package main

import (
	"fmt"
)

func Split(nums []int, index int) ([]int, []int) {
	return nums[:index:index], nums[index:len(nums):len(nums)]
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	left, right := Split(nums, 2)

	fmt.Println(left)  // [1 2]
	fmt.Println(right) // [3 4 5]

	left[0] = 100
	right[0] = 200

	fmt.Println(nums) // [100 2 200 4 5]

	left = append(left, 999)

	fmt.Println(left)  // [100 2 999]
	fmt.Println(right) // [200 4 5]
	fmt.Println(nums)  // [100 2 200 4 5]
}
