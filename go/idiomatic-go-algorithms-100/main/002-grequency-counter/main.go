package main

import "fmt"

func Frequencies(nums []int) map[int]int {
	freq := make(map[int]int)

	for _, n := range nums {
		freq[n]++
	}

	return freq
}

func main() {
	fmt.Println(Frequencies([]int{1, 2, 1, 3, 2, 1})) // map[1:3 2:2 3:1]
	fmt.Println(Frequencies([]int{-1, -1, 0}))        // map[-1:2 0:1]
	fmt.Println(Frequencies([]int{5}))                // map[5:1]
	fmt.Println(Frequencies([]int{}))                 // map[]
}
