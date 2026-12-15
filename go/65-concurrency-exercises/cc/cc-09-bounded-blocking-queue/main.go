package main

import "sync"

type Queue struct {
	mu       *sync.Mutex
	once     sync.Once
	slice    []int
	capacity int
	stoped   bool
	condIn   sync.Cond
	condOut  sync.Cond
}

func NewQueue(capacity int) *Queue {
	mu := new(sync.Mutex)
	return &Queue{
		mu:       mu,
		slice:    make([]int, 0, capacity),
		capacity: capacity,
		condIn:   *sync.NewCond(mu),
		condOut:  *sync.NewCond(mu),
	}
}

func (q *Queue) Push(value int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.slice) == q.capacity {
		if q.stoped {
			return false
		}
		q.condIn.Wait()
	}

	if q.stoped {
		return false
	}

	q.slice = append(q.slice, value)
	q.condOut.Signal()
	return true
}

func (q *Queue) Pop() (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.slice) == 0 {
		if q.stoped {
			return 0, false
		}
		q.condOut.Wait()
	}

	n := q.slice[0]
	q.slice = q.slice[1:]
	q.condIn.Signal()
	return n, true
}

func (q *Queue) Close() {
	q.once.Do(func() {
		q.mu.Lock()
		defer q.mu.Unlock()

		q.stoped = true
		q.condOut.Broadcast()
		q.condIn.Broadcast()
	})
}
