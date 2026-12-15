package main

import "sync"

type Queue struct {
	mu       *sync.Mutex
	cap      int
	queue    []int
	condUp   *sync.Cond
	condDown *sync.Cond
}

func NewQueue(capacity int) *Queue {
	mu := &sync.Mutex{}
	return &Queue{
		mu:       mu,
		cap:      capacity,
		queue:    make([]int, 0, capacity),
		condUp:   sync.NewCond(mu),
		condDown: sync.NewCond(mu),
	}
}

func (q *Queue) Submit(task int) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for {
		size := len(q.queue)

		if size == q.cap {
			q.condDown.Wait()
			continue
		}

		q.queue = append(q.queue, task)
		q.condUp.Signal()
		return
	}
}

func (q *Queue) TrySubmit(task int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.queue) == q.cap {
		return false
	}

	q.queue = append(q.queue, task)
	q.condUp.Signal()
	return true
}

func (q *Queue) Next() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	for {
		size := len(q.queue)

		if size == 0 {
			q.condUp.Wait()
			continue
		}

		l := q.queue[0]
		q.queue = q.queue[1:]
		q.condDown.Signal()
		return l
	}
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.queue)
}
