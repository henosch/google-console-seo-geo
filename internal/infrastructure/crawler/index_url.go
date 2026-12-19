package crawler

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// directoryIndexFile matches the default document of a directory
// (index.html, index.htm, index.php, default.aspx, ...).
var directoryIndexFile = regexp.MustCompile(`(?i)/(index|default)\.(html?|php[0-9]?|aspx?|cfm|shtml|jsp)$`)

// IsDirectoryIndexURL reports whether rawURL names a directory's default
// document (e.g. /index.html) without a query string.
func IsDirectoryIndexURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	return err == nil && parsed.RawQuery == "" && directoryIndexFile.MatchString(parsed.Path)
}

// DirectoryIndexURL maps https://example.com/blog/index.html to
// https://example.com/blog/ (fragment dropped). The server answers both with
// the same document, so the crawler visits only the directory URL instead of
// reporting the same page twice. URLs with a query string are left alone.
func DirectoryIndexURL(rawURL string) string {
	if !IsDirectoryIndexURL(rawURL) {
		return rawURL
	}
	parsed, _ := url.Parse(rawURL)
	location := directoryIndexFile.FindStringIndex(parsed.Path)
	parsed.Path = parsed.Path[:location[0]+1]
	parsed.RawPath = ""
	parsed.Fragment = ""
	return parsed.String()
}

// QueryVariantCanonical returns the canonical URL of a page whose URL has a
// query string and whose canonical points to the same host and path (with a
// different or no query), e.g. /contact.php?lang=de&reload=1 -> /contact.php.
// Otherwise it returns "". Canonicals to other paths are left to the canonical
// rules, so a misconfigured canonical never hides a page from the audit.
func QueryVariantCanonical(document *goquery.Document, pageURL *url.URL) string {
	if pageURL == nil || pageURL.RawQuery == "" {
		return ""
	}
	href, ok := document.Find(`link[rel="canonical"]`).First().Attr("href")
	if !ok || strings.TrimSpace(href) == "" {
		return ""
	}
	canonical, err := pageURL.Parse(strings.TrimSpace(href))
	if err != nil {
		return ""
	}
	canonical.Fragment = ""
	samePath := strings.TrimSuffix(canonical.Path, "/") == strings.TrimSuffix(pageURL.Path, "/")
	if !strings.EqualFold(canonical.Host, pageURL.Host) || !samePath || canonical.RawQuery == pageURL.RawQuery {
		return ""
	}
	return canonical.String()
}
