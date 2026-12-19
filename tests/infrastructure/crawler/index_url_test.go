package crawler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func TestDirectoryIndexURL(t *testing.T) {
	cases := map[string]string{
		"https://example.com/index.html":       "https://example.com/",
		"https://example.com/blog/index.php":   "https://example.com/blog/",
		"https://example.com/Default.aspx#top": "https://example.com/",
		"https://example.com/index.php?p=2":    "https://example.com/index.php?p=2",
		"https://example.com/about.html":       "https://example.com/about.html",
		"https://example.com/myindex.html":     "https://example.com/myindex.html",
	}
	for input, want := range cases {
		if got := crawler.DirectoryIndexURL(input); got != want {
			t.Errorf("DirectoryIndexURL(%q) = %q, want %q", input, got, want)
		}
	}
}

// / and /index.html are one page, and so is a query variant whose canonical
// is the same path (language switch contact.php?lang=de&reload=1).
func TestCrawl_IndexFileIsCrawledOnce(t *testing.T) {
	home := `<html><head><title>Home</title></head><body><a href="index.html">HOME</a> <a href="/about.html">About</a></body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch request.URL.Path {
		case "/", "/index.html":
			writer.Write([]byte(home))
		case "/about.html":
			writer.Write([]byte(`<html><body><a href="/index.html">Home</a> <a href="/contact.php?lang=de&reload=1">DE</a> <a href="/contact.php">Kontakt</a></body></html>`))
		case "/contact.php":
			canonical := "http://" + request.Host + "/contact.php"
			writer.Write([]byte(`<html><head><link rel="canonical" href="` + canonical + `"></head><body>Kontakt</body></html>`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	result, err := crawler.NewSiteCrawler().Crawl(server.URL, crawler.CrawlOptions{MaxPages: 20}, nil)
	if err != nil {
		t.Fatalf("crawl: %v", err)
	}
	var urls []string
	for _, page := range result.Pages {
		urls = append(urls, page.URL)
		if strings.HasSuffix(page.URL, "/index.html") {
			t.Errorf("index.html crawled as a separate page")
		}
	}
	if len(result.Pages) != 3 {
		t.Errorf("want 3 pages (/, /about.html, /contact.php), got %d: %v", len(result.Pages), urls)
	}
	if len(result.CanonicalVariants) != 1 {
		t.Errorf("contact.php?lang=de&reload=1 should be recorded as canonical variant, got %v", result.CanonicalVariants)
	}
}
