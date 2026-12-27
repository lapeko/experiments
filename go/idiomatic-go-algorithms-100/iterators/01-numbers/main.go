package main

import "fmt"

func Numbers(yield func(int) bool) {
	for i := 1; i <= 5; i++ {
		if !yield(i) {
			return
		}
	}
}

func main() {
	for n := range Numbers {
		fmt.Println(n)
	}
	// 1 2 3 4 5 (one per line)

	fmt.Println("---")

	for n := range Numbers {
		fmt.Println(n)
		if n == 3 {
			break
		}
	}
	// 1 2 3 (one per line)
}
