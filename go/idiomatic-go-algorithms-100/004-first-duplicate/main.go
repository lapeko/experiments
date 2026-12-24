package main

import "fmt"

// Return the first number encountered for the second time.
//
// - Use map[int]bool.
// - Return 0, false if there are no duplicates.
// - Process the input in a single pass.
// - Expected time complexity O(n).

func FirstDuplicate(nums []int) (int, bool) {
	set := make(map[int]bool)

	for _, n := range nums {
		if set[n] {
			return n, true
		}
		set[n] = true
	}

	return 0, false
}

func main() {
	fmt.Println(FirstDuplicate([]int{2, 1, 3, 5, 3, 2})) // 3 true
	fmt.Println(FirstDuplicate([]int{1, 2, 2, 1}))       // 2 true
	fmt.Println(FirstDuplicate([]int{0, 0}))             // 0 true
	fmt.Println(FirstDuplicate([]int{1, 2, 3}))          // 0 false
	fmt.Println(FirstDuplicate([]int{}))                 // 0 false
}
