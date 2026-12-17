package main

import "sync"

type Resource struct {
	count int
	Key   string
}

type Lease struct {
	released bool
	registry *Registry
	Resource *Resource
}

type Registry struct {
	mu sync.Mutex
	m  map[string]*Resource
	cb func(*Resource)
}

func NewRegistry(cleanup func(*Resource)) *Registry {
	return &Registry{
		m:  make(map[string]*Resource),
		cb: cleanup,
	}
}

func (r *Registry) Acquire(key string) *Lease {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.m[key]; !ok {
		r.m[key] = &Resource{Key: key}
	}
	r.m[key].count++

	return &Lease{registry: r, Resource: r.m[key]}
}

func (l *Lease) Release() {
	l.registry.mu.Lock()

	if l.released {
		l.registry.mu.Unlock()
		return
	}

	l.released = true
	l.Resource.count--

	if l.Resource.count == 0 {
		delete(l.registry.m, l.Resource.Key)
		l.registry.mu.Unlock()
		l.registry.cb(l.Resource)
	} else {
		l.registry.mu.Unlock()
	}
}
