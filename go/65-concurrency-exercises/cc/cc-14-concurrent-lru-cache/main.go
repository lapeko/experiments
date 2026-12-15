package main

import (
	"container/list"
	"sync"
)

type listItem struct {
	key   string
	value int
}

type LRUCache struct {
	mu  sync.Mutex
	m   map[string]*list.Element
	l   *list.List
	cap int
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		m:   make(map[string]*list.Element),
		l:   list.New(),
		cap: capacity,
	}
}

func (c *LRUCache) Put(key string, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.m[key]; ok {
		el.Value = listItem{key: key, value: value}
		c.l.MoveToFront(el)
		return
	}

	if len(c.m) == c.cap {
		item := c.l.Remove(c.l.Back()).(listItem)
		delete(c.m, item.key)
	}

	el := c.l.PushFront(listItem{key: key, value: value})
	c.m[key] = el
}

func (c *LRUCache) Get(key string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.m[key]
	if !ok {
		return 0, false
	}

	c.l.MoveToFront(el)
	return el.Value.(listItem).value, true
}
