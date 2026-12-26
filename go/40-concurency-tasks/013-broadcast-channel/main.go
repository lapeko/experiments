package main

import (
	"fmt"
	"sync"
)

// Task
// - Implement a broadcaster that distributes published values
//   to all subscribers.
//
// Requirements
// - Every subscriber receives each published value exactly once.
// - Publish() returns after delivering the value to all subscribers.
// - Concurrent Publish() calls must be safe.
// - Close() closes all subscriber channels.
//
// Assumptions
// - All subscriptions are made before publication begins.
// - Subscribers continuously consume messages.
// - Close() is called once, after all publications complete.
// - No Subscribe() or Publish() calls occur after Close().
// - Message order does not matter.

type Broadcaster struct {
	subscriptions []chan int
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{subscriptions: make([]chan int, 0)}
}

func (b *Broadcaster) Subscribe() <-chan int {
	ch := make(chan int)
	b.subscriptions = append(b.subscriptions, ch)
	return ch
}

func (b *Broadcaster) Publish(value int) {
	for _, ch := range b.subscriptions {
		ch <- value
	}
}

func (b *Broadcaster) Close() {
	for _, sub := range b.subscriptions {
		close(sub)
	}
}

func main() {
	b := NewBroadcaster()

	sub1 := b.Subscribe()
	sub2 := b.Subscribe()
	sub3 := b.Subscribe()

	var subscribers sync.WaitGroup

	for i, ch := range []<-chan int{sub1, sub2, sub3} {
		subscribers.Go(func() {
			var received []int

			for value := range ch {
				received = append(received, value)
			}

			fmt.Printf("Subscriber %d: %v\n", i+1, received)
		})
	}

	var publishers sync.WaitGroup

	for i := 1; i <= 5; i++ {
		publishers.Go(func() {
			b.Publish(i)
		})
	}

	publishers.Wait()
	b.Close()
	subscribers.Wait()

	// Expected:
	// Subscriber 1: [1 2 3 4 5]
	// Subscriber 2: [1 2 3 4 5]
	// Subscriber 3: [1 2 3 4 5]
	// Values may appear in any order.
}
