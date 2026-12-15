package main

import (
	"sync"
)

type ResourceManager struct {
	m map[string]*sync.Mutex
}

func NewResourceManager(ids []string) *ResourceManager {
	m := make(map[string]*sync.Mutex)
	for _, id := range ids {
		m[id] = new(sync.Mutex)
	}
	return &ResourceManager{m: m}
}

func (m *ResourceManager) Run(id string, fn func()) {
	m.m[id].Lock()
	defer m.m[id].Unlock()
	fn()
}
