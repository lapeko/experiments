package main

import (
	"fmt"
	"slices"
)

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	result := make([][]int, 0)
	for i, n1 := range nums[:len(nums)-2] {
		if i != 0 && nums[i-1] == n1 {
			continue
		}
		l, r := i+1, len(nums)-1
		for l < r {
			n2, n3 := nums[l], nums[r]
			sum := n1 + n2 + n3
			if sum < 0 {
				l++
			} else if sum > 0 {
				r--
			} else {
				result = append(result, []int{n1, n2, n3})
				l++
				r--
				for l < len(nums) && (nums[l-1] == nums[l]) {
					l++
				}
				for r > 0 && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}
	return result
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
