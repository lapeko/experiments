package main

import (
	"cmp"
	"fmt"
	"slices"
)

func findMinArrowShots(points [][]int) int {
	if len(points) == 0 {
		return 0
	}

	arrows := 1

	if len(points) == 1 {
		return arrows
	}

	pointsCopy := slices.Clone(points)
	slices.SortFunc(pointsCopy, func(a, b []int) int {
		return cmp.Compare(a[0], b[0])
	})

	lastEnd := pointsCopy[0][1]

	for _, ballon := range pointsCopy[1:] {
		if lastEnd < ballon[0] {
			arrows++
			lastEnd = ballon[1]
		} else {
			lastEnd = min(lastEnd, ballon[1])
		}
	}

	return arrows
}

func main() {
	fmt.Println(findMinArrowShots([][]int{{10, 16}, {2, 8}, {1, 6}, {7, 12}})) // 2
	fmt.Println(findMinArrowShots([][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}))    // 4
	fmt.Println(findMinArrowShots([][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}}))    // 2
	fmt.Println(findMinArrowShots([][]int{{1, 10}, {2, 3}, {4, 5}}))           // 2
	fmt.Println(findMinArrowShots([][]int{{1, 10}, {2, 8}, {3, 6}}))           // 1
	fmt.Println(findMinArrowShots([][]int{{1, 5}}))                            // 1
	fmt.Println(findMinArrowShots([][]int{{1, 3}, {1, 3}, {1, 3}}))            // 1
	fmt.Println(findMinArrowShots([][]int{{-5, -2}, {-3, 0}, {1, 4}}))         // 2
}
