package main

import (
	"fmt"
	"sync"
	"time"
)

func runAll(tasks []func()) {
	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Go(t)
	}
	wg.Wait()
}

func main() {
	funcs := make([]func(), 10)
	for i := range funcs {
		funcs[i] = func() {
			time.Sleep(100 * time.Millisecond)
			fmt.Println("func run", i)
		}
	}

	runAll(funcs)
}
