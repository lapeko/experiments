package main

import "fmt"

type Temperature float64
type Score int

// Implement a generic Clamp function that restricts a value to a given range.
//
// Requirements
// - Support all signed integer and floating-point types.
// - Support user-defined types with compatible underlying types.
// - Return a value of the original type.
// - Assume the lower bound is always less than or equal to the upper bound.

type Int interface {
	~int8 | ~int
}

type Float interface {
	~float32 | ~float64
}

type Number interface {
	Int | Float
}

func Clamp[T Number](v, low, high T) T {
	return max(min(v, high), low)
}

func main() {
	fmt.Println(Clamp(5, 0, 10))  // 5
	fmt.Println(Clamp(-5, 0, 10)) // 0
	fmt.Println(Clamp(15, 0, 10)) // 10
	fmt.Println(Clamp(3.5, 0, 2)) // 2

	fmt.Println(Clamp(int8(-10), -5, 5))   // -5
	fmt.Println(Clamp(float32(1.5), 0, 1)) // 1

	var temperature Temperature = Clamp(Temperature(42.5), 10, 40)
	var score Score = Clamp(Score(150), 0, 100)

	fmt.Println(temperature) // 40
	fmt.Println(score)       // 100
}
