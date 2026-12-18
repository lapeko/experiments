package main

import "fmt"

func Generate(nums []int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)

		for _, n := range nums {
			ch <- n
		}
	}()

	return ch
}

func Square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()

	return out
}

func Collect(in <-chan int) []int {
	res := make([]int, 0)

	for n := range in {
		res = append(res, n)
	}

	return res
}

func main() {
	a := []int{1, 2, 3, 4, 5}

	fmt.Println(Collect(Square(Generate(a))))
}
