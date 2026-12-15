package main

import "fmt"

func searchRange(nums []int, target int) []int {
	return []int{findMin(nums, target), findMax(nums, target)}
}

func findMin(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		m := (l + r) / 2
		if nums[m] < target {
			l = m + 1
		} else {
			r = m - 1
		}
	}

	if l == len(nums) || nums[l] != target {
		return -1
	}

	return l
}

func findMax(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		m := (l + r) / 2
		if nums[m] > target {
			r = m - 1
		} else {
			l = m + 1
		}
	}

	if r == -1 || nums[r] != target {
		return -1
	}

	return r
}

func main() {
	fmt.Println(searchRange([]int{5, 7, 7, 8, 8, 10}, 8)) // [3 4]
	fmt.Println(searchRange([]int{5, 7, 7, 8, 8, 10}, 6)) // [-1 -1]
	fmt.Println(searchRange([]int{}, 0))                  // [-1 -1]
	fmt.Println(searchRange([]int{2}, 2))                 // [0 0]
	fmt.Println(searchRange([]int{2}, 3))                 // [-1 -1]
	fmt.Println(searchRange([]int{2, 2, 2, 2}, 2))        // [0 3]
	fmt.Println(searchRange([]int{1, 1, 2, 3, 4}, 1))     // [0 1]
	fmt.Println(searchRange([]int{1, 2, 3, 4, 4}, 4))     // [3 4]
	fmt.Println(searchRange([]int{1, 2, 3, 4, 5}, 3))     // [2 2]
	fmt.Println(searchRange([]int{1, 2, 3}, 0))           // [-1 -1]
	fmt.Println(searchRange([]int{1, 2, 3}, 4))           // [-1 -1]
}
