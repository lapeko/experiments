package main

import "fmt"

// Implement an integer double-ended queue.
// Requirements
// - Support insertion and removal at both ends.
// - Return (0, false) when removing from an empty deque.
// - All operations must have amortized O(1) time complexity.
// - The zero value must be ready to use.

type Deque struct {
	items []int
}

func (d *Deque) PushFront(value int) {
	d.items = append([]int{value}, d.items...)
}

func (d *Deque) PushBack(value int) {
	d.items = append(d.items, value)
}

func (d *Deque) PopFront() (int, bool) {
	if len(d.items) == 0 {
		return 0, false
	}
	front := d.items[0]
	d.items = d.items[1:]
	return front, true
}

func (d *Deque) PopBack() (int, bool) {
	if len(d.items) == 0 {
		return 0, false
	}
	back := d.items[len(d.items)-1]
	d.items = d.items[:len(d.items)-1]
	return back, true
}

func main() {
	var d Deque

	fmt.Println(d.PopFront()) // 0 false
	fmt.Println(d.PopBack())  // 0 false

	d.PushBack(20)
	d.PushFront(10)
	d.PushBack(30)
	d.PushFront(5)

	fmt.Println(d.PopFront()) // 5 true
	fmt.Println(d.PopBack())  // 30 true
	fmt.Println(d.PopFront()) // 10 true
	fmt.Println(d.PopBack())  // 20 true
	fmt.Println(d.PopBack())  // 0 false

	d.PushFront(42)
	fmt.Println(d.PopBack()) // 42 true
}
