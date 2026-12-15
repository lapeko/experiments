package main

import (
	"fmt"
	"slices"
)

func shipWithinDays(weights []int, targetDays int) int {
	minWeight, maxWeight := slices.Max(weights), 0

	for _, w := range weights {
		maxWeight += w
	}

	for minWeight <= maxWeight {
		weight := (minWeight + maxWeight) / 2
		days := getDaysByWeight(weights, weight)
		if days > targetDays {
			minWeight = weight + 1
		} else {
			maxWeight = weight - 1
		}
	}

	return minWeight
}

func getDaysByWeight(weights []int, sheepWeight int) int {
	days, weight := 1, 0

	for _, w := range weights {
		weight += w
		if weight > sheepWeight {
			days++
			weight = w
		}
	}

	return days
}

func main() {
	fmt.Println(shipWithinDays([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5)) // 15
	fmt.Println(shipWithinDays([]int{3, 2, 2, 4, 1, 4}, 3))              // 6
	fmt.Println(shipWithinDays([]int{1, 2, 3, 1, 1}, 4))                 // 3
	fmt.Println(shipWithinDays([]int{1, 2, 3}, 1))                       // 6
	fmt.Println(shipWithinDays([]int{1, 2, 3}, 3))                       // 3
	fmt.Println(shipWithinDays([]int{5}, 1))                             // 5
	fmt.Println(shipWithinDays([]int{5, 5, 5, 5}, 2))                    // 10
}
