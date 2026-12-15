package main

import (
	"context"
)

type actionType string

const (
	INC actionType = "inc"
	DEC actionType = "dec"
	VAL actionType = "val"
)

type request struct {
	action actionType
	reply  chan int
}

type Counter struct {
	ctx      context.Context
	counter  int
	requests chan request
}

func NewCounter(ctx context.Context) *Counter {
	c := &Counter{ctx: ctx, requests: make(chan request)}
	c.run()
	return c
}

func (c *Counter) Inc() {
	ch := make(chan int)
	c.requests <- request{action: INC, reply: ch}
	<-ch
}

func (c *Counter) Dec() {
	ch := make(chan int)
	c.requests <- request{action: DEC, reply: ch}
	<-ch
}

func (c *Counter) Value() int {
	ch := make(chan int)
	c.requests <- request{action: VAL, reply: ch}
	return <-ch
}

func (c *Counter) run() {
	go func() {
		defer close(c.requests)

		for {
			select {
			case <-c.ctx.Done():
				return
			case r := <-c.requests:
				switch r.action {
				case INC:
					c.counter++
				case DEC:
					c.counter--
				}
				r.reply <- c.counter
			}
		}
	}()
}
