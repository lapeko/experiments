package main

import "fmt"

func RemoveUnordered(nums []int, index int) []int {
	nums[index] = nums[len(nums)-1]
	return nums[:len(nums)-1]
}

func main() {
	fmt.Println(RemoveUnordered([]int{1, 2, 3, 4}, 1)) // [1 4 3] in any order
	fmt.Println(RemoveUnordered([]int{1, 2, 3}, 0))    // [3 2] in any order
	fmt.Println(RemoveUnordered([]int{1, 2, 3}, 2))    // [1 2] in any order
	fmt.Println(RemoveUnordered([]int{42}, 0))         // []
}
