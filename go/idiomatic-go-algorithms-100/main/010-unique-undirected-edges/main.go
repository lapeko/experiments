package main

import "fmt"

func CountEdges(edges [][2]int) int {
	m := make(map[[2]int]struct{})
	for _, e := range edges {
		a, b := e[0], e[1]
		key := [2]int{min(a, b), max(a, b)}
		m[key] = struct{}{}
	}
	return len(m)
}

func main() {
	fmt.Println(CountEdges([][2]int{{1, 2}, {2, 1}, {3, 4}}))         // 2
	fmt.Println(CountEdges([][2]int{{1, 1}, {1, 1}}))                 // 1
	fmt.Println(CountEdges([][2]int{{1, 2}, {2, 1}, {2, 3}, {3, 2}})) // 2
	fmt.Println(CountEdges([][2]int{{-1, 2}, {2, -1}}))               // 1
	fmt.Println(CountEdges([][2]int{}))                               // 0
}
