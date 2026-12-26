package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Task
// Implement a worker pool that executes jobs with a limited number of workers and collects their results, including errors.
// Requirements
// - Execute jobs using a fixed pool of workers goroutines.
// - Pass jobs to workers through a channel.
// - Execute every job exactly once.
// - Return one result per job, in any order.
// - Job errors must not interrupt other jobs.
// Assumptions
// - workers >= 1.
// - All jobs eventually complete and do not panic.
// Test cases

type Job struct {
	ID  int
	Run func() (int, error)
}

type Result struct {
	ID    int
	Value int
	Err   error
}

type inChanItem struct {
	i int
	j Job
}

func WorkerPool(jobs []Job, workers int) []Result {
	res := make([]Result, len(jobs))
	ch := make(chan inChanItem)
	var wg sync.WaitGroup

	go func() {
		defer close(ch)

		for i, j := range jobs {
			ch <- inChanItem{i: i, j: j}
		}
	}()

	for range min(workers, len(jobs)) {
		wg.Go(func() {
			for i := range ch {
				v, e := i.j.Run()
				res[i.i] = Result{ID: i.j.ID, Value: v, Err: e}
			}
		})
	}

	wg.Wait()

	return res
}

func main() {
	jobs := []Job{
		{
			ID: 1,
			Run: func() (int, error) {
				time.Sleep(300 * time.Millisecond)
				return 100, nil
			},
		},
		{
			ID: 2,
			Run: func() (int, error) {
				return 0, errors.New("job failed")
			},
		},
		{
			ID: 3,
			Run: func() (int, error) {
				time.Sleep(100 * time.Millisecond)
				return 300, nil
			},
		},
	}

	fmt.Println(WorkerPool(jobs, 2))  // [{1 100 nil} {2 0 job failed} {3 300 nil}] In any order
	fmt.Println(WorkerPool(jobs, 10)) // Same results in any order
	fmt.Println(WorkerPool(nil, 3))   // []
}
