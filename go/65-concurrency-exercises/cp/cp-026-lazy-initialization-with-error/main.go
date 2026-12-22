package main

import (
	"sync"
)

type LazyLoader struct {
	val    string
	err    error
	once   sync.Once
	loader func() (string, error)
}

func NewLazyLoader(loader func() (string, error)) *LazyLoader {
	return &LazyLoader{loader: loader}
}

func (l *LazyLoader) Get() (string, error) {
	l.once.Do(func() {
		l.val, l.err = l.loader()
	})

	return l.val, l.err
}
