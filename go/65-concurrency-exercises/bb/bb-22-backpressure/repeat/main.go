package main

// Problem statement
// Implement a concurrency-safe FIFO queue with a fixed maximum capacity, supporting both blocking and non-blocking submission.
// Requirements
// - Submit(task) adds a task to the queue. Blocks if the queue is full.
// - TrySubmit(task) adds a task and returns true if space is available. Otherwise, returns false immediately.
// - Next() removes and returns the oldest task. Blocks if the queue is empty.
// - Len() returns the current number of queued tasks.

type Queue struct {
	ch chan int
}

func NewQueue(capacity int) *Queue {
	return &Queue{ch: make(chan int, capacity)}
}

func (q *Queue) Submit(task int) {
	q.ch <- task
}

func (q *Queue) TrySubmit(task int) bool {
	select {
	case q.ch <- task:
		return true
	default:
		return false
	}
}

func (q *Queue) Next() int {
	return <-q.ch
}

func (q *Queue) Len() int {
	return len(q.ch)
}
