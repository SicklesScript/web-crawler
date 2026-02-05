package main

import (
	"errors"
	"net/url"
	"strings"
)

// Take a url string as input and return a normalized url string
// https://blog.travis.dev/home/ -> blog.travis.dev/home
func normalizeURL(rawURL string) (string, error) {
	// Parse raw url into a URL structure
	parts, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	// Extract host from URL structure
	// host == blog.travis.dev
	host := parts.Host
	if host == "" {
		return "", errors.New("error extracting host from raw URL string")
	}

	// Extract path from URL structure
	// path == /home/
	path := parts.Path

	// Remove trailing / from path
	trimmedPath := strings.TrimRight(path, "/")

	// Join host and trimmedPath to form normalized URL
	normalizedURL := host + trimmedPath

	return normalizedURL, nil
}
