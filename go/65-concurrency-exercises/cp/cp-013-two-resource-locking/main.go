package main

import "sync"

type ResourceManager struct {
	m map[string]*sync.Mutex
}

func NewResourceManager(ids []string) *ResourceManager {
	m := make(map[string]*sync.Mutex, len(ids))

	for _, id := range ids {
		m[id] = new(sync.Mutex)
	}

	return &ResourceManager{m: m}
}

func (m *ResourceManager) Run(id1, id2 string, fn func()) {
	if id1 > id2 {
		id1, id2 = id2, id1
	}

	m.m[id1].Lock()
	defer m.m[id1].Unlock()

	if id1 != id2 {
		m.m[id2].Lock()
		defer m.m[id2].Unlock()
	}

	fn()
}
