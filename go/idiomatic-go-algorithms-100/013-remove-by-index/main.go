package main

import "fmt"

func RemoveAt(nums []int, index int) []int {
	return append(nums[:index], nums[index+1:]...)
}

func main() {
	fmt.Println(RemoveAt([]int{1, 2, 3, 4}, 2)) // [1 2 4]
	fmt.Println(RemoveAt([]int{1, 2, 3}, 0))    // [2 3]
	fmt.Println(RemoveAt([]int{1, 2, 3}, 2))    // [1 2]
	fmt.Println(RemoveAt([]int{42}, 0))         // []
}
