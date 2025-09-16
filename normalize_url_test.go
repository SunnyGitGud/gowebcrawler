package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		{
			name:     "remove Schema",
			inputURL: "https://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeURL(tt.inputURL)
			if result != tt.expected {
				t.Errorf("NormalizeURL(%q) = %q; want %q", tt.inputURL, result, tt.expected)
			}
		})
	}
}

func TestGetH1fromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "basic hi",
			inputHTML: "<html><body><h1>Test Title</h1></body></html>",
			expected:  "Test Title",
		},
		{
			name:      "no h1 tag",
			inputHTML: "<html><body>Test Title</body></html>",
			expected:  "",
		},
		{
			name:      "multiple h1 tag",
			inputHTML: "<h1>First</h1><h1>Second</h1>",
			expected:  "First",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getH1fromHTML(tt.inputHTML)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetH1FromHTMLBasic(t *testing.T) {
	inputBody := "<html><body><h1>Test Title</h1></body></html>"
	actual := getH1fromHTML(inputBody)
	expected := "Test Title"

	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	inputBody := `<html><body>
		<p>Outside paragraph.</p>
		<main>
			<p>Main paragraph.</p>
		</main>
	</body></html>`
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "Main paragraph."

	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body><a href="https://blog.boot.dev"><span>Boot.dev</span></a></body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://blog.boot.dev"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLRelative(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body><a href="/about">About</a></body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, _ := getURLsFromHTML(inputBody, baseURL)

	expected := []string{"https://blog.boot.dev/about"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLMultiple(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body>
		<a href="/about">About</a>
		<a href="https://google.com">Google</a>
	</body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, _ := getURLsFromHTML(inputBody, baseURL)

	expected := []string{"https://blog.boot.dev/about", "https://google.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body><img src="/logo.png" alt="Logo"></body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://blog.boot.dev/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body><img src="https://cdn.boot.dev/img.png"></body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, _ := getImagesFromHTML(inputBody, baseURL)

	expected := []string{"https://cdn.boot.dev/img.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLMissingAttr(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body><img alt="no src"></body></html>`

	baseURL, _ := url.Parse(inputURL)
	actual, _ := getImagesFromHTML(inputBody, baseURL)

	expected := []string{} // no src, so skip
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestExtractPageData(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`
		actual := extractPageData(inputBody, inputURL)

		expected := PageData {
		URL:             "https://blog.boot.dev",
		H1:              "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutGoingLinks:  []string{"https://blog.boot.dev/link1"},
		ImageUrls:      []string{"https://blog.boot.dev/image1.jpg"},
		}
		if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

