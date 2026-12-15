package main

import (
	"fmt"
)

func subarraySum(nums []int, k int) int {
	seen := make(map[int]int)
	seen[0] = 1

	sum := 0
	result := 0

	for _, n := range nums {
		sum += n
		result += seen[sum-k]
		seen[sum]++
	}

	return result
}

func main() {
	fmt.Println(subarraySum([]int{1, 1, 1}, 2))                 // 2
	fmt.Println(subarraySum([]int{1, 2, 3}, 3))                 // 2
	fmt.Println(subarraySum([]int{1}, 1))                       // 1
	fmt.Println(subarraySum([]int{1}, 0))                       // 0
	fmt.Println(subarraySum([]int{1, -1, 0}, 0))                // 3
	fmt.Println(subarraySum([]int{0, 0, 0}, 0))                 // 6
	fmt.Println(subarraySum([]int{1, -1, 1, -1}, 0))            // 4
	fmt.Println(subarraySum([]int{3, 4, 7, 2, -3, 1, 4, 2}, 7)) // 4
	fmt.Println(subarraySum([]int{-1, -1, 1}, -1))              // 3
	fmt.Println(subarraySum([]int{1, 2, 3}, 7))                 // 0
}
