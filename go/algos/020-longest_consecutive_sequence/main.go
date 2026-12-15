package main

import "fmt"

func longestConsecutive(nums []int) int {
	m := make(map[int]struct{})
	longest := 0

	for _, n := range nums {
		m[n] = struct{}{}
	}

	for n := range m {
		if _, ok := m[n-1]; !ok {
			counter := 0
			for _, ok := m[n]; ok; _, ok = m[n] {
				counter++
				n++
			}
			longest = max(longest, counter)
		}
	}

	return longest
}

func main() {
	fmt.Println(longestConsecutive([]int{100, 4, 200, 1, 3, 2}))         // 4
	fmt.Println(longestConsecutive([]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1})) // 9
	fmt.Println(longestConsecutive([]int{}))                             // 0
	fmt.Println(longestConsecutive([]int{5}))                            // 1
	fmt.Println(longestConsecutive([]int{1, 1, 1}))                      // 1
	fmt.Println(longestConsecutive([]int{1, 2, 0, 1}))                   // 3
	fmt.Println(longestConsecutive([]int{-3, -1, -2, 0, 1}))             // 5
	fmt.Println(longestConsecutive([]int{10, 20, 30}))                   // 1
	fmt.Println(longestConsecutive([]int{5, 4, 3, 2, 1}))                // 5
	fmt.Println(longestConsecutive([]int{1, 2, 3, 10, 11, 12, 13}))      // 4
}
