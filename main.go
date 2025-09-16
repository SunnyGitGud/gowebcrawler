package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)


func getHTML(rawURL string) (string, error){
	req, err := http.NewRequest("GET", rawURL, nil) 
	if err != nil {
		return "", fmt.Errorf("failed to create NewRequest")
	}

	req.Header.Set(
		"User-Agent",
		"BootCrawler/1.0",
	)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send http req")
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	contentType := resp.Header.Get("content-type")
	if !strings.HasPrefix(contentType, "text/html") {
		return "", fmt.Errorf("cannot parse this contentType %s", contentType)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response")
	}

	return string(body), nil
}


type config struct {
	pages map[string]PageData
	baseURL *url.URL
	mu *sync.Mutex
	concurrControl chan struct{}
	wg *sync.WaitGroup
	maxPages int
}

func (cfg *config) addPageVisit(normalizeURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if _, visited := cfg.pages[normalizeURL]; visited {
		return false
	}

	cfg.pages[normalizeURL] = PageData{URL : normalizeURL}
	return true
}

func (cfg *config) setPageData(normalizeURL string, data PageData) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normalizeURL] = data
}


func configure(rawBaseURL string, maxConcurr int, maxPages int) (*config, error) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return  nil, fmt.Errorf("could not parse baseURL: %v", err)
	}

	return &config{
		pages: make(map[string]PageData),
		baseURL: baseURL,
		mu: &sync.Mutex{},
		concurrControl: make(chan struct{}, maxConcurr),
		wg: &sync.WaitGroup{},
		maxPages: maxPages,
	}, nil
}

func (cfg *config) pagesLen() int {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	return len(cfg.pages)
}

func (cfg *config)crawlPage(rawCurrentURL string) {
	cfg.concurrControl <- struct{}{}
	defer func() {
		<-cfg.concurrControl
		cfg.wg.Done()
	}()

	if cfg.pagesLen() >= cfg.maxPages {
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Errorf("could not parse currentURL %s : %v\n", rawCurrentURL, err)
		return 
	}

	if currentURL.Hostname() != cfg.baseURL.Hostname() {
		return
	}

	normalizeURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Errorf("error normalizeURL: %v", err)
		return 
	}

	isFirst := cfg.addPageVisit(normalizeURL)
	if !isFirst {
		return
	}

	fmt.Println("crawling %s\n", rawCurrentURL)

	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error htmlBody: %v", err)
		return
	}

	pageData := extractPageData(htmlBody, rawCurrentURL)
	cfg.setPageData(normalizeURL, pageData)

	for _, nextURL := range pageData.OutGoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(nextURL)
	}
}

func main() {
	args := os.Args
	if len(args) < 4 {
		fmt.Println("not enought arguements provided")
		fmt.Println("usage: crawler <baseURL> <maxConcurr> <maxPages>")
		os.Exit(1)
	}
	if len(args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURL := args[1]
	maxConcurrString := args[2]
	maxPagesString := args[3]

	maxConcurr, err := strconv.Atoi(maxConcurrString)
	if err != nil {
		fmt.Printf("error maxConcurr: %v", err)
		return
	}

	maxPages, err := strconv.Atoi(maxPagesString) 
	if err != nil {
		fmt.Printf("error maxPages: %v", err)
	}

	cfg, err := configure(baseURL, maxConcurr, maxPages)
	if err != nil {
		fmt.Printf("error configure: %v", err)
		return
	}

	fmt.Printf("starting crawl of : %s .. \n", baseURL)

	cfg.wg.Add(1)
	go cfg.crawlPage(baseURL)
	cfg.wg.Wait()

	if err := writeCSVReport(cfg.pages, "report.csv"); err != nil {
		fmt.Printf("error writing the CSV report : %v", err)
		os.Exit(1)
	}
	fmt.Println("report saved to CSV")

}
