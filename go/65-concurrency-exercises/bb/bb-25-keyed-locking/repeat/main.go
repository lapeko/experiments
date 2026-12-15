package main

import "sync"

type item struct {
	count int
	ch    chan struct{}
}

type KeyedMutex struct {
	mu sync.Mutex
	m  map[string]*item
}

func NewKeyedMutex() *KeyedMutex {
	return &KeyedMutex{m: make(map[string]*item)}
}

func (m *KeyedMutex) Lock(key string) {
	m.mu.Lock()

	if item, ok := m.m[key]; ok {
		item.count++
		m.mu.Unlock()
		<-item.ch
		return
	}

	m.m[key] = &item{ch: make(chan struct{}, 1), count: 1}

	m.mu.Unlock()
}

func (m *KeyedMutex) Unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.m[key]

	if !ok {
		return
	}

	item.count--
	if item.count == 0 {
		delete(m.m, key)
		return
	}
	item.ch <- struct{}{}
}
