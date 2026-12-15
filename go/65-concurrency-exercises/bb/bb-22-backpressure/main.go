package main

type Queue struct {
	cap   int
	queue chan int
}

func NewQueue(capacity int) *Queue {
	return &Queue{cap: capacity, queue: make(chan int, capacity)}
}

func (q *Queue) Submit(task int) {
	q.queue <- task
}

func (q *Queue) TrySubmit(task int) bool {
	select {
	case q.queue <- task:
		return true
	default:
		return false
	}
}

func (q *Queue) Next() int {
	return <-q.queue
}

func (q *Queue) Len() int {
	return len(q.queue)
}
