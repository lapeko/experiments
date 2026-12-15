package main

import (
	"fmt"
	"slices"
)

var (
	openBrackets  []rune = []rune{'{', '(', '['}
	closeBrackets []rune = []rune{'}', ')', ']'}
)

func validateBrackets(brackets string) bool {
	stack := make([]int, 0)

	for _, ch := range brackets {
		if index := slices.Index(openBrackets, ch); index != -1 {
			stack = append(stack, index)
			continue
		}

		if len(stack) == 0 {
			return false
		}

		index := slices.Index(closeBrackets, ch)
		top := stack[len(stack)-1]
		if top != index {
			return false
		}

		stack = stack[:len(stack)-1]
	}

	return len(stack) == 0
}

func main() {
	fmt.Println(validateBrackets("{}()[]")) // true
	fmt.Println(validateBrackets("{(})[]")) // false
	fmt.Println(validateBrackets("{([])}")) // true
}
