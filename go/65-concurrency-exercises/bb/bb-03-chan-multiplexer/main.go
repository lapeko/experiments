package main

import (
	"fmt"
	"time"
)

func multiplex(a, b, c <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for a != nil || b != nil || c != nil {
			select {
			case n, ok := <-a:
				if !ok {
					a = nil
				} else {
					out <- n
				}
			case n, ok := <-b:
				if !ok {
					b = nil
				} else {
					out <- n
				}
			case n, ok := <-c:
				if !ok {
					c = nil
				} else {
					out <- n
				}
			}
		}
	}()

	return out
}

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	// ch3 := make(chan int)
	ch3 := chan int(nil)

	out := multiplex(ch1, ch2, ch3)

	go func() {
		defer close(ch1)
		for i := range 9 {
			time.Sleep(100 * time.Millisecond)
			ch1 <- i + 1
		}
	}()

	go func() {
		defer close(ch2)
		for i := range 2 {
			time.Sleep(100 * time.Millisecond)
			ch2 <- (i + 1) * 10
		}
	}()

	// go func() {
	// 	defer close(ch3)
	// 	for i := range 3 {
	// 		time.Sleep(1000 * time.Millisecond)
	// 		ch3 <- (i + 1) * 100
	// 	}
	// }()

	for n := range out {
		fmt.Println(n)
	}
}
