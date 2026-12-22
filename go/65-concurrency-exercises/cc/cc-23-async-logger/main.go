package main

import (
	"io"
)

type Logger struct {
	ch         chan string
	done       chan struct{}
	firstError error
}

func NewLogger(writer io.Writer, capacity int) *Logger {
	l := &Logger{
		ch:   make(chan string, capacity),
		done: make(chan struct{}),
	}
	l.run(writer)
	return l
}

func (l *Logger) Log(message string) {
	l.ch <- message
}

func (l *Logger) Close() error {
	close(l.ch)
	<-l.done
	return l.firstError
}

func (l *Logger) run(writer io.Writer) {
	go func() {
		defer close(l.done)

		for message := range l.ch {
			if _, err := writer.Write([]byte(message)); err != nil && l.firstError == nil {
				l.firstError = err
			}
		}
	}()
}
