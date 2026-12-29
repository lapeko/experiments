package main

import "sync"

// Problem statement
// Implement a concurrency-safe settings store that supports simultaneous reads and exclusive writes.
// Requirements
// - Set(key, value) inserts or replaces a setting.
// - Get(key) returns the stored value and true, or ("", false) if the key does not exist.
// - Multiple readers must be able to read concurrently.
// - Writes must be exclusive, blocking both other writers and readers.

type Settings struct {
	mu sync.RWMutex
	m  map[string]string
}

func NewSettings() *Settings {
	return &Settings{m: make(map[string]string)}
}

func (s *Settings) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.m[key]
	return v, ok
}

func (s *Settings) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.m[key] = value
}
