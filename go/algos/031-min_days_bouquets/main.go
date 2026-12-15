package main

import (
	"fmt"
	"slices"
)

func minDays(bloomDay []int, m int, k int) int {
	if len(bloomDay) < m*k {
		return -1
	}

	minDays, maxDays := slices.Min(bloomDay), slices.Max(bloomDay)
	for minDays <= maxDays {
		days := (minDays + maxDays) / 2
		if check(bloomDay, m, k, days) {
			maxDays = days - 1
		} else {
			minDays = days + 1
		}
	}

	return minDays
}

func check(bloomDay []int, m, k, days int) bool {
	flowers := 0
	for _, flowerDays := range bloomDay {
		if days >= flowerDays {
			flowers++
		} else {
			flowers = 0
		}
		if flowers == k {
			flowers = 0
			m--
		}
		if m == 0 {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(minDays([]int{1, 10, 3, 10, 2}, 3, 1))      // 3
	fmt.Println(minDays([]int{1, 10, 3, 10, 2}, 3, 2))      // -1
	fmt.Println(minDays([]int{7, 7, 7, 7, 12, 7, 7}, 2, 3)) // 12
	fmt.Println(minDays([]int{1, 2, 3, 4, 5}, 2, 2))        // 4
	fmt.Println(minDays([]int{5, 5, 5, 5}, 2, 2))           // 5
	fmt.Println(minDays([]int{1}, 1, 1))                    // 1
	fmt.Println(minDays([]int{1, 100, 1, 100, 1}, 2, 2))    // 100
	fmt.Println(minDays([]int{3, 1, 3, 1, 3}, 2, 1))        // 1
	fmt.Println(minDays([]int{1, 2, 3}, 1, 3))              // 3
	fmt.Println(minDays([]int{1, 2, 3}, 2, 2))              // -1
}
