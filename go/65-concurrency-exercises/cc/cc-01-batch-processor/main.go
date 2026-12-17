package main

import (
	"sync"
	"time"
)

type Event string

type BatchProcessor interface {
	Add(Event)
	Close()
}

type batchProcessor struct {
	mu       sync.Mutex
	ch       chan Event
	notified bool
	done     chan struct{}
}

func NewBatchProcessor(
	batchSize int,
	timeout time.Duration,
	sendBatch func([]Event),
) BatchProcessor {
	b := &batchProcessor{
		ch:   make(chan Event, batchSize),
		done: make(chan struct{}),
	}
	b.run(batchSize, timeout, sendBatch)
	return b
}

func (p *batchProcessor) Add(e Event) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.notified {
		return
	}

	p.ch <- e
}

func (p *batchProcessor) Close() {
	p.mu.Lock()

	if p.notified {
		p.mu.Unlock()
		<-p.done
		return
	}

	p.notified = true
	close(p.ch)
	p.mu.Unlock()

	<-p.done
}

func (p *batchProcessor) run(
	batchSize int,
	timeout time.Duration,
	sendBatch func([]Event),
) {
	go func() {
		batch := make([]Event, 0, batchSize)
		timer := time.NewTimer(timeout)
		defer timer.Stop()

		timer.Stop()
		timerActive := false

		sendBatchWrapper := func() {
			timer.Stop()
			timerActive = false
			if len(batch) == 0 {
				return
			}
			sendBatch(batch)
			batch = batch[:0]
		}

		for {
			select {
			case e, ok := <-p.ch:
				if !ok {
					sendBatchWrapper()
					close(p.done)
					return
				}

				if !timerActive {
					timer.Reset(timeout)
					timerActive = true
				}

				batch = append(batch, e)

				if len(batch) == batchSize {
					sendBatchWrapper()
				}
			case <-timer.C:
				sendBatchWrapper()
			}
		}
	}()
}
