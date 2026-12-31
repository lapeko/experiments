package main

import "fmt"

// Implement Optional, Some, None and Get here.
type Optional[T any] struct {
	ok    bool
	value T
}

func (o Optional[T]) Get() (T, bool) {
	return o.value, o.ok
}

func Some[T any](value T) Optional[T] {
	return Optional[T]{value: value, ok: true}
}

func None[T any]() Optional[T] {
	return Optional[T]{}
}

func main() {
	fmt.Println(Some(42).Get())    // 42 true
	fmt.Println(Some(0).Get())     // 0 true
	fmt.Println(None[int]().Get()) // 0 false

	fmt.Println(Some("").Get())       // "" true
	fmt.Println(None[string]().Get()) // "" false

	fmt.Println(Some([]int{1, 2}).Get()) // [1 2] true
	fmt.Println(None[[]int]().Get())     // [] false

	fmt.Println(Some[*int](nil).Get()) // <nil> true
	fmt.Println(None[*int]().Get())    // <nil> false

	var empty Optional[int]
	fmt.Println(empty.Get()) // 0 false
}
