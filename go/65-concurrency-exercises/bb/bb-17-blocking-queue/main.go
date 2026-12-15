package main

import "sync"

type Queue struct {
	mu       *sync.Mutex
	condMin  *sync.Cond
	condMax  *sync.Cond
	slice    []int
	capacity int
}

func NewQueue(capacity int) *Queue {
	var mu sync.Mutex
	return &Queue{
		mu:       &mu,
		capacity: capacity,
		slice:    make([]int, 0, capacity),
		condMin:  sync.NewCond(&mu),
		condMax:  sync.NewCond(&mu),
	}
}

func (q *Queue) Push(value int) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for {
		if len(q.slice) < q.capacity {
			q.slice = append(q.slice, value)
			q.condMin.Signal()
			return
		}

		q.condMax.Wait()
	}
}

func (q *Queue) Pop() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	for {
		if len(q.slice) > 0 {
			res := q.slice[0]
			q.slice = q.slice[1:]
			q.condMax.Signal()
			return res
		}

		q.condMin.Wait()
	}
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.slice)
}
