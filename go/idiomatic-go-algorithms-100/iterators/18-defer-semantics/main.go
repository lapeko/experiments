package main

import (
	"errors"
	"fmt"
	"iter"
	"slices"
)

type Resource struct {
	ID int
}

func (r Resource) Open() {
	fmt.Println("Open", r.ID)
}

func (r Resource) Close() {
	fmt.Println("Close", r.ID)
}

func (r Resource) Process() error {
	fmt.Println("Process", r.ID)

	if r.ID == 2 {
		return errors.New("processing failed")
	}

	return nil
}

// Implement a function that processes resources received from an iterator.
//
// Requirements
// - Open each resource before processing it.
// - Schedule its closure using defer.
// - Close each resource before processing the next one.
// - Stop processing immediately if Process() returns an error.
// - Ensure the failed resource is also closed.

// Implement ProcessResources here.
func ProcessResources(seq iter.Seq[Resource]) (err error) {
	seq(func(r Resource) bool {
		r.Open()
		defer r.Close()

		return r.Process() == nil
	})

	return
}

func main() {
	resources := []Resource{{1}, {2}, {3}}

	err := ProcessResources(slices.Values(resources))

	fmt.Println(err)
}
