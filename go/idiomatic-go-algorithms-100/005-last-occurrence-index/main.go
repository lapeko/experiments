package main

import "fmt"

// Return a map containing the last index of each distinct number.
//
// Requirements
// - Use map[int]int.
// - Use zero-based indexing.
// - Process the input in a single pass.
// - Expected time complexity O(n).

func LastOccurrence(nums []int) map[int]int {
	m := make(map[int]int)

	for i, n := range nums {
		m[n] = i
	}

	return m
}

func main() {
	fmt.Println(LastOccurrence([]int{1, 2, 1, 3, 2})) // map[1:2 2:4 3:3]
	fmt.Println(LastOccurrence([]int{5, 5, 5}))       // map[5:2]
	fmt.Println(LastOccurrence([]int{-1, 0, -1}))     // map[-1:2 0:1]
	fmt.Println(LastOccurrence([]int{42}))            // map[42:0]
	fmt.Println(LastOccurrence([]int{}))              // map[]
}
