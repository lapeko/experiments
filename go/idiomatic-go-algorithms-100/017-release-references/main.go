package main

import (
	"fmt"
	"slices"
)

func RemoveLast(items []*int, n int) []*int {
	return slices.Delete(items, len(items)-n, len(items))
}

func main() {
	a, b, c, d := 1, 2, 3, 4
	items := []*int{&a, &b, &c, &d}

	res := RemoveLast(items, 2)

	fmt.Println(len(res))         // 2
	fmt.Println(*res[0], *res[1]) // 1 2
	fmt.Println(items[2] == nil)  // true
	fmt.Println(items[3] == nil)  // true

	fmt.Println(len(RemoveLast(res, 0))) // 2
	fmt.Println(len(RemoveLast(res, 2))) // 0
}
