package main

import "fmt"

func inPlaceReverse(slice []int) {
	for head, tail := 0, len(slice)-1; head < tail; head++ {
		slice[tail], slice[head] = slice[head], slice[tail]
		tail--
	}
}

func main() {
	a := []int{1, 2, 3, 4}
	b := []int{1, 2, 3, 4, 5}
	inPlaceReverse(a)
	inPlaceReverse(b)
	fmt.Println(a)
	fmt.Println(b)
}
