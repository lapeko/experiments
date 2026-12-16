package main

import "sync"

type Resource struct {
	refs int
	Key  string
}

type Lease struct {
	released bool
	registry *Registry
	Resource *Resource
}

type Registry struct {
	mu sync.Mutex
	m  map[string]*Resource
}

func NewRegistry() *Registry {
	return &Registry{m: make(map[string]*Resource)}
}

func (r *Registry) Acquire(key string) *Lease {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.m[key]; !ok {
		r.m[key] = &Resource{Key: key}
	}

	r.m[key].refs++

	return &Lease{Resource: r.m[key], registry: r}
}

func (l *Lease) Release() {
	l.registry.mu.Lock()
	defer l.registry.mu.Unlock()

	if l.released {
		return
	}

	l.released = true

	l.Resource.refs--
	if l.Resource.refs == 0 {
		delete(l.registry.m, l.Resource.Key)
	}
}
