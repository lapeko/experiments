package main

import "fmt"

func canCompleteCircuit(gas []int, cost []int) int {
	leftGas := make([]int, len(gas))
	for i, amount := range gas {
		leftGas[i] = amount - cost[i]
	}
	sum := 0
	for _, g := range leftGas {
		sum += g
	}
	if sum < 0 {
		return -1
	}

	for i := 0; i < len(leftGas); i++ {
		sum = 0
		for j := i; j < i+len(leftGas); j++ {
			sum += leftGas[j%len(leftGas)]
			if sum < 0 {
				i = j
				break
			}
		}
		if sum >= 0 {
			return i
		}
	}

	return -1
}

func main() {
	fmt.Println(canCompleteCircuit([]int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2})) // 3
	fmt.Println(canCompleteCircuit([]int{2, 3, 4}, []int{3, 4, 3}))             // -1
	fmt.Println(canCompleteCircuit([]int{5}, []int{4}))                         // 0
	fmt.Println(canCompleteCircuit([]int{2}, []int{3}))                         // -1
	fmt.Println(canCompleteCircuit([]int{0}, []int{0}))                         // 0
	fmt.Println(canCompleteCircuit([]int{3, 1, 1}, []int{1, 2, 2}))             // 0
	fmt.Println(canCompleteCircuit([]int{1, 2, 3}, []int{2, 3, 1}))             // 2
	fmt.Println(canCompleteCircuit([]int{5, 1, 2, 3, 4}, []int{4, 4, 1, 5, 1})) // 4
	fmt.Println(canCompleteCircuit([]int{0, 0, 5}, []int{2, 2, 1}))             // 2
	fmt.Println(canCompleteCircuit([]int{1, 1, 1}, []int{2, 2, 2}))             // -1
}
