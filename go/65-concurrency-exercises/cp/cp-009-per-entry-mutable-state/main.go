package main

import "sync"

type registryItem struct {
	mu    *sync.Mutex
	value int
}

type Registry struct {
	mu sync.Mutex
	m  map[string]*registryItem
}

func NewRegistry() *Registry {
	return &Registry{m: make(map[string]*registryItem)}
}

func (r *Registry) Update(id string, delta int) {
	r.mu.Lock()
	item, ok := r.m[id]

	if ok {
		r.mu.Unlock()
		item.mu.Lock()
		item.value += delta
		item.mu.Unlock()
	} else {
		r.m[id] = &registryItem{mu: new(sync.Mutex), value: delta}
		r.mu.Unlock()
	}
}

func (r *Registry) Get(id string) (int, bool) {
	r.mu.Lock()
	item, ok := r.m[id]
	r.mu.Unlock()

	if !ok {
		return 0, false
	} else {
		item.mu.Lock()
		defer item.mu.Unlock()
		return item.value, true
	}
}
