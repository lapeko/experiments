package main

import "sync"

// Problem statement
// Implement a concurrency-safe inventory that allows multiple goroutines to reserve and release units from a fixed stock.
// Requirements
// - Reserve(n) reserves n units if enough units are available. Otherwise, returns false without changing the state.
// - Release(n) returns n reserved units to available stock. If fewer than n units are currently reserved, returns false without changing the state.
// - Available() returns the number of unreserved units.
// - All methods must be concurrency-safe.
// Initially, all units are available. Assume stock > 0 and n > 0.

type Inventory struct {
	mu        sync.Mutex
	initStock int
	stock     int
}

func NewInventory(stock int) *Inventory {
	return &Inventory{
		initStock: stock,
		stock:     stock,
	}
}

func (i *Inventory) Reserve(n int) bool {
	i.mu.Lock()
	defer i.mu.Unlock()

	ok := n <= i.stock

	if ok {
		i.stock -= n
	}

	return ok
}

func (i *Inventory) Release(n int) bool {
	i.mu.Lock()
	defer i.mu.Unlock()

	ok := i.reserved() >= n

	if ok {
		i.stock += n
	}

	return ok
}

func (i *Inventory) Available() int {
	i.mu.Lock()
	defer i.mu.Unlock()

	return i.stock
}

func (i *Inventory) reserved() int {
	return i.initStock - i.stock
}
