package main

import "fmt"

func longestOnes(nums []int, k int) int {
	zeros, result, tail := 0, 0, -1

	for head, n := range nums {
		if n == 0 {
			zeros++
		}

		for zeros > k {
			tail++
			if nums[tail] == 0 {
				zeros--
			}
		}

		result = max(result, head-tail)
	}

	return result
}

func main() {
	fmt.Println(longestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2)) // 6
	fmt.Println(longestOnes([]int{1, 0, 0, 1, 1, 0, 1}, 1))             // 4
	fmt.Println(longestOnes([]int{1, 1, 1}, 0))                         // 3
	fmt.Println(longestOnes([]int{0, 0, 0}, 2))                         // 2
	fmt.Println(longestOnes([]int{0, 0, 0}, 0))                         // 0
	fmt.Println(longestOnes([]int{1, 0, 1, 0, 1}, 0))                   // 1
	fmt.Println(longestOnes([]int{1, 0, 1, 0, 1}, 2))                   // 5
	fmt.Println(longestOnes([]int{0}, 1))                               // 1
	fmt.Println(longestOnes([]int{1, 1, 0, 1, 1, 1}, 1))                // 6
	fmt.Println(longestOnes([]int{0, 1, 1, 0, 1, 0, 1}, 1))             // 4
}
