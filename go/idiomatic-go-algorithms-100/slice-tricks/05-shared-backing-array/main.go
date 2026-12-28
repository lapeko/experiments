package main

import "fmt"

func main() {
	a := make([]int, 3, 6)
	copy(a, []int{1, 2, 3})

	b := a[1:len(a):len(a)] // Modify this line

	c := append(b, 4)
	d := append(a, 5)

	c[0] = 100

	fmt.Println(a) // [1 2 3]
	fmt.Println(b) // [2 3]
	fmt.Println(c) // [100 3 4]
	fmt.Println(d) // [1 2 3 5]
}
