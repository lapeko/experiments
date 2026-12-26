package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Task
// - Implement a lock-free counter that never becomes negative.
//
// Requirements
// - Add(delta) adds delta to the current value and returns true.
// - If the resulting value would be negative, Add(delta) returns
//   false without changing the counter.
// - Value() returns the current counter value.
// - All operations must be safe for concurrent calls.
// - Use atomic operations and CAS without mutexes or channels.
//
// Assumptions
// - The initial value is non-negative.
// - Integer overflow is not considered.

type Counter struct {
	n *atomic.Int64
}

func NewCounter(initial int64) *Counter {
	n := new(atomic.Int64)
	n.Store(initial)
	return &Counter{n: n}
}

func (c *Counter) Add(delta int64) bool {
	for {
		current := c.n.Load()
		if current+delta < 0 {
			return false
		}
		if c.n.CompareAndSwap(current, current+delta) {
			return true
		}
	}
}

func (c *Counter) Value() int64 {
	return c.n.Load()
}

func main() {
	// Test 1: Sequential operations

	c := NewCounter(10)

	fmt.Println(c.Add(5))  // true
	fmt.Println(c.Value()) // 15

	fmt.Println(c.Add(-10)) // true
	fmt.Println(c.Value())  // 5

	fmt.Println(c.Add(-6)) // false
	fmt.Println(c.Value()) // 5

	// Test 2: Concurrent increments

	c2 := NewCounter(0)

	var wg sync.WaitGroup

	for range 1000 {
		wg.Go(func() {
			c2.Add(1)
		})
	}

	wg.Wait()

	fmt.Println(c2.Value()) // 1000

	// Test 3: Concurrent decrements

	c3 := NewCounter(500)

	var succeeded atomic.Int64
	var rejected atomic.Int64

	for range 1000 {
		wg.Go(func() {
			if c3.Add(-1) {
				succeeded.Add(1)
			} else {
				rejected.Add(1)
			}
		})
	}

	wg.Wait()

	fmt.Println("Value:", c3.Value())           // 0
	fmt.Println("Succeeded:", succeeded.Load()) // 500
	fmt.Println("Rejected:", rejected.Load())   // 500
}
