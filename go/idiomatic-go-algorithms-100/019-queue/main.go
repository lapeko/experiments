package main

import "fmt"

// Implement an integer queue with FIFO semantics.
// Requirements
// - Enqueue adds an element to the back.
// - Dequeue removes and returns the first element.
// - Front returns the first element without removing it.
// - Both Dequeue and Front return (0, false) for an empty queue.
// - All operations must have amortized O(1) time complexity.

type Queue struct {
	items []int
}

func (q *Queue) Enqueue(value int) {
	q.items = append(q.items, value)
}

func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	first := q.items[0]
	q.items = q.items[1:]
	return first, true
}

func (q *Queue) Front() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	return q.items[0], true
}

func main() {
	var q Queue

	fmt.Println(q.Dequeue()) // 0 false
	fmt.Println(q.Front())   // 0 false

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	fmt.Println(q.Front())   // 10 true
	fmt.Println(q.Dequeue()) // 10 true
	fmt.Println(q.Dequeue()) // 20 true
	fmt.Println(q.Front())   // 30 true

	q.Enqueue(40)

	fmt.Println(q.Dequeue()) // 30 true
	fmt.Println(q.Dequeue()) // 40 true
	fmt.Println(q.Dequeue()) // 0 false
}
