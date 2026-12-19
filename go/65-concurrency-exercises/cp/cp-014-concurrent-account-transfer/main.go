package main

import "sync"

type account struct {
	mu      sync.RWMutex
	balance int
}

type Bank struct {
	balances map[string]*account
}

func NewBank(balances map[string]int) *Bank {
	b := make(map[string]*account, len(balances))
	for k, v := range balances {
		b[k] = &account{balance: v}
	}
	return &Bank{balances: b}
}

func (b *Bank) Transfer(from, to string, amount int) bool {
	if from == to {
		return true
	}

	acc1, acc2 := b.balances[from], b.balances[to]

	if from < to {
		acc1.mu.Lock()
		acc2.mu.Lock()
	} else {
		acc2.mu.Lock()
		acc1.mu.Lock()
	}
	defer acc1.mu.Unlock()
	defer acc2.mu.Unlock()

	if acc1.balance-amount < 0 {
		return false
	}
	acc1.balance -= amount
	acc2.balance += amount

	return true
}

func (b *Bank) Balance(id string) int {
	b.balances[id].mu.RLock()
	defer b.balances[id].mu.RUnlock()

	return b.balances[id].balance
}
