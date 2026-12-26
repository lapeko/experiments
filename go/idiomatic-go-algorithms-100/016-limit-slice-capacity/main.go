package main

import "fmt"

func LimitCapacity(nums []int, start, end int) []int {
	return nums[start:end:end]
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	res := LimitCapacity(nums, 1, 3)

	fmt.Println(res)      // [2 3]
	fmt.Println(len(res)) // 2
	fmt.Println(cap(res)) // 2

	res[0] = 20
	fmt.Println(nums) // [1 20 3 4 5]

	res = append(res, 99)
	fmt.Println(res)  // [20 3 99]
	fmt.Println(nums) // [1 20 3 4 5]
}
