package main

import "fmt"

func topKFrequent(nums []int, k int) []int {
	numFreq := make(map[int]int)
	maxFreq := 0

	for _, n := range nums {
		numFreq[n]++
		maxFreq = max(maxFreq, numFreq[n])
	}

	freqNums := make(map[int][]int)

	for k, v := range numFreq {
		freqNums[v] = append(freqNums[v], k)
	}

	res := make([]int, 0, k)
	for {
		if sl, ok := freqNums[maxFreq]; ok {
			res = append(res, sl[0])
			if len(res) == k {
				return res
			}
			if len(sl) == 1 {
				delete(freqNums, maxFreq)
			} else {
				freqNums[maxFreq] = freqNums[maxFreq][1:]
			}
		} else {
			maxFreq--
		}
	}
}

func main() {
	fmt.Println(topKFrequent([]int{1, 1, 1, 2, 2, 3}, 2))   // [1 2]
	fmt.Println(topKFrequent([]int{1}, 1))                  // [1]
	fmt.Println(topKFrequent([]int{1, 2, 2, 3, 3, 3}, 1))   // [3]
	fmt.Println(topKFrequent([]int{4, 4, 4, 5, 5, 6}, 2))   // [4 5]
	fmt.Println(topKFrequent([]int{-1, -1, -2, -2, -2}, 1)) // [-2]
	fmt.Println(topKFrequent([]int{1, 2, 3, 4}, 4))         // [1 2 3 4]
	fmt.Println(topKFrequent([]int{7, 7, 7, 7}, 1))         // [7]
	fmt.Println(topKFrequent([]int{0, 0, 1, 1, 1, 2}, 2))   // [0 1]
}
