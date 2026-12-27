package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement FindFirst here.
// func FindFirst[K, V any](seq iter.Seq2[K, V], condition func(s V) bool) (K, V, bool) {
// 	var (
// 		key K
// 		val V
// 	)
//
// 	for k, v := range seq {
// 		if condition(v) {
// 			return k, v, true
// 		}
// 	}
//
// 	return key, val, false
// }

// func FindFirst[K, V any](seq iter.Seq2[K, V], condition func(s V) bool) (K, V, bool) {
// 	var (
// 		key        K
// 		val        V
// 		next, stop = iter.Pull2(seq)
// 	)
// 	defer stop()
//
// 	for k, v, ok := next(); ok; k, v, ok = next() {
// 		if condition(v) {
// 			return k, v, true
// 		}
// 	}
//
// 	return key, val, false
// }

func FindFirst[K, V any](seq iter.Seq2[K, V], condition func(s V) bool) (key K, val V, ok bool) {
	seq(func(k K, v V) bool {
		if condition(v) {
			key = k
			val = v
			ok = true
			return false
		}
		return true
	})
	return
}

func main() {
	words := []string{"Go", "Rust", "Python", "Java"}

	fmt.Println(FindFirst(slices.All(words), func(s string) bool {
		return len(s) > 3
	}))
	// 1 Rust true

	nums := []int{10, 20, 30, 40}

	fmt.Println(FindFirst(slices.All(nums), func(n int) bool {
		return n > 20
	}))
	// 2 30 true

	fmt.Println(FindFirst(slices.All(nums), func(n int) bool {
		return n > 100
	}))
	// 0 0 false

	source := func(yield func(string, int) bool) {
		defer fmt.Println("Closed")

		for i, key := range []string{"a", "b", "c"} {
			fmt.Println("Produced:", key)
			if !yield(key, i+1) {
				return
			}
		}
	}

	fmt.Println(FindFirst(source, func(n int) bool {
		return n == 2
	}))
	// Produced: a
	// Produced: b
	// Closed
	// b 2 true
}
