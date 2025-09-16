package main

import (
	"log"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func normalizeURL( rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)	
	if err != nil {
		return  rawURL, err
	}
	return  parsedURL.Host + parsedURL.Path, err
}

func getH1fromHTML(html string) string {
	doc , err  := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}

	h1 := doc.Find("h1").First()
	if h1.Length() == 0 {
		return ""
	}

	return  h1.Text()
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	if pmain := doc.Find("main").First(); pmain.Length() > 0 {
		if pf := pmain.Find("p").First();pf.Length() > 0 {
			return pf.Text()
		}
	}
	if pf := doc.Find("p").First(); pf.Length() > 0 {
	  return pf.Text()
	}
	return ""
}


func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		log.Fatal(err)
	}

	var urls []string
	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return 
		}

		uf, err := url.Parse(href)
		if err != nil {
			return 
		}
		abs := baseURL.ResolveReference(uf)	
		urls = append(urls, abs.String())
	})
	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		log.Fatal(err)
	}

	var urls []string
	doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		isrc, exists := s.Attr("src")
		if !exists {
			return 
		}

		iif, err := url.Parse(isrc)
		if err != nil {
			return 
		}
		abs := baseURL.ResolveReference(iif)	
		urls = append(urls, abs.String())
	})
	if len(urls) == 0 {
		return []string{}, nil
	}
	return urls, nil
}


type PageData struct {
	URL string
	H1 string
	FirstParagraph string
	OutGoingLinks []string
	ImageUrls []string
}

func extractPageData(html, pageURL string) PageData {
	baseURL, err := url.Parse(pageURL)
	if err != nil {	
		return PageData{URL : pageURL}
	}

	h1 := getH1fromHTML(html)
	fpara := getFirstParagraphFromHTML(html)
	links, _ := getURLsFromHTML(html, baseURL)
	images, _ := getImagesFromHTML(html, baseURL)

	return  PageData{
		URL: pageURL,
		H1: h1,
		FirstParagraph: fpara,
		OutGoingLinks: links,
		ImageUrls: images,
	}
}

