package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	// Exit if user didn't provide "URL maxConcurrency maxPages" arguments
	if len(os.Args) < 4 {
		fmt.Println("usage: <url> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}
	// Exit if user provided more than 3 arguments
	if len(os.Args) > 4 {
		fmt.Println("too many arguments provided, expecting 3 args")
		os.Exit(1)
	}
	// Extract baseUrl argument from command line
	baseUrl := os.Args[1]

	// Extract maxConcurrency from command line
	maxConcurrency, _ := strconv.Atoi(os.Args[2])

	// Extract max pages from command line
	maxPages, _ := strconv.Atoi(os.Args[3])

	// Convert baseUrl to url.URL type
	base, err := url.Parse(baseUrl)
	if err != nil {
		fmt.Printf("error: %s", err)
		os.Exit(1)
	}

	// Initialize config struct
	cfg := config{
		pages:              make(map[string]PageData),
		baseURL:            base,
		mu:                 &sync.Mutex{},
		wg:                 &sync.WaitGroup{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		maxPages:           maxPages,
	}

	fmt.Printf("starting crawl of: %s\n", baseUrl)

	// Timer just for fun
	//start := time.Now()

	// Concurrently and recursively extract a map of pages
	cfg.wg.Add(1)
	go cfg.crawlPage(baseUrl)

	// Wait until wg returns to 0, after all goroutines are finished
	cfg.wg.Wait()

	// Calculate how much time has passed
	//duration := time.Since(start)

	// Generate csv report
	err = writeCSVReport(cfg.pages, "report.csv")
	if err != nil {
		fmt.Printf("error writing CSV report: %v\n", err)
	}
	// Display time
	//fmt.Printf("time: %s\n", duration)
}
