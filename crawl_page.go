package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	defer cfg.wg.Done()

	// Safely retreive number of pages
	cfg.mu.Lock()
	numPages := len(cfg.pages)
	cfg.mu.Unlock()

	// Return if pages at or over max pages limit
	if cfg.maxPages <= numPages {
		return
	}

	// Parse rawCurrentURL to generate url.URL type
	currURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("error parsing %v: %v", rawCurrentURL, err)
		return
	}
	// Check that domains for each URL match
	if cfg.baseURL.Host != currURL.Host {
		return
	}
	// Get normalized version of rawCurrentURL
	normCurrURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("error normalizing %v: %v", rawCurrentURL, err)
		return
	}
	// Check if page has been visited
	isFirst := cfg.addPageVisit(normCurrURL)
	if !isFirst {
		return
	}

	// Acquire currency slot by sending into channel
	cfg.concurrencyControl <- struct{}{}

	// Decrement waitgroup and free a channel slot when function exits
	defer func() {
		<-cfg.concurrencyControl
	}()

	// Get HTML from current URL
	content, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error extractig HTML from %v: %v", rawCurrentURL, err)
		return
	}

	// Generate PageData struct for data storage in map
	pData := extractPageData(content, rawCurrentURL)

	// Safely add PageData to page if first visit
	cfg.mu.Lock()
	cfg.pages[normCurrURL] = pData
	cfg.mu.Unlock()

	// Print content to console
	fmt.Printf("Content from %s: %s\n", rawCurrentURL, content)

	// Get all URLs from HTML
	urls, err := getURLsFromHTML(content, currURL)
	if err != nil {
		fmt.Printf("error gathering URLs from HTML body: %s", err)
		return
	}
	// Recursively crawl each page
	for _, nextUrl := range urls {
		// Increment waitgroup
		cfg.wg.Add(1)
		// Spin up mutltiple goroutines to crawl each successive url
		go func(url string) {
			cfg.crawlPage(url)
		}(nextUrl)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	// Lock the mutex to ensure map is only being accessed by one goroutine at a time
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	// Check if normalizedURL exists in map
	_, ok := cfg.pages[normalizedURL]
	// If page page has already been visited, return false
	if ok {
		return false
	}
	// If page has not been visited, return true
	cfg.pages[normalizedURL] = PageData{}
	return true
}
