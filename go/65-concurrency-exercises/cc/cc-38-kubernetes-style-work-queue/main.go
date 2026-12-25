package main

import (
	"sync"
)

// Requirements
// - Add(key) adds a key to the queue. If the key is already waiting, ignore the duplicate.
// - Get() removes and returns the next key in FIFO order. If the queue is empty, it blocks.
// - A key returned by Get() is considered processing until Done(key) is called. The same key must never be processed concurrently.
// - If Add(key) is called while that key is being processed, enqueue it again once Done(key) is called, regardless of how many times it was added during processing.
// - Close() waits until all queued and processing keys have been fully processed. After draining, Get() returns ("", false).
// All methods must be concurrency-safe. Close() is called once, after all producers finish. Consumers continue processing until Get() returns false.

type WorkQueue struct {
	once         sync.Once
	mu           *sync.Mutex
	readyQueue   []string
	readyMap     map[string]struct{}
	waitMap      map[string]struct{}
	processedMap map[string]struct{}
	cond         *sync.Cond
	stop         bool
	done         chan struct{}
}

func NewWorkQueue() *WorkQueue {
	mu := new(sync.Mutex)

	return &WorkQueue{
		mu:           mu,
		readyQueue:   make([]string, 0),
		readyMap:     make(map[string]struct{}),
		waitMap:      make(map[string]struct{}),
		processedMap: make(map[string]struct{}),
		cond:         sync.NewCond(mu),
		done:         make(chan struct{}),
	}
}

func (q *WorkQueue) Add(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if _, ok := q.readyMap[key]; ok {
		return
	}
	if _, ok := q.waitMap[key]; ok {
		return
	}
	if _, ok := q.processedMap[key]; ok {
		q.waitMap[key] = struct{}{}
		return
	}
	q.readyQueue = append(q.readyQueue, key)
	q.readyMap[key] = struct{}{}
	q.cond.Signal()
}

func (q *WorkQueue) Get() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.readyQueue) == 0 {
		if q.stop && len(q.processedMap) == 0 {
			q.once.Do(func() {
				close(q.done)
			})
			return "", false
		}
		q.cond.Wait()
	}

	key := q.readyQueue[0]
	q.readyQueue = q.readyQueue[1:]
	q.processedMap[key] = struct{}{}
	delete(q.readyMap, key)

	return key, true
}

func (q *WorkQueue) Done(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if _, ok := q.processedMap[key]; !ok {
		return
	}

	defer func() {
		if q.stop && len(q.readyQueue) == 0 && len(q.processedMap) == 0 {
			q.cond.Broadcast()
		} else {
			q.cond.Signal()
		}
	}()

	delete(q.processedMap, key)

	if _, ok := q.waitMap[key]; !ok {
		return
	}

	delete(q.waitMap, key)
	q.readyQueue = append(q.readyQueue, key)
	q.readyMap[key] = struct{}{}
}

func (q *WorkQueue) Close() {
	q.mu.Lock()
	q.stop = true
	q.mu.Unlock()

	q.cond.Broadcast()
	<-q.done
}
