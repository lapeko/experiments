package main

import (
	"fmt"
	"slices"
)

func smallestDivisor(nums []int, threshold int) int {
	minThreshold, maxThreshold := 1, slices.Max(nums)
	if threshold == len(nums) {
		return maxThreshold
	}

	for minThreshold <= maxThreshold {
		m := (minThreshold + maxThreshold) / 2
		answer := thresholdAnswer(nums, m)
		if answer > threshold {
			minThreshold = m + 1
		} else {
			maxThreshold = m - 1
		}
	}

	return minThreshold
}

func thresholdAnswer(nums []int, devider int) int {
	threshhold := 0

	for _, num := range nums {
		threshhold += (num + devider - 1) / devider
	}

	return threshhold
}

func main() {
	fmt.Println(smallestDivisor([]int{1, 2, 5, 9}, 6))        // 5
	fmt.Println(smallestDivisor([]int{44, 22, 33, 11, 1}, 5)) // 44
	fmt.Println(smallestDivisor([]int{1, 2, 3}, 6))           // 1
	fmt.Println(smallestDivisor([]int{2, 3, 5, 7, 11}, 11))   // 3
	fmt.Println(smallestDivisor([]int{10}, 1))                // 10
	fmt.Println(smallestDivisor([]int{10}, 3))                // 4
	fmt.Println(smallestDivisor([]int{5, 5, 5}, 3))           // 5
	fmt.Println(smallestDivisor([]int{1, 1, 1}, 3))           // 1
}
