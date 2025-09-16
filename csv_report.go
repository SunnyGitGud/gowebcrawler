package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)


func writeCSVReport (pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return  fmt.Errorf("failed to create file: %v", err )
	}

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"page_url", "h1","first_paragraph", "outgoing_links_urls", "images_urls"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %v", err)
	}
	
	for _, page := range pages {
		row := []string{
			page.URL,page.H1, page.FirstParagraph, strings.Join(page.OutGoingLinks, ";"),strings.Join(page.ImageUrls, ";"),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write row %s : %v",page.URL, err)
		}
	}
	return nil
} 
