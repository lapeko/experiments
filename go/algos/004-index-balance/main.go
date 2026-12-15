package main

import "fmt"

func findBalanceIndex(nums []int) int {
	index := -1

	if len(nums) == 0 {
		return index
	}

	totalSum := 0
	for _, n := range nums {
		totalSum += n
	}

	leftSum := 0
	rightSum := totalSum - nums[0]
	ptr := 0

	if leftSum == rightSum {
		return ptr
	}

	for ptr < len(nums)-1 {
		leftSum += nums[ptr]
		ptr++
		rightSum -= nums[ptr]

		if leftSum == rightSum {
			return ptr
		}
	}

	return index
}

func main() {
	fmt.Println(findBalanceIndex([]int{}))                 // -1
	fmt.Println(findBalanceIndex([]int{1}))                // 0
	fmt.Println(findBalanceIndex([]int{1, 2}))             // -1
	fmt.Println(findBalanceIndex([]int{1, 2, 1}))          // 1
	fmt.Println(findBalanceIndex([]int{1, 4, 6, 1, 3, 1})) // 2
	fmt.Println(findBalanceIndex([]int{2, 1, -1}))         // 0
	fmt.Println(findBalanceIndex([]int{-1, 1, 2}))         // 2
	fmt.Println(findBalanceIndex([]int{1, 2}))             // -1
	fmt.Println(findBalanceIndex([]int{1, 2, 3}))          // -1
	fmt.Println(findBalanceIndex([]int{1}))                // 0
}
