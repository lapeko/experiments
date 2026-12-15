package main

import "fmt"

func insert(intervals [][]int, newInterval []int) [][]int {
	res := make([][]int, 0, len(intervals)+1)

	for i, interval := range intervals {
		if interval[1] < newInterval[0] {
			res = append(res, interval)
		} else if interval[0] > newInterval[1] {
			res = append(res, newInterval)
			res = append(res, intervals[i:]...)
			break
		} else {
			newInterval[0] = min(interval[0], newInterval[0])
			newInterval[1] = max(interval[1], newInterval[1])
		}
	}

	if len(res) == 0 || res[len(res)-1][1] < newInterval[0] {
		res = append(res, newInterval)
	}

	return res
}

func main() {
	fmt.Println(insert([][]int{{1, 3}, {6, 9}}, []int{2, 5}))                            // [[1 5] [6 9]]
	fmt.Println(insert([][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}}, []int{4, 8})) // [[1 2] [3 10] [12 16]]
	fmt.Println(insert([][]int{}, []int{2, 5}))                                          // [[2 5]]
	fmt.Println(insert([][]int{{3, 5}}, []int{1, 2}))                                    // [[1 2] [3 5]]
	fmt.Println(insert([][]int{{1, 2}}, []int{3, 5}))                                    // [[1 2] [3 5]]
	fmt.Println(insert([][]int{{1, 10}}, []int{3, 5}))                                   // [[1 10]]
	fmt.Println(insert([][]int{{3, 5}}, []int{1, 10}))                                   // [[1 10]]
	fmt.Println(insert([][]int{{1, 3}, {5, 7}}, []int{3, 5}))                            // [[1 7]]
	fmt.Println(insert([][]int{{1, 2}, {6, 8}}, []int{3, 5}))                            // [[1 2] [3 5] [6 8]]
	fmt.Println(insert([][]int{{1, 2}, {4, 5}, {7, 9}}, []int{0, 10}))                   // [[0 10]]
}
