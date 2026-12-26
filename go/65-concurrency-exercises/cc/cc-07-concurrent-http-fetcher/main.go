package main

import (
	"context"
	"net/http"
	"sync"
)

type Result struct {
	StatusCode int
	Err        error
}

// Requirements
// - Send an HTTP GET request to each supplied URL, with at most limit requests running concurrently.
// - Return one result per URL, preserving input order.
// - A failed request must not cancel other requests. Store its error in the corresponding result.
// - All requests must respect the supplied context. Close every successfully received response body.
// - Wait for all requests to finish before returning.
// HTTP status codes such as 404 and 500 are valid results, not errors.
//
// Assume limit > 0.

type urlsChItem struct {
	idx int
	url string
}

func fetchAll(
	ctx context.Context,
	urls []string,
	limit int,
) []Result {
	var (
		wg      sync.WaitGroup
		urlsCh  = make(chan urlsChItem)
		results = make([]Result, len(urls))
	)

	go func() {
		defer close(urlsCh)

		for i, url := range urls {
			urlsCh <- urlsChItem{idx: i, url: url}
		}
	}()

	for range min(limit, len(urls)) {
		wg.Go(func() {
			for item := range urlsCh {
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, item.url, nil)
				if err != nil {
					results[item.idx] = Result{Err: err}
					continue
				}
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					results[item.idx] = Result{Err: err}
					continue
				}
				results[item.idx] = Result{StatusCode: res.StatusCode}
				res.Body.Close()
			}
		})
	}

	wg.Wait()

	return results
}
