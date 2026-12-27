package main

import (
	"fmt"
	"slices"
)

func dailyTemperatures(temperatures []int) []int {
	stack := []int{len(temperatures) - 1}
	res := []int{0}

	for i := len(temperatures) - 2; i >= 0; i-- {
		for len(stack) != 0 && temperatures[i] >= temperatures[stack[len(stack)-1]] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			res = append(res, 0)
		} else {
			res = append(res, stack[len(stack)-1]-i)
		}
		stack = append(stack, i)
	}

	slices.Reverse(res)

	return res
}

func main() {
	fmt.Println(dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73})) // [1 1 4 2 1 1 0 0]
	fmt.Println(dailyTemperatures([]int{30, 40, 50, 60}))                 // [1 1 1 0]
	fmt.Println(dailyTemperatures([]int{30, 60, 90}))                     // [1 1 0]
	fmt.Println(dailyTemperatures([]int{90, 80, 70, 60}))                 // [0 0 0 0]
	fmt.Println(dailyTemperatures([]int{50, 50, 50}))                     // [0 0 0]
	fmt.Println(dailyTemperatures([]int{50, 50, 60}))                     // [2 1 0]
	fmt.Println(dailyTemperatures([]int{70, 60, 80, 90}))                 // [2 1 1 0]
	fmt.Println(dailyTemperatures([]int{70, 60, 70, 80}))                 // [3 1 1 0]
	fmt.Println(dailyTemperatures([]int{30, 90, 40, 80}))                 // [1 0 1 0]
	fmt.Println(dailyTemperatures([]int{50}))                             // [0]
}
