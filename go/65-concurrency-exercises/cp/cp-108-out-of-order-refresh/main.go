package main

import (
	"sync"
	"sync/atomic"
)

type ConfigStore struct {
	mu            sync.RWMutex
	version       atomic.Int64
	configuration string
}

func NewConfigStore(initial string) *ConfigStore {
	return &ConfigStore{configuration: initial}
}

func (s *ConfigStore) Get() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.configuration
}

func (s *ConfigStore) Refresh(loader func() (string, error)) error {
	version := s.version.Add(1)

	config, err := loader()

	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if version == s.version.Load() {
		s.configuration = config
	}

	return nil
}
