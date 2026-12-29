package main

import (
	"sync"
	"time"
)

// Problem statement
// Implement a concurrency-safe event processor that collects individual events into batches and sends them using a provided callback.
// Requirements
// - Add(event) submits an event for background processing.
// - Send a batch when it reaches batchSize or when timeout has elapsed since the first event entered the batch. Never send empty batches.
// - Execute sendBatch() calls sequentially, without overlapping.
// - Close() stops accepting new events, processes all previously accepted events, sends any remaining batch and waits for background processing to finish.
// - Concurrent Add() and Close() calls are allowed. Once admission is closed, Add() ignores new events. Every Close() call waits for completion.

type Event string

type BatchProcessor interface {
	Add(Event)
	Close()
}

type batchProcessor struct {
	mu       sync.Mutex
	events   chan Event
	notified bool
	notifier chan struct{}
	done     chan struct{}
}

func NewBatchProcessor(
	batchSize int,
	timeout time.Duration,
	sendBatch func([]Event),
) BatchProcessor {
	b := &batchProcessor{
		events:   make(chan Event),
		notifier: make(chan struct{}),
		done:     make(chan struct{}),
	}

	b.run(batchSize, timeout, sendBatch)

	return b
}

func (b *batchProcessor) Add(event Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.notified {
		return
	}

	b.events <- event
}

func (b *batchProcessor) Close() {
	b.mu.Lock()
	if !b.notified {
		b.notified = true
		close(b.notifier)
	}
	b.mu.Unlock()

	<-b.done
}

func (b *batchProcessor) run(
	batchSize int,
	timeout time.Duration,
	sendBatch func([]Event),
) {
	go func() {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		defer close(b.done)
		timerActive := false

		batch := make([]Event, 0, batchSize)

		sendBatchWrapper := func() {
			timer.Stop()
			timerActive = false
			if len(batch) > 0 {
				sendBatch(batch)
				batch = batch[:0]
			}
		}

		for {
			select {
			case e := <-b.events:
				batch = append(batch, e)

				if !timerActive {
					timer.Reset(timeout)
					timerActive = true
				}

				if len(batch) == batchSize {
					sendBatchWrapper()
				}
			case <-timer.C:
				sendBatchWrapper()
			case <-b.notifier:
				sendBatchWrapper()
				return
			}
		}
	}()
}
