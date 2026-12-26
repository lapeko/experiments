package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// Task
// - Implement a concurrent HTTP URL checker.
//
// Requirements
// - Send a GET request to every URL.
// - Allow at most workers simultaneous requests.
// - Apply the specified timeout to each request.
// - Return one result per URL, in any order.
// - Request errors must not interrupt other requests.
//
// Assumptions
// - workers >= 1.
// - timeout > 0.
// - HTTP error status codes are valid results.

type Result struct {
	URL        string
	StatusCode int
	Err        error
}

type chItem struct {
	idx int
	url string
}

func CheckURLs(
	urls []string,
	workers int,
	timeout time.Duration,
) []Result {
	results := make([]Result, len(urls))
	ch := make(chan chItem)
	var wg sync.WaitGroup

	go func() {
		defer close(ch)

		for i, url := range urls {
			ch <- chItem{idx: i, url: url}
		}
	}()

	for range workers {
		wg.Go(func() {
			for item := range ch {
				ctx, cancel := context.WithTimeout(context.Background(), timeout)

				req, err := http.NewRequestWithContext(ctx, http.MethodGet, item.url, nil)

				if err != nil {
					cancel()
					results[item.idx] = Result{URL: item.url, StatusCode: 0, Err: err}
					continue
				}

				res, err := http.DefaultClient.Do(req)
				cancel()

				if res == nil {
					results[item.idx] = Result{URL: item.url, StatusCode: 0, Err: err}
					continue
				}

				results[item.idx] = Result{URL: item.url, StatusCode: res.StatusCode, Err: err}
				res.Body.Close()
			}
		})
	}

	wg.Wait()

	return results
}

func main() {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/ok":
				w.WriteHeader(http.StatusOK)
			case "/missing":
				w.WriteHeader(http.StatusNotFound)
			case "/error":
				w.WriteHeader(http.StatusInternalServerError)
			case "/slow":
				time.Sleep(time.Second)
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	urls := []string{
		server.URL + "/ok",
		server.URL + "/missing",
		server.URL + "/error",
		server.URL + "/slow",
		"invalid-url",
	}

	results := CheckURLs(urls, 3, 200*time.Millisecond)

	for _, r := range results {
		fmt.Printf(
			"URL: %s, Status: %d, Error: %v\n",
			r.URL, r.StatusCode, r.Err,
		)
	}

	// Expected results (in any order):
	// /ok      -> 200, nil
	// /missing -> 404, nil
	// /error   -> 500, nil
	// /slow    -> 0, timeout error
	// invalid  -> 0, request error

	fmt.Println(CheckURLs(nil, 3, time.Second))
	// []
}
