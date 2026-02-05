package main

import (
	"net/url"
	"reflect"
	"testing"
)

// Test <h1> tag extraction function
func TestGetH1FromHTML(t *testing.T) {
	// Initialize testing struct
	tests := []struct {
		name         string
		inputContent string
		expected     string
	}{
		// Define tests
		{
			name: "exract h1",
			inputContent: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<p>Main paragraph.</p>
				</main>
			</body></html>`,
			expected: "",
		},
		{
			name: "exract h1",
			inputContent: `<html><body>
				<h1>Outside paragraph.</h1>
				<main>
					<h5>Main paragraph.</h5>
				</main>
			</body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name: "exract h1",
			inputContent: `<html><body>
				<h1>Outside paragraph.</h1>
				<h1>Main paragraph.</h1>
			</body></html>`,
			expected: "Outside paragraph.",
		},
	}
	// Iterate over test cases
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Generate result
			actual := getH1FromHTML(tc.inputContent)
			// Compare result to expected
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected: %s, actual: %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}

// Test <p> tag extraction function
func TestGetFirstParagraphFromHTML(t *testing.T) {
	// Initialize testing struct
	tests := []struct {
		name         string
		inputContent string
		expected     string
	}{
		// Define tests
		{
			name: "exract paragraph",
			inputContent: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<p>Main paragraph.</p>
				</main>
			</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name: "exract paragraph",
			inputContent: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<h5>Main paragraph.</h5>
				</main>
			</body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name: "exract paragraph",
			inputContent: `<html><body>
				<h1>Outside paragraph.</h1>
				<h5>Main paragraph.</h5>
			</body></html>`,
			expected: "",
		},
	}
	// Iterate over test cases
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Generate result
			actual := getFirstParagraphFromHTML(tc.inputContent)
			// Compare result to expected
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected: %s, actual: %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}

// Test <a> tag extraction function
func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name         string
		inputURL     string
		inputContent string
		expected     []string
	}{
		// Define tests
		{
			name:     "extract urls",
			inputURL: "https://blog.travis.dev/home/",
			inputContent: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<a href="https://blog.boot.dev">Click Here</a>
				</main>
			</body></html>`,
			expected: []string{"https://blog.boot.dev"},
		},
		{
			name:         "relative to absolute",
			inputURL:     "https://blog.travis.dev",
			inputContent: `<html><body><a href="/posts/1">Post 1</a></body></html>`,
			expected:     []string{"https://blog.travis.dev/posts/1"},
		},
		{
			name:     "multiple links and nested tags",
			inputURL: "https://blog.boot.dev",
			inputContent: `
				<html>
					<body>
						<main>
							<a href="/path/one">First</a>
							<div>
								<a href="https://other.com">Second</a>
							</div>
						</main>
					</body>
				</html>`,
			expected: []string{"https://blog.boot.dev/path/one", "https://other.com"},
		},
	}
	// Iterate over test cases
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Generate base url from input url
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", err)
				return
			}
			// Extract list of embedded URLs from html
			actual, err := getURLsFromHTML(tc.inputContent, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Check if actual == expected
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s' FAIL: expected: %s, actual: %s", i, tc.name, tc.expected, actual)

			}
		})
	}
}

// Test image extraction from HTML
func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name         string
		inputURL     string
		inputContent string
		expected     []string
	}{
		// Define tests
		{
			name:         "absolute image url",
			inputURL:     "https://blog.travis.dev",
			inputContent: `<html><body><img src="https://other-site.com/logo.png" alt="logo"></body></html>`,
			expected:     []string{"https://other-site.com/logo.png"},
		},
		{
			name:         "relative image url resolution",
			inputURL:     "https://blog.travis.dev",
			inputContent: `<html><body><img src="/assets/v1/icon.jpg"></body></html>`,
			expected:     []string{"https://blog.travis.dev/assets/v1/icon.jpg"},
		},
		{
			name:     "multiple images and missing attributes",
			inputURL: "https://blog.travis.dev",
			inputContent: `
				<html>
					<body>
						<img src="/image1.png">
						<img alt="no src here">
						<div>
							<img src="https://blog.travis.dev/image2.gif">
						</div>
					</body>
				</html>`,
			expected: []string{"https://blog.travis.dev/image1.png", "https://blog.travis.dev/image2.gif"},
		},
	}
	// Iterate over test cases
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Convert inputURL to url.URL type
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", tc.inputURL)
			}
			// Generate list of image URLs
			actual, err := getImagesFromHTML(tc.inputContent, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Check if actual == expected
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s' FAIL: expected: %s, actual: %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}

// Test page data extraction function
func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name         string
		inputURL     string
		inputContent string
		expected     PageData
	}{
		// Define tests
		{
			name:     "page data extraction",
			inputURL: "https://blog.travis.dev",
			inputContent: `<html><body>
				<h1>Test Title</h1>
				<p>This is the first paragraph.</p>
				<a href="/link1">Link 1</a>
				<img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.travis.dev",
				H1:             "Test Title",
				FirstParagraph: "This is the first paragraph.",
				Links:          []string{"https://blog.travis.dev/link1"},
				ImageURLs:      []string{"https://blog.travis.dev/image1.jpg"},
			},
		},
		{
			name:     "missing elements",
			inputURL: "https://blog.travis.dev",
			inputContent: `<html><body>
				<div>No title or paragraph here</div>
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.travis.dev",
				H1:             "",
				FirstParagraph: "",
				Links:          nil,
				ImageURLs:      nil,
			},
		},
		{
			name:     "relative url resolution",
			inputURL: "https://blog.travis.dev/posts/top-ten",
			inputContent: `<html><body>
				<a href="contact">Contact</a>
				<img src="../../logo.png">
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.travis.dev/posts/top-ten",
				H1:             "",
				FirstParagraph: "",
				Links:          []string{"https://blog.travis.dev/posts/contact"},
				ImageURLs:      []string{"https://blog.travis.dev/logo.png"},
			},
		},
	}
	// Iterate over test cases
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Generate result
			actual := extractPageData(tc.inputContent, tc.inputURL)

			// Check if actual == expected
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s' FAIL: expected: %s, actual: %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}
