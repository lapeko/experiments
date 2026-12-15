package main

import (
	"cmp"
	"fmt"
	"slices"
)

func merge(intervals [][]int) [][]int {
	result := make([][]int, 0)

	if len(intervals) == 0 {
		return result
	}

	sorted := make([][]int, len(intervals))
	for i, toople := range intervals {
		sorted[i] = slices.Clone(toople)
	}
	slices.SortFunc(sorted, func(a, b []int) int {
		return cmp.Compare(a[0], b[0])
	})

	result = append(result, sorted[0])

	for _, interval := range sorted[1:] {
		tail := result[len(result)-1]
		if interval[0] <= tail[1] {
			tail[1] = max(tail[1], interval[1])
		} else {
			result = append(result, interval)
		}
	}

	return result
}

func main() {
	fmt.Println(merge([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}})) // [[1 6] [8 10] [15 18]]
	fmt.Println(merge([][]int{{1, 4}, {4, 5}}))                    // [[1 5]]
	fmt.Println(merge([][]int{{1, 4}, {2, 3}}))                    // [[1 4]]
	fmt.Println(merge([][]int{{5, 7}, {1, 3}, {2, 6}}))            // [[1 7]]
	fmt.Println(merge([][]int{{1, 2}, {3, 4}, {5, 6}}))            // [[1 2] [3 4] [5 6]]
	fmt.Println(merge([][]int{{1, 5}}))                            // [[1 5]]
	fmt.Println(merge([][]int{{1, 3}, {1, 3}}))                    // [[1 3]]
}
