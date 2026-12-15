package main

import "fmt"

func productExceptSelf(nums []int) []int {
	size := len(nums)
	res := make([]int, size)

	res[0] = 1

	for i := 1; i < size; i++ {
		res[i] = res[i-1] * nums[i-1]
	}

	product := 1
	for i := size - 2; i >= 0; i-- {
		product *= nums[i+1]
		res[i] = res[i] * product
	}

	return res
}

func main() {
	fmt.Println(productExceptSelf([]int{1, 2, 3, 4}))      // [24 12 8 6]
	fmt.Println(productExceptSelf([]int{-1, 1, 0, -3, 3})) // [0 0 9 0 0]
	fmt.Println(productExceptSelf([]int{2, 3}))            // [3 2]
	fmt.Println(productExceptSelf([]int{0, 0, 3}))         // [0 0 0]
	fmt.Println(productExceptSelf([]int{1, 1, 1}))         // [1 1 1]
	fmt.Println(productExceptSelf([]int{-1, -2, -3}))      // [6 3 2]
	fmt.Println(productExceptSelf([]int{0, 2, 3, 4}))      // [24 0 0 0]
	fmt.Println(productExceptSelf([]int{2, 3, 4, 0}))      // [0 0 0 24]
}
