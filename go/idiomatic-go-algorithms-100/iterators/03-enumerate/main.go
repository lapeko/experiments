package main

import (
	"fmt"
	"iter"
)

// Implement Enumerate here.
func Enumerate(words []string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, w := range words {
			if !yield(i, w) {
				return
			}
		}
	}
}

func main() {
	words := []string{"Go", "Python", "Rust"}

	seq := Enumerate(words)

	for i, word := range seq {
		fmt.Println(i, word)
	}
	// 0 Go
	// 1 Python
	// 2 Rust

	for i, word := range seq {
		fmt.Println(i, word)
		if i == 1 {
			break
		}
	}
	// 0 Go
	// 1 Python

	for i, word := range Enumerate([]string{}) {
		fmt.Println(i, word)
	}
	// No output
}
