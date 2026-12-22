package main

import (
	"container/list"
	"errors"
	"sync"
)

var ErrNoHealthyBackends = errors.New("no healthy backends")

type LoadBalancer struct {
	mu          sync.Mutex
	m           map[string]*list.Element
	next        *list.Element
	healthyList *list.List
}

func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		m:           make(map[string]*list.Element),
		healthyList: list.New(),
	}
}

func (lb *LoadBalancer) Add(address string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if _, ok := lb.m[address]; ok {
		return
	}

	if lb.next == nil {
		lb.next = lb.healthyList.PushFront(address)
	} else {
		lb.next = lb.healthyList.InsertBefore(address, lb.next)
	}

	lb.m[address] = lb.next
}

func (lb *LoadBalancer) Remove(address string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	el, ok := lb.m[address]

	if !ok {
		return
	}

	delete(lb.m, address)
	if el == nil {
		return
	}

	if el == lb.next {
		if lb.healthyList.Len() == 1 {
			lb.next = nil
		} else if el.Next() == nil {
			lb.next = lb.healthyList.Front()
		} else {
			lb.next = el.Next()
		}
	}

	lb.healthyList.Remove(el)
}

func (lb *LoadBalancer) SetHealthy(address string, healthy bool) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	el, ok := lb.m[address]
	if !ok {
		return
	}

	if healthy && el != nil || !healthy && el == nil {
		return
	}

	if healthy {
		if lb.next == nil {
			lb.next = lb.healthyList.PushFront(address)
		} else {
			lb.next = lb.healthyList.InsertBefore(address, lb.next)
		}
		lb.m[address] = lb.next
		return
	}

	if el == lb.next {
		if lb.healthyList.Len() == 1 {
			lb.next = nil
		} else if el.Next() == nil {
			lb.next = lb.healthyList.Front()
		} else {
			lb.next = el.Next()
		}
	}

	lb.healthyList.Remove(el)
}

func (lb *LoadBalancer) Next() (string, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.next == nil {
		return "", ErrNoHealthyBackends
	}

	s := lb.next.Value.(string)
	if lb.healthyList.Len() > 1 {
		if lb.next.Next() != nil {
			lb.next = lb.next.Next()
		} else {
			lb.next = lb.healthyList.Front()
		}
	}
	return s, nil
}
