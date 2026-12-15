package main

import (
	"context"
	"time"
)

type Debouncer struct {
	trigger chan struct{}
}

func NewDebouncer(
	ctx context.Context,
	delay time.Duration,
	callback func(),
) *Debouncer {
	d := &Debouncer{
		trigger: make(chan struct{}),
	}
	d.runBackground(ctx, delay, callback)
	return d
}

func (d *Debouncer) Trigger() {
	d.trigger <- struct{}{}
}

func (d *Debouncer) runBackground(
	ctx context.Context,
	delay time.Duration,
	callback func(),
) {
	go func() {
		timer := time.NewTimer(0)
		defer timer.Stop()
		defer close(d.trigger)

		timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-d.trigger:
				timer.Reset(delay)
			case <-timer.C:
				go callback()
			}
		}
	}()
}
