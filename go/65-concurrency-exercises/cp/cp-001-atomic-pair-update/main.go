package main

import "sync"

type Accounts struct {
	my sync.Mutex
	a  int
	b  int
}

func NewAccounts(a, b int) *Accounts {
	return &Accounts{a: a, b: b}
}

func (a *Accounts) Transfer(amount int) bool {
	a.my.Lock()
	defer a.my.Unlock()

	if a.a < amount {
		return false
	}

	a.a -= amount
	a.b += amount

	return true
}

func (a *Accounts) Snapshot() (int, int) {
	a.my.Lock()
	defer a.my.Unlock()

	return a.a, a.b
}
