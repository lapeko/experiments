package main

import (
	"fmt"
	"iter"
	"slices"
)

// Implement Peekable and NewPeekable here.
type Peekable[T any] struct {
	nextRequired bool
	current      T
	ok           bool
	next         func() (T, bool)
	stop         func()
}

func NewPeekable[T any](seq iter.Seq[T]) *Peekable[T] {
	next, stop := iter.Pull(seq)

	return &Peekable[T]{
		nextRequired: true,
		ok:           true,
		next:         next,
		stop:         stop,
	}
}

func (p *Peekable[T]) Peek() (T, bool) {
	if p.nextRequired {
		p.current, p.ok = p.next()
		p.nextRequired = false
	}
	return p.current, p.ok
}

func (p *Peekable[T]) Next() (T, bool) {
	if p.nextRequired && p.ok {
		p.current, p.ok = p.next()
	}
	p.nextRequired = true
	return p.current, p.ok
}

func (p *Peekable[T]) Stop() {
	p.stop()
}

func main() {
	it := NewPeekable(slices.Values([]int{10, 20, 30}))
	defer it.Stop()

	fmt.Println(it.Peek()) // 10 true
	fmt.Println(it.Peek()) // 10 true
	fmt.Println(it.Next()) // 10 true
	fmt.Println(it.Next()) // 20 true
	fmt.Println(it.Peek()) // 30 true
	fmt.Println(it.Next()) // 30 true
	fmt.Println(it.Next()) // 0 false
	fmt.Println(it.Peek()) // 0 false

	source := func(yield func(int) bool) {
		for i := 1; i <= 5; i++ {
			fmt.Println("Produced:", i)
			if !yield(i) {
				return
			}
		}
	}

	p := NewPeekable(source)
	defer p.Stop()

	fmt.Println(p.Peek())
	fmt.Println(p.Peek())
	fmt.Println(p.Next())

	// Produced: 1
	// 1 true
	// 1 true
	// 1 true
}
