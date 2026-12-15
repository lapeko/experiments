package main

import (
	"fmt"
	"math"
	"sync"
)

func fanIn(inputs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, in := range inputs {
		wg.Go(func() {
			for n := range in {
				out <- n
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	in1 := make(chan int)
	in2 := make(chan int)
	in3 := make(chan int)

	ins := []chan int{in1, in2, in3}

	for i, ch := range ins {
		go func() {
			defer close(ch)
			for j := range 9 {
				ch <- (j + 1) * int(math.Pow10(i))
			}
		}()
	}

	out := fanIn(in1, in2, in3)

	for n := range out {
		fmt.Println(n)
	}

	fmt.Println("Done")
}
