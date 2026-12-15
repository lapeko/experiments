package main

import "fmt"

func sortColors(nums []int) {
	low, mid, high := 0, 0, len(nums)-1

	for mid <= high {
		switch nums[mid] {
		case 0:
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		case 1:
			mid++
		case 2:
			nums[high], nums[mid] = nums[mid], nums[high]
			high--
		}
	}
}

func main() {
	tests := [][]int{
		{2, 0, 2, 1, 1, 0}, // [0 0 1 1 2 2]
		{2, 0, 1},          // [0 1 2]
		{0},                // [0]
		{2},                // [2]
		{2, 1, 0},          // [0 1 2]
		{0, 0, 1, 1, 2, 2}, // [0 0 1 1 2 2]
		{2, 2, 2, 0, 0, 0}, // [0 0 0 2 2 2]
		{1, 1, 1},          // [1 1 1]
		{1, 2, 0, 1, 2, 0}, // [0 0 1 1 2 2]
		{2, 0, 0, 2, 1, 0}, // [0 0 0 1 2 2]
	}

	for _, nums := range tests {
		sortColors(nums)
		fmt.Println(nums)
	}
}
