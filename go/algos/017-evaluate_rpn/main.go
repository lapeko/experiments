package main

import (
	"fmt"
	"strconv"
)

type Stack interface {
	Push(int)
	Pop() int
}

type stack struct {
	s []int
}

func NewStack() Stack {
	return &stack{s: make([]int, 0)}
}

func (s *stack) Push(n int) {
	s.s = append(s.s, n)
}

func (s *stack) Pop() int {
	n := s.s[len(s.s)-1]
	s.s = s.s[:len(s.s)-1]
	return n
}

func evalRPN(tokens []string) int {
	st := NewStack()

	for _, ch := range tokens {
		switch ch {
		case "+":
			st.Push(st.Pop() + st.Pop())
		case "-":
			n2 := st.Pop()
			n1 := st.Pop()
			st.Push(n1 - n2)
		case "*":
			st.Push(st.Pop() * st.Pop())
		case "/":
			n2 := st.Pop()
			n1 := st.Pop()
			st.Push(n1 / n2)
		default:
			n, _ := strconv.Atoi(ch)
			st.Push(n)
		}
	}

	return st.Pop()
}

func main() {
	fmt.Println(evalRPN([]string{"2", "1", "+", "3", "*"}))           // 9
	fmt.Println(evalRPN([]string{"4", "13", "5", "/", "+"}))          // 6
	fmt.Println(evalRPN([]string{"5", "3", "-"}))                     // 2
	fmt.Println(evalRPN([]string{"3", "5", "-"}))                     // -2
	fmt.Println(evalRPN([]string{"-7", "3", "/"}))                    // -2
	fmt.Println(evalRPN([]string{"42"}))                              // 42
	fmt.Println(evalRPN([]string{"2", "3", "+", "4", "5", "+", "*"})) // 45
	fmt.Println(evalRPN([]string{"10", "2", "/", "3", "-"}))          // 2
	fmt.Println(evalRPN([]string{"3", "3", "-"}))                     // 0
}
