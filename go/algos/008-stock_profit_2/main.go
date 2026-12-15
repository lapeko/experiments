package main

import "fmt"

func maxProfit(prices []int) int {
	profit := 0

	if len(prices) == 0 {
		return profit
	}

	prev := prices[0]

	for i := range len(prices) - 1 {
		currIdx := i + 1
		diff := prices[currIdx] - prev
		if diff > 0 {
			profit += diff
		}
		prev = prices[currIdx]
	}

	return profit
}

func main() {
	fmt.Println(maxProfit([]int{7, 1, 5, 3, 6, 4})) // 7
	fmt.Println(maxProfit([]int{1, 2, 3, 4, 5}))    // 4
	fmt.Println(maxProfit([]int{7, 6, 4, 3, 1}))    // 0
	fmt.Println(maxProfit([]int{5}))                // 0
	fmt.Println(maxProfit([]int{3, 3, 3}))          // 0
	fmt.Println(maxProfit([]int{2, 4, 1, 7}))       // 8
}
