package main

import (
	"fmt"
)

func search(nums []int, target int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		m := (l + r) / 2
		if target == nums[m] {
			return m
		}
		if nums[l] < nums[r] {
			if target < nums[m] {
				r = m - 1
			} else {
				l = m + 1
			}
		} else {
			if target < nums[m] {
				if nums[m] < nums[r] {
					r = m - 1
				} else {
					if target >= nums[l] {
						r = m - 1
					} else {
						l = m + 1
					}
				}
			} else {
				if nums[m] < nums[r] {
					if target > nums[r] {
						r = m - 1
					} else {
						l = m + 1
					}
				} else {
					l = m + 1
				}
			}
		}
	}

	return -1
}

func main() {
	fmt.Println(search([]int{4, 5, 6, 7, 0, 1, 2}, 0)) // 4
	fmt.Println(search([]int{4, 5, 6, 7, 0, 1, 2}, 3)) // -1
	fmt.Println(search([]int{1}, 0))                   // -1
	fmt.Println(search([]int{1}, 1))                   // 0
	fmt.Println(search([]int{3, 1}, 1))                // 1
	fmt.Println(search([]int{3, 1}, 3))                // 0
	fmt.Println(search([]int{1, 2, 3, 4, 5}, 4))       // 3
	fmt.Println(search([]int{5, 1, 2, 3, 4}, 5))       // 0
	fmt.Println(search([]int{2, 3, 4, 5, 1}, 1))       // 4
	fmt.Println(search([]int{6, 7, 1, 2, 3, 4, 5}, 7)) // 1
	fmt.Println(search([]int{6, 7, 1, 2, 3, 4, 5}, 8)) // -1
	fmt.Println(search([]int{5, 6, 1, 2, 3, 4}, 3))    // 4
}
