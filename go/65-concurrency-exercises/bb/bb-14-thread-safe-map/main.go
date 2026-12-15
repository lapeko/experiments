package main

import (
	"maps"
	"sync"
)

type Store struct {
	m  map[string]int
	mu sync.RWMutex
}

func NewStore() *Store {
	return &Store{
		m: make(map[string]int),
	}
}

func (s *Store) Set(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.m[key] = value
}

func (s *Store) Get(key string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.m[key]
	return v, ok
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.m, key)
}

func (s *Store) Snapshot() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return maps.Clone(s.m)
}
