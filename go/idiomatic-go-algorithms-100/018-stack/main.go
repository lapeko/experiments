package main

import "fmt"

// Implement an integer stack with LIFO semantics.
//
// Requirements
// - Push adds an element.
// - Pop removes and returns the last element.
// - Peek returns the last element without removing it.
// - Both Pop and Peek return (0, false) for an empty stack.
// - All operations must have amortized O(1) time complexity.

type Stack struct {
	s []int
}

func (s *Stack) Push(value int) {
	s.s = append(s.s, value)
}

func (s *Stack) Pop() (int, bool) {
	if len(s.s) == 0 {
		return 0, false
	}
	v := s.s[len(s.s)-1]
	s.s = s.s[:len(s.s)-1]
	return v, true
}

func (s *Stack) Peek() (int, bool) {
	if len(s.s) == 0 {
		return 0, false
	}
	return s.s[len(s.s)-1], true
}

func main() {
	var s Stack

	fmt.Println(s.Pop())  // 0 false
	fmt.Println(s.Peek()) // 0 false

	s.Push(10)
	s.Push(20)
	s.Push(30)

	fmt.Println(s.Peek()) // 30 true
	fmt.Println(s.Pop())  // 30 true
	fmt.Println(s.Pop())  // 20 true
	fmt.Println(s.Peek()) // 10 true

	s.Push(40)

	fmt.Println(s.Pop()) // 40 true
	fmt.Println(s.Pop()) // 10 true
	fmt.Println(s.Pop()) // 0 false
}
