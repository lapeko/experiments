package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func largestNumber(nums []int) string {
	strngs := make([]string, len(nums))
	for i, n := range nums {
		strngs[i] = strconv.Itoa(n)
	}
	slices.SortFunc(strngs, func(a, b string) int {
		return cmp.Compare(b+a, a+b)
	})
	for len(strngs) > 1 && strngs[0] == "0" {
		strngs = strngs[1:]
	}
	return strings.Join(strngs, "")
}

func main() {
	fmt.Println(largestNumber([]int{10, 2}))           // "210"
	fmt.Println(largestNumber([]int{3, 30, 34, 5, 9})) // "9534330"
	fmt.Println(largestNumber([]int{0, 0}))            // "0"
	fmt.Println(largestNumber([]int{1}))               // "1"
	fmt.Println(largestNumber([]int{0}))               // "0"
	fmt.Println(largestNumber([]int{123, 12}))         // "12321"
	fmt.Println(largestNumber([]int{12, 123}))         // "12321"
	fmt.Println(largestNumber([]int{12, 121}))         // "12121"
	fmt.Println(largestNumber([]int{121, 12}))         // "12121"
	fmt.Println(largestNumber([]int{8308, 830}))       // "8308830"
	fmt.Println(largestNumber([]int{9, 91, 90}))       // "99190"
	fmt.Println(largestNumber([]int{0, 1, 0}))         // "100"
	fmt.Println(largestNumber([]int{3, 33, 333}))      // "333333"
	fmt.Println(largestNumber([]int{432, 43243}))      // "43243432"
}
