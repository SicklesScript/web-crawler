package main

import (
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	// Create test struct
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		// Add test cases
		{
			name:     "remove scheme",
			inputURL: "https://blog.travis.dev/home/",
			expected: "blog.travis.dev/home",
		},
		{
			name:     "remove scheme",
			inputURL: "http://jack.henry/offer",
			expected: "jack.henry/offer",
		},
	}

	// Iterate over test cases
	for i, tc := range tests {
		// I do not quite understand exactly what func(t *testing.T) does yet
		// NOTE TO FIND THIS OUT
		t.Run(tc.name, func(t *testing.T) {
			// Generate normalized url to be compared to expected url
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			// Check if actual matches expected
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
