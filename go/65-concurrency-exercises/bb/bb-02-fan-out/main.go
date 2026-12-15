package main

import (
	"fmt"
	"sync"
)

func fanOut(input <-chan int, workers int) []<-chan int {
	if workers <= 0 {
		return nil
	}

	outs := make([]<-chan int, workers)

	for i := range workers {
		out := make(chan int)
		outs[i] = out

		go func() {
			defer close(out)

			for n := range input {
				out <- n * 2
			}
		}()
	}

	return outs
}

func main() {
	in := make(chan int)

	go func() {
		defer close(in)
		for i := range 10 {
			in <- i
		}
	}()

	outs := fanOut(in, 3)

	var wg sync.WaitGroup
	for _, out := range outs {
		wg.Go(func() {
			for n := range out {
				fmt.Println(n)
			}
		})
	}

	wg.Wait()
	fmt.Println("Done")
}
