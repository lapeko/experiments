package main

import "sync"

// Problem statement
// Implement a concurrency-safe key-value store. Every key belongs to one of N fixed groups, and operations on different groups must be able to execute independently.
// Requirements
// - Get() returns the stored value and whether the key exists. Set() inserts or replaces a value. Delete() removes a key; if it does not exist, do nothing.
// - Update(key, fn) reads the current value, passes it to fn, stores the returned value and returns it. If the key does not exist, pass 0 to fn and create the entry.
// - Each update must be atomic, including the execution of fn.
// - A long-running update in one group must not block operations in another group.
// groupFor(key) determines the group index. Assume it always returns a valid index and is safe for concurrent calls. Callbacks do not call the store's methods.

type Group struct {
	mu sync.Mutex
	m  map[string]int
}

type Store struct {
	groups   []*Group
	groupFor func(string) int
}

func NewStore(groups int, groupFor func(string) int) *Store {
	gs := make([]*Group, 0, groups)
	for range groups {
		gs = append(gs, &Group{m: make(map[string]int)})
	}

	return &Store{
		groups:   gs,
		groupFor: groupFor,
	}
}

func (s *Store) Get(key string) (int, bool) {
	g := s.groupByKey(key)

	g.mu.Lock()
	defer g.mu.Unlock()

	v, ok := g.m[key]
	return v, ok
}

func (s *Store) Set(key string, value int) {
	g := s.groupByKey(key)

	g.mu.Lock()
	defer g.mu.Unlock()

	g.m[key] = value
}

func (s *Store) Delete(key string) {
	g := s.groupByKey(key)

	g.mu.Lock()
	defer g.mu.Unlock()

	delete(g.m, key)
}

func (s *Store) Update(key string, fn func(int) int) int {
	g := s.groupByKey(key)

	g.mu.Lock()
	defer g.mu.Unlock()

	g.m[key] = fn(g.m[key])
	return g.m[key]
}

func (s *Store) groupByKey(key string) *Group {
	return s.groups[s.groupFor(key)]
}
