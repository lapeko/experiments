package main

import "fmt"

func longestConsecutive(nums []int) int {
	m := make(map[int]struct{})
	res := 0

	for _, n := range nums {
		m[n] = struct{}{}
	}

	for n := range m {
		count, i := 1, n+1
		if _, ok := m[n-1]; !ok {
			for _, ok := m[i]; ok; _, ok = m[i] {
				count++
				i++
			}
		}
		res = max(res, count)
	}

	return res
}

func main() {
	fmt.Println(longestConsecutive([]int{100, 4, 200, 1, 3, 2}))         // 4
	fmt.Println(longestConsecutive([]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1})) // 9
	fmt.Println(longestConsecutive([]int{1, 0, 1, 2}))                   // 3
	fmt.Println(longestConsecutive([]int{}))                             // 0
	fmt.Println(longestConsecutive([]int{5}))                            // 1
	fmt.Println(longestConsecutive([]int{1, 1, 1}))                      // 1
	fmt.Println(longestConsecutive([]int{1, 3, 5, 7}))                   // 1
	fmt.Println(longestConsecutive([]int{-3, -1, -2, 0, 1}))             // 5
	fmt.Println(longestConsecutive([]int{5, 4, 3, 2, 1}))                // 5
	fmt.Println(longestConsecutive([]int{10, 11, 12, 1, 2}))             // 3
	fmt.Println(longestConsecutive([]int{1, 2, 2, 3, 3, 4}))             // 4
}
