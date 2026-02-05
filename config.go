package main

import (
	"net/url"
	"sync"
)

/*
Struct for goroutines to share as they crawl:

pages - Keep track of pages we've visited
baseURL - Original base URL
mu - Ensure that pages map is thread-safe
concurrencyControl - Enure we don't spawn too many goroutines at once
wg - Ensure main function waits until all goroutines are done
maxPages - Maximum number of pages to crawl
*/
type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}
