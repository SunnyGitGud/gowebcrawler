# Go Web Crawler

A simple concurrent web crawler written in Go.  
It fetches pages from a given base URL, extracts metadata (H1 tags, first paragraph, outgoing links, and image URLs), and saves the results to a CSV file.

---

## Features
- Concurrent crawling with configurable limits
- Extracts:
  - Page URL
  - First `<h1>` text
  - First `<p>` paragraph
  - Outgoing links
  - Image URLs
- Saves results into a structured CSV report (`report.csv`)

---

## Installation

Clone the repository:

```bash
git clone https://github.com/your-username/your-repo.git
cd your-repo

