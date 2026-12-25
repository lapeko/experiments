package main

import "sync"

type mapItem struct {
	once  sync.Once
	value string
}

type Registry struct {
	mu     sync.Mutex
	m      map[string]*mapItem
	loader func(string) string
}

func NewRegistry(loader func(string) string) *Registry {
	return &Registry{
		m:      make(map[string]*mapItem),
		loader: loader,
	}
}

func (r *Registry) Get(key string) string {
	r.mu.Lock()
	item, ok := r.m[key]
	if !ok {
		item = &mapItem{}
		r.m[key] = item
	}
	r.mu.Unlock()

	item.once.Do(func() {
		item.value = r.loader(key)
	})

	return item.value
}
