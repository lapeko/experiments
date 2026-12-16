package main

import (
	"sync"
)

type item struct {
	resource *Resource
	counter  int
}

type Resource struct {
	Key string
}

type Registry struct {
	mu sync.Mutex
	m  map[string]*item
}

func NewRegistry() *Registry {
	return &Registry{m: make(map[string]*item)}
}

func (r *Registry) Acquire(key string) *Resource {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.m[key]
	if !ok {
		r.m[key] = &item{resource: &Resource{Key: key}}
	}

	r.m[key].counter++

	return r.m[key].resource
}

func (r *Registry) Release(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.m[key]
	if !ok {
		return
	}

	r.m[key].counter--

	if r.m[key].counter == 0 {
		delete(r.m, key)
	}
}
