package main

import "fmt"

// TODO retry

func findMaxIncome(prices []int) int {
	if len(prices) < 2 {
		return 0
	}

	minPrice := prices[0]
	maxProfit := 0

	for _, price := range prices {
		minPrice = min(minPrice, price)
		maxProfit = max(maxProfit, price-minPrice)
	}

	return maxProfit
}

func minTruckDelivery(in []int, out []int) int {
	minIn := in[0]
	minTotal := in[0] + out[1]

	for i, inVal := range in[:len(in)-1] {
		minIn = min(minIn, inVal)
		outVal := out[i+1]
		minTotal = min(minIn, outVal)
	}

	return minTotal
}

func traveling() int {
	values := []int{8, 1, 5, 2, 6}

	bestTravel := 0
	prevMax := values[0]

	for _, v := range values[1:] {
		prevMax--
		bestTravel = max(bestTravel, prevMax+v)
		prevMax = max(prevMax, v)
	}

	fmt.Println(bestTravel)

	return bestTravel
}

func main() {
	// fmt.Println(findMaxIncome([]int{7, 1, 5, 3, 6, 4})) // 5
	// fmt.Println(findMaxIncome([]int{7, 6, 4, 3, 1}))    // 0
	// fmt.Println(findMaxIncome([]int{2, 4, 1}))          // 2

	traveling()
}
