package main

import (
	"fmt"
	"sync"
)

func Process(nums []int, workers int) []int {
	var (
		wg  sync.WaitGroup
		in  = make(chan int)
		out = make(chan int)
	)

	for range workers {
		wg.Go(func() {
			for n := range in {
				out <- n * 10
			}
		})
	}

	go func() {
		defer close(out)
		wg.Wait()
	}()

	go func() {
		defer close(in)

		for _, n := range nums {
			in <- n
		}
	}()

	res := make([]int, 0, len(nums))
	for n := range out {
		res = append(res, n)
	}
	return res
}

func main() {
	fmt.Println(Process([]int{1, 2, 3, 4, 5}, 3)) // [10 20 30 40 50] in any order
	fmt.Println(Process([]int{1, 2}, 10))         // [10 20] in any order
	fmt.Println(Process([]int{2, 2, 2}, 2))       // [20 20 20]
	fmt.Println(Process(nil, 4))                  // []
}
