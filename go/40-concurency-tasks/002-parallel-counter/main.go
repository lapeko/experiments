package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func ParallelSum(nums []int, workers int) int {
	if workers > len(nums) {
		workers = len(nums)
	}
	sizes := []int{0}
	for i := 1; i < workers; i++ {
		sizes = append(sizes, len(nums)*i/workers)
	}
	sizes = append(sizes, len(nums))

	var sum atomic.Int64
	var wg sync.WaitGroup

	for lIdx, r := range sizes[1:] {
		wg.Go(func() {
			s := int64(0)
			for _, n := range nums[sizes[lIdx]:r] {
				s += int64(n)
			}

			sum.Add(s)
		})
	}

	wg.Wait()

	return int(sum.Load())
}

func main() {
	fmt.Println(ParallelSum([]int{1, 2, 3, 4, 5}, 2)) // 15
	fmt.Println(ParallelSum([]int{1, 2, 3}, 10))      // 6
	fmt.Println(ParallelSum([]int{}, 4))              // 0
	fmt.Println(ParallelSum([]int{-5, 10, -3}, 2))    // 2
	fmt.Println(ParallelSum([]int{42}, 1))            // 42
	fmt.Println(ParallelSum([]int{1, 2, 3, 4}, 3))    // 10

	nums := make([]int, 1_000_000)

	for i := range nums {
		nums[i] = i + 1
	}

	fmt.Println(ParallelSum(nums, 8)) // 500000500000
}
