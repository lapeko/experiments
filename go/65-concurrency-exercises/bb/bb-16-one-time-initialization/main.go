package main

import (
	"fmt"
	"sync"
	"time"
)

type Resource struct {
	id     string
	once   sync.Once
	initFn func() string
}

func NewResource(initFn func() string) *Resource {
	return &Resource{
		initFn: initFn,
	}
}

func (r *Resource) Get() string {
	r.once.Do(func() {
		r.id = r.initFn()
	})

	return r.id
}

func main() {
	i := func() string {
		time.Sleep(100 * time.Millisecond)
		return "abc"
	}
	r := NewResource(i)
	for range 3 {
		fmt.Println(r.Get())
	}
}
