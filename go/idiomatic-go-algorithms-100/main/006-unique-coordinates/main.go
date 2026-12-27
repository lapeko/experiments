package main

import "fmt"

// Count the number of distinct two-dimensional coordinates.
//
// Requirements
// - Use map[[2]int]struct{}.
// - Treat coordinates as ordered pairs.
// - Do not convert coordinates into strings.
// - Expected time complexity O(n).

func CountUnique(points [][2]int) int {
	m := make(map[[2]int]struct{})

	for _, point := range points {
		m[point] = struct{}{}
	}

	return len(m)
}

func main() {
	fmt.Println(CountUnique([][2]int{{1, 2}, {3, 4}, {1, 2}})) // 2
	fmt.Println(CountUnique([][2]int{{1, 2}, {2, 1}}))         // 2
	fmt.Println(CountUnique([][2]int{{0, 0}, {0, 0}}))         // 1
	fmt.Println(CountUnique([][2]int{{-1, 2}, {-1, 2}}))       // 1
	fmt.Println(CountUnique([][2]int{}))                       // 0
}
