package main

import "sync"

type mapItem struct {
	count int
	ch    chan struct{}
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
		m.m[key] = &mapItem{ch: make(chan struct{}, 1)}
		item = m.m[key]
	}

	item.count++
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

	if item.count == 1 {
		delete(m.m, key)
		return
	}

	item.count--
	<-item.ch
}
