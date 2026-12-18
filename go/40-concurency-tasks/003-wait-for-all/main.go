package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type wait struct {
	once    sync.Once
	counter atomic.Int64
	notify  chan struct{}
	done    chan struct{}
}

func (w *wait) Go(f func()) {
	w.counter.Add(1)

	w.once.Do(func() {
		w.notify = make(chan struct{})
		w.done = make(chan struct{})
	})

	go func() {
		select {
		case <-w.done:
			return
		default:
			select {
			case <-w.done:
				return
			case w.notify <- struct{}{}:
			}
		}
		f()
		w.counter.Add(-1)
		select {
		case <-w.done:
			return
		default:
			select {
			case <-w.done:
				return
			case w.notify <- struct{}{}:
			}
		}
	}()
}

func (w *wait) Wait() {
	w.once.Do(func() {
		w.notify = make(chan struct{})
		w.done = make(chan struct{})
	})

	defer close(w.done)

	if w.counter.Load() == 0 {
		return
	}
	for range w.notify {
		if w.counter.Load() == 0 {
			return
		}
	}
}

func ExecuteAll(tasks []func() int) []int {
	w := wait{}
	res := make([]int, len(tasks))

	for i, t := range tasks {
		w.Go(func() {
			res[i] = t()
		})
	}

	w.Wait()

	return res
}

func main() {
	tasks := []func() int{
		func() int {
			time.Sleep(300 * time.Millisecond)
			return 10
		},
		func() int {
			time.Sleep(100 * time.Millisecond)
			return 20
		},
		func() int {
			time.Sleep(200 * time.Millisecond)
			return 30
		},
	}

	start := time.Now()

	fmt.Println(ExecuteAll(tasks))
	fmt.Println(time.Since(start))

	fmt.Println(ExecuteAll(nil)) // []
}
