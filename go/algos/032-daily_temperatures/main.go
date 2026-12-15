package main

import (
	"fmt"
)

func dailyTemperatures(temperatures []int) []int {
	stack, res := make([]int, 0), make([]int, len(temperatures))
	stack = append(stack, len(temperatures)-1)
	res[len(res)-1] = 0

	for i := len(temperatures) - 2; i >= 0; i-- {
		for len(stack) > 0 && temperatures[i] >= temperatures[stack[len(stack)-1]] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			res[i] = 0
		} else {
			res[i] = stack[len(stack)-1] - i
		}
		stack = append(stack, i)
	}

	return res
}

func main() {
	fmt.Println(dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73})) // [1 1 4 2 1 1 0 0]
	fmt.Println(dailyTemperatures([]int{30, 40, 50, 60}))                 // [1 1 1 0]
	fmt.Println(dailyTemperatures([]int{30, 60, 90}))                     // [1 1 0]
	fmt.Println(dailyTemperatures([]int{90, 80, 70, 60}))                 // [0 0 0 0]
	fmt.Println(dailyTemperatures([]int{70, 70, 70}))                     // [0 0 0]
	fmt.Println(dailyTemperatures([]int{70, 70, 75}))                     // [2 1 0]
	fmt.Println(dailyTemperatures([]int{80, 70, 60, 90}))                 // [3 2 1 0]
	fmt.Println(dailyTemperatures([]int{50}))                             // [0]
	fmt.Println(dailyTemperatures([]int{70, 80, 70, 80, 90}))             // [1 3 1 1 0]
	fmt.Println(dailyTemperatures([]int{80, 60, 70, 60, 75}))             // [0 1 2 1 0]
}
