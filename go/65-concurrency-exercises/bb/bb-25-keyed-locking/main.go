package main

import (
	"sync"
)

type mapItem struct {
	ch    chan struct{}
	waits int
}

type KeyedMutex struct {
	mu sync.Mutex
	m  map[string]*mapItem
}

func NewKeyedMutex() *KeyedMutex {
	return &KeyedMutex{m: make(map[string]*mapItem)}
}

func (m *KeyedMutex) Lock(key string) {
	m.mu.Lock()
	item, ok := m.m[key]

	if !ok {
		item = &mapItem{ch: make(chan struct{}, 1)}
		m.m[key] = item
	}

	item.waits++
	m.mu.Unlock()

	item.ch <- struct{}{}
}

func (m *KeyedMutex) Unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.m[key]

	if !ok {
		return
	}

	<-item.ch
	item.waits--

	if item.waits == 0 {
		delete(m.m, key)
	}
}
