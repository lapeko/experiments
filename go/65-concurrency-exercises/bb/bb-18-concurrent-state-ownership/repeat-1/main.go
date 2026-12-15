package main

import "context"

type operation string

const (
	INC operation = "inc"
	DEC operation = "dec"
	VAL operation = "val"
)

type Counter struct {
	counter int
	events  chan operation
	value   chan int
}

func NewCounter(ctx context.Context) *Counter {
	c := &Counter{
		events: make(chan operation),
		value:  make(chan int),
	}
	c.runBackroud(ctx)
	return c
}

func (c *Counter) Inc() {
	c.events <- INC
	<-c.value
}

func (c *Counter) Dec() {
	c.events <- DEC
	<-c.value
}

func (c *Counter) Value() int {
	c.events <- VAL
	return <-c.value
}

func (c *Counter) runBackroud(ctx context.Context) {
	go func() {
		defer close(c.events)
		defer close(c.value)

		for {
			select {
			case <-ctx.Done():
				return
			case op := <-c.events:
				switch op {
				case INC:
					c.counter++
				case DEC:
					c.counter--
				}
				c.value <- c.counter
			}
		}
	}()
}
