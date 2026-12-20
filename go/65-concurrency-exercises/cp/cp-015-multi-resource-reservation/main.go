package main

import (
	"slices"
	"sync"
)

type resource struct {
	mu       sync.Mutex
	reserved bool
}

type ResourceManager struct {
	m map[string]*resource
}

func NewResourceManager(ids []string) *ResourceManager {
	m := make(map[string]*resource, len(ids))
	for _, id := range ids {
		m[id] = &resource{}
	}
	return &ResourceManager{m: m}
}

func (m *ResourceManager) Reserve(ids []string) bool {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	m.locking(ids, true)
	success := !m.anyReserved(ids)
	if success {
		m.reservation(ids, true)
	}
	m.locking(ids, false)
	return success
}

func (m *ResourceManager) Release(ids []string) {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	m.locking(ids, true)
	m.reservation(ids, false)
	m.locking(ids, false)
}

func (m *ResourceManager) locking(ids []string, lock bool) {
	for _, id := range ids {
		if lock {
			m.m[id].mu.Lock()
		} else {
			m.m[id].mu.Unlock()
		}
	}
}

func (m *ResourceManager) anyReserved(ids []string) bool {
	reserved := false

	for _, id := range ids {
		if m.m[id].reserved {
			reserved = true
		}
	}

	return reserved
}

func (m *ResourceManager) reservation(ids []string, reserve bool) {
	for _, id := range ids {
		m.m[id].reserved = reserve
	}
}
