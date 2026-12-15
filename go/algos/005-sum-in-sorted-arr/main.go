package main

import "fmt"

func findSum(nums []int, target int) []int {
	l, r := 0, len(nums)-1

	for l < r {
		sum := nums[l] + nums[r]
		if sum == target {
			return []int{l + 1, r + 1}
		}
		if sum < target {
			l++
		} else {
			r--
		}
	}

	return []int{-1, -1}
}

func main() {
	fmt.Println(findSum([]int{2, 7, 11, 15}, 9)) // [1, 2]
	fmt.Println(findSum([]int{2, 3, 4}, 6))      // [1, 3]
	fmt.Println(findSum([]int{-1, 0}, -1))       // [1, 2]
}
