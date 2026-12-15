package main

import "fmt"

func minSubArrayLen(target int, nums []int) int {
	result := len(nums) + 1
	sum, tail := 0, 0

	for head, num := range nums {
		sum += num
		for sum >= target {
			result = min(result, head-tail+1)
			sum -= nums[tail]
			tail++
		}
	}

	if result == len(nums)+1 {
		return 0
	}

	return result
}

func main() {
	fmt.Println(minSubArrayLen(7, []int{2, 3, 1, 2, 4, 3})) // 2
	fmt.Println(minSubArrayLen(4, []int{1, 4, 4}))          // 1
	fmt.Println(minSubArrayLen(11, []int{1, 1, 1, 1, 1}))   // 0
	fmt.Println(minSubArrayLen(15, []int{1, 2, 3, 4, 5}))   // 5
	fmt.Println(minSubArrayLen(5, []int{5}))                // 1
	fmt.Println(minSubArrayLen(6, []int{5}))                // 0
	fmt.Println(minSubArrayLen(6, []int{2, 2, 2, 2}))       // 3
	fmt.Println(minSubArrayLen(7, []int{1, 1, 1, 10}))      // 1
	fmt.Println(minSubArrayLen(11, []int{1, 2, 3, 4, 5}))   // 3
}
