package main

import (
	"fmt"
	"sync"
	"time"
)

type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(capacity int) *Semaphore {
	return &Semaphore{
		ch: make(chan struct{}, capacity),
	}
}

func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.ch
}

func main() {
	s := NewSemaphore(3)
	var wg sync.WaitGroup

	for i := range 10 {
		wg.Go(func() {
			s.Acquire()
			defer s.Release()

			fmt.Println("Working", i+1)
			time.Sleep(time.Second)
		})
	}

	wg.Wait()
}
