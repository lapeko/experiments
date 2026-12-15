package main

import "fmt"

func longestOnes(nums []int, k int) int {
	zeros, tail := k, -1
	response := 0

	for head, n := range nums {
		if n == 0 {
			zeros--
		}
		for zeros < 0 {
			tail++
			if nums[tail] == 0 {
				zeros++
			}
		}
		response = max(response, head-tail)
	}

	return response
}

func main() {
	fmt.Println(longestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2))                         // 6
	fmt.Println(longestOnes([]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3)) // 10
	fmt.Println(longestOnes([]int{1, 1, 1}, 0))                                                 // 3
	fmt.Println(longestOnes([]int{0, 0, 0}, 0))                                                 // 0
	fmt.Println(longestOnes([]int{0, 0, 0}, 2))                                                 // 2
	fmt.Println(longestOnes([]int{0, 0, 0}, 3))                                                 // 3
	fmt.Println(longestOnes([]int{1, 0, 1, 0, 1}, 1))                                           // 3
	fmt.Println(longestOnes([]int{1, 0, 1, 0, 1}, 2))                                           // 5
	fmt.Println(longestOnes([]int{1, 1, 0, 1, 1}, 0))                                           // 2
	fmt.Println(longestOnes([]int{0}, 0))                                                       // 0
	fmt.Println(longestOnes([]int{0}, 1))                                                       // 1
}
