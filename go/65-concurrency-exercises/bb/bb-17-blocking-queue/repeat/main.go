package main

import "sync"

type Queue struct {
	mu      *sync.Mutex
	cap     int
	q       []int
	condMin sync.Cond
	condMax sync.Cond
}

func NewQueue(capacity int) *Queue {
	mu := &sync.Mutex{}
	return &Queue{
		mu:      mu,
		cap:     capacity,
		q:       make([]int, 0, capacity),
		condMin: *sync.NewCond(mu),
		condMax: *sync.NewCond(mu),
	}
}

func (q *Queue) Push(value int) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.q) == q.cap {
		q.condMax.Wait()
	}

	q.condMin.Signal()

	q.q = append(q.q, value)
}

func (q *Queue) Pop() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.q) == 0 {
		q.condMin.Wait()
	}

	q.condMax.Signal()

	value := q.q[0]
	q.q = q.q[1:]
	return value
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.q)
}
