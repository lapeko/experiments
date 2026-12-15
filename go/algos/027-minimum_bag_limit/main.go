package main

import (
	"fmt"
	"slices"
)

func minimumSize(nums []int, maxOperations int) int {
	minFine, maxFine := 1, slices.Max(nums)

	for minFine <= maxFine {
		fine := (minFine + maxFine) / 2
		if answer(nums, fine, maxOperations) {
			maxFine = fine - 1
		} else {
			minFine = fine + 1
		}
	}

	return minFine
}

func answer(nums []int, maxFine, maxOperations int) bool {
	for _, n := range nums {
		maxOperations -= (n - 1) / maxFine
		if maxOperations < 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(minimumSize([]int{9}, 2))          // 3
	fmt.Println(minimumSize([]int{2, 4, 8, 2}, 4)) // 2
	fmt.Println(minimumSize([]int{7, 17}, 2))      // 7
	fmt.Println(minimumSize([]int{1}, 1))          // 1
	fmt.Println(minimumSize([]int{10}, 1))         // 5
	fmt.Println(minimumSize([]int{10}, 3))         // 3
	fmt.Println(minimumSize([]int{5, 5, 5}, 3))    // 3
	fmt.Println(minimumSize([]int{1, 1, 1}, 10))   // 1
	fmt.Println(minimumSize([]int{8, 8}, 2))       // 4
	fmt.Println(minimumSize([]int{100}, 99))       // 1
}
