package main

import "fmt"

func Unique(nums []int) []int {
	set, res := make(map[int]struct{}), make([]int, 0)

	for _, n := range nums {
		if _, ok := set[n]; !ok {
			res = append(res, n)
			set[n] = struct{}{}
		}
	}

	return res
}

func main() {
	fmt.Println(Unique([]int{3, 1, 3, 2, 1, 4})) // [3 1 2 4]
	fmt.Println(Unique([]int{5, 5, 5}))          // [5]
	fmt.Println(Unique([]int{1, 2, 3}))          // [1 2 3]
	fmt.Println(Unique([]int{}))                 // []
}
