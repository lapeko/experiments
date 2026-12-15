package main

import (
	"fmt"
	"slices"
)

func threeSum(nums []int) [][]int {
	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	res := make([][]int, 0)

	for i, n1 := range sorted[:len(sorted)-2] {
		if i > 0 && n1 == sorted[i-1] {
			continue
		}
		l, r := i+1, len(sorted)-1
		for l < r {
			sum := n1 + sorted[l] + sorted[r]
			if sum < 0 {
				l++
			} else if sum > 0 {
				r--
			} else {
				res = append(res, []int{n1, sorted[l], sorted[r]})
				l++
				r--

				for l < r && sorted[l] == sorted[l-1] {
					l++
				}

				for l < r && sorted[r] == sorted[r+1] {
					r--
				}
			}
		}
	}

	return res
}

func main() {
	fmt.Println(threeSum([]int{-1, 0, 1, 2, -1, -4}))        // [[-1 -1 2] [-1 0 1]]
	fmt.Println(threeSum([]int{0, 1, 1}))                    // []
	fmt.Println(threeSum([]int{0, 0, 0}))                    // [[0 0 0]]
	fmt.Println(threeSum([]int{0, 0, 0, 0}))                 // [[0 0 0]]
	fmt.Println(threeSum([]int{-2, 0, 0, 2, 2}))             // [[-2 0 2]]
	fmt.Println(threeSum([]int{-2, -1, 0, 1, 2}))            // [[-2 0 2] [-1 0 1]]
	fmt.Println(threeSum([]int{-4, -2, -2, -2, 0, 2, 2, 4})) // [[-4 0 4] [-4 2 2] [-2 -2 4] [-2 0 2]]
	fmt.Println(threeSum([]int{1, 2, 3, 4}))                 // []
	fmt.Println(threeSum([]int{-1, -1, -1, 2, 2}))           // [[-1 -1 2]]
	fmt.Println(threeSum([]int{-3, -2, -1, 0, 1, 2, 3}))     // [[-3 0 3] [-3 1 2] [-2 -1 3] [-2 0 2] [-1 0 1]]
}
