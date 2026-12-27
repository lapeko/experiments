package main

import "sync"

// Requirements
// - Store an integer value with an initial version of 0.
// - Get() returns the current value and its corresponding version.
// - UpdateIfVersion() updates the value and increments the version by one if the expected version matches the current version. Return true on success; otherwise, return false without changing anything.
// - All methods must be concurrency-safe.

type Store struct {
	mu      sync.RWMutex
	version int
	value   int
}

func NewStore(initial int) *Store {
	return &Store{value: initial}
}

func (s *Store) Get() (value int, version int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.value, s.version
}

func (s *Store) UpdateIfVersion(expectedVersion int, value int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if expectedVersion != s.version {
		return false
	}

	s.version++
	s.value = value

	return true
}
