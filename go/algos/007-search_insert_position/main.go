package main

import "fmt"

func searchInsertPosition(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		m := (l + r) / 2
		num := nums[m]
		if num == target {
			return m
		}
		if num < target {
			l = m + 1
		} else {
			r = m - 1
		}
	}

	return l
}

func main() {
	fmt.Println(searchInsertPosition([]int{1, 3, 5, 6}, 5))       // 2
	fmt.Println(searchInsertPosition([]int{1, 3, 5, 7, 8}, 6))    // 3
	fmt.Println(searchInsertPosition([]int{1, 3, 5, 7, 8, 9}, 6)) // 3
	fmt.Println(searchInsertPosition([]int{1, 3, 5, 6}, 7))       // 4
	fmt.Println(searchInsertPosition([]int{1, 3, 5, 6}, 2))       // 1
}
