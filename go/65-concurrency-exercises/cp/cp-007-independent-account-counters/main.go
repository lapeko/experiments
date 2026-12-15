package main

import "sync"

type account struct {
	mu      sync.Mutex
	counter int
}

type AccountCounters struct {
	m map[string]*account
}

func NewAccountCounters(ids []string) *AccountCounters {
	m := make(map[string]*account)
	for _, id := range ids {
		m[id] = &account{}
	}
	return &AccountCounters{m: m}
}

func (a *AccountCounters) Increment(id string) {
	a.m[id].mu.Lock()
	defer a.m[id].mu.Unlock()

	a.m[id].counter++
}

func (a *AccountCounters) Get(id string) int {
	a.m[id].mu.Lock()
	defer a.m[id].mu.Unlock()

	return a.m[id].counter
}
