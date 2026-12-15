package main

import "fmt"

func maxArea(height []int) int {
	if len(height) <= 1 {
		return 0
	}

	l, r := 0, len(height)-1
	result := (r - l) * min(height[l], height[r])

	for l < r {
		if height[l] > height[r] {
			r--
		} else {
			l++
		}
		area := (r - l) * min(height[l], height[r])
		result = max(result, area)
	}

	return result
}

func main() {
	fmt.Println(maxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7})) // 49
	fmt.Println(maxArea([]int{1, 1}))                      // 1
	fmt.Println(maxArea([]int{4, 3, 2, 1, 4}))             // 16
	fmt.Println(maxArea([]int{100, 100, 2, 1, 4}))         // 100
	fmt.Println(maxArea([]int{4, 3, 2, 100, 100}))         // 100
	fmt.Println(maxArea([]int{1, 2, 1}))                   // 2
	fmt.Println(maxArea([]int{0, 0}))                      // 0
	fmt.Println(maxArea([]int{1, 2, 3, 4, 5}))             // 6
	fmt.Println(maxArea([]int{5, 4, 3, 2, 1}))             // 6
	fmt.Println(maxArea([]int{5, 5, 5, 5}))                // 15
}
