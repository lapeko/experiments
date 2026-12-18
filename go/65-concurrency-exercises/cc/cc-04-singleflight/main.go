package main

import "sync"

type mapValue struct {
	ch    chan struct{}
	value int
	err   error
}

type Group struct {
	mu sync.Mutex
	m  map[string]*mapValue
}

func NewGroup() *Group {
	return &Group{m: make(map[string]*mapValue)}
}

func (g *Group) Do(
	key string,
	fn func() (int, error),
) (int, error) {
	g.mu.Lock()
	item, ok := g.m[key]

	if ok {
		g.mu.Unlock()
		<-item.ch
		return item.value, item.err
	}

	item = &mapValue{ch: make(chan struct{})}
	g.m[key] = item
	g.mu.Unlock()

	item.value, item.err = fn()

	g.mu.Lock()
	close(item.ch)
	delete(g.m, key)
	g.mu.Unlock()

	return item.value, item.err
}
