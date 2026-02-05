package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	// Create csv file
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Create writer
	w := csv.NewWriter(file)

	// Define csv columns
	err = w.Write([]string{
		"page_url",
		"h1",
		"first_paragraph",
		"outgoing_link_urls",
		"image_urls",
	})
	if err != nil {
		return err
	}
	// Iterate over pages to fill csv file
	for url, page := range pages {
		// Combine urls with ";"
		urls := strings.Join(page.Links, ";")

		// Combine image urls with ";"
		imageUrls := strings.Join(page.ImageURLs, ";")

		// Add page data to slice to be added to csv
		row := []string{
			url,
			page.H1,
			page.FirstParagraph,
			urls,
			imageUrls,
		}
		// Write row to csv file
		w.Write(row)
	}
	// Write any remaining data to csv
	w.Flush()

	// Check for error with Flush
	if err := w.Error(); err != nil {
		return err
	}
	return nil
}
