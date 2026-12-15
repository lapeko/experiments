package main

import (
	"fmt"
	"slices"
)

func numRescueBoats(people []int, limit int) int {
	slices.Sort(people)
	l, r := 0, len(people)-1
	res := 0

	for l <= r {
		res++
		if people[r]+people[l] <= limit {
			l++
		}
		r--
	}

	return res
}

func main() {
	fmt.Println(numRescueBoats([]int{1, 2}, 3))          // 1
	fmt.Println(numRescueBoats([]int{3, 2, 2, 1}, 3))    // 3
	fmt.Println(numRescueBoats([]int{3, 5, 3, 4}, 5))    // 4
	fmt.Println(numRescueBoats([]int{1}, 5))             // 1
	fmt.Println(numRescueBoats([]int{1, 1, 1, 1}, 2))    // 2
	fmt.Println(numRescueBoats([]int{1, 1, 1}, 2))       // 2
	fmt.Println(numRescueBoats([]int{5, 5, 5}, 5))       // 3
	fmt.Println(numRescueBoats([]int{2, 2, 2, 2}, 4))    // 2
	fmt.Println(numRescueBoats([]int{1, 2, 3, 4, 5}, 5)) // 3
	fmt.Println(numRescueBoats([]int{5, 1, 4, 2, 3}, 6)) // 3
	fmt.Println(numRescueBoats([]int{5, 1}, 5))          // 2
}
