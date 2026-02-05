package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Extract first h1 header from html content
func getH1FromHTML(html string) string {
	// Create reader from html string
	r := strings.NewReader(html)

	// Generate goquery doc for element parsing
	goqueryDoc, _ := goquery.NewDocumentFromReader(r)

	// Extract first h1 element from goquery doc and convert to string
	h1Element := goqueryDoc.Find("h1").First().Text()
	return h1Element
}

// Extract first paragraph tag from html content
func getFirstParagraphFromHTML(html string) string {
	// Create reader from html string
	r := strings.NewReader(html)

	// Generate goquery doc for element parsing
	goqueryDoc, _ := goquery.NewDocumentFromReader(r)

	// Check if main tag exists
	mainContent := goqueryDoc.Find("main").First()
	if mainContent.Length() > 0 {
		// If main tag exists, find first p tag in main and return it
		pContent := mainContent.Find("p").First().Text()

		// Pretty confusing at the moment, will need refactored
		// If there is no p tag within main tag, use first p tag outside of main tag
		if pContent == "" && goqueryDoc.Find("p").First().Text() != "" {
			return goqueryDoc.Find("p").First().Text()
		}
		return pContent
	}

	// If main tag does not exist, extract first non-main p tag
	pContent := goqueryDoc.Find("p").First().Text()
	return pContent
}

// Extract URLs found within html of website
func getURLsFromHTML(html string, baseURL *url.URL) ([]string, error) {
	var urlList []string

	// Create reader from html string
	r := strings.NewReader(html)

	// Generate goquery doc for element parsing
	goqueryDoc, _ := goquery.NewDocumentFromReader(r)

	// Extract all urls from html
	goqueryDoc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		bURL, _ := s.Attr("href")
		// Convert to absolute url and append to list
		parsedBaseURL, _ := url.Parse(bURL)
		absoluteURL := baseURL.ResolveReference(parsedBaseURL)
		urlList = append(urlList, absoluteURL.String())
	})
	return urlList, nil
}

// Extract images found within html of website
func getImagesFromHTML(html string, baseURL *url.URL) ([]string, error) {
	var imageList []string

	// Create reader from html string
	r := strings.NewReader(html)

	// Generate goquery doc for element parsing
	goqueryDoc, _ := goquery.NewDocumentFromReader(r)

	// Extract all images from html
	goqueryDoc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		imgURL, _ := s.Attr("src")
		// Convert to absolute url to append to image list
		parsedImgURL, _ := url.Parse(imgURL)
		absoluteURL := baseURL.ResolveReference(parsedImgURL)
		imageList = append(imageList, absoluteURL.String())
	})
	return imageList, nil
}

// Define struct to hold page data variables for extraction
type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	Links          []string
	ImageURLs      []string
}

// Extract page data utilizing other functions created above
func extractPageData(html string, pageURL string) PageData {
	// Convert rawURL to url.URL type
	parsedURL, _ := url.Parse(pageURL)

	// Extract <h1> element
	h1 := getH1FromHTML(html)

	// Extract first <p> element
	firstP := getFirstParagraphFromHTML(html)

	// Extract <a href> elements
	links, _ := getURLsFromHTML(html, parsedURL)

	// Extract <img src> elements
	images, _ := getImagesFromHTML(html, parsedURL)

	return PageData{
		URL:            pageURL,
		H1:             h1,
		FirstParagraph: firstP,
		Links:          links,
		ImageURLs:      images,
	}
}

// Takes url string and returns html contents of page
func getHTML(rawURL string) (string, error) {
	// Create request object
	req, err := http.NewRequest("GET", rawURL, http.NoBody)
	if err != nil {
		return "", err
	}
	// Add header
	req.Header.Add("User-Agent", "Web-Crawler/1.0")

	// Execute request using client
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	// Close resp body
	defer resp.Body.Close()

	// Return error if status code is 400+
	code := resp.StatusCode
	if code >= 400 {
		return "", errors.New("error: status code 400+")
	}

	// Return error if content-type header is not text/html
	contentType := resp.Header.Get("content-type")
	if !strings.Contains(contentType, "text/html") {
		return "", errors.New("error: response is not text/html")
	}
	// Read and return response body (string)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
