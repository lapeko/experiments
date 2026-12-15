package main

import "fmt"

func findIndexes(nums []int, target int) []int {
	diffs := make(map[int]int)

	for i2, num := range nums {
		diff := target - num
		if i1, ok := diffs[num]; ok {
			return []int{i1, i2}
		} else {
			diffs[diff] = i2
		}
	}

	return []int{0, 0}
}

func main() {
	fmt.Println(findIndexes([]int{2, 7, 11, 15}, 9)) // Output: [0, 1]
	fmt.Println(findIndexes([]int{3, 2, 4}, 6))      // Output: [1, 2]
	fmt.Println(findIndexes([]int{3, 3}, 6))         // Output: [0, 1]
}
