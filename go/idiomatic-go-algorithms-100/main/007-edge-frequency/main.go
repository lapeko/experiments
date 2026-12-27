package main

import "fmt"

type Edge struct {
	From int
	To   int
}

func EdgeFrequency(edges []Edge) map[Edge]int {
	m := make(map[Edge]int)
	for _, e := range edges {
		m[e]++
	}
	return m
}

func main() {
	fmt.Println(EdgeFrequency([]Edge{{1, 2}, {2, 3}, {1, 2}})) // map[{1 2}:2 {2 3}:1]
	fmt.Println(EdgeFrequency([]Edge{{1, 2}, {2, 1}}))         // map[{1 2}:1 {2 1}:1]
	fmt.Println(EdgeFrequency([]Edge{{1, 1}, {1, 1}}))         // map[{1 1}:2]
	fmt.Println(EdgeFrequency([]Edge{}))                       // map[]
}
