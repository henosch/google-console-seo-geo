package structured_data

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// SiteIdentityChecker checks how Google names and shows the site in results:
// a WebSite schema with name on the homepage (site names) and a crawlable
// favicon of at least 48x48 px (favicon guidelines).
type SiteIdentityChecker struct {
	Client *http.Client // optional, for tests
}

var iconSizes = regexp.MustCompile(`(\d+)x(\d+)`)

func (c *SiteIdentityChecker) EstimateWork(result crawler.CrawlResult) int { return 1 }

func (c *SiteIdentityChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	home := homepage(result)
	return []valueobject.AuditRule{c.siteName(home), c.favicon(result, home)}
}

func homepage(result crawler.CrawlResult) *crawler.PageData {
	base := strings.TrimSuffix(result.BaseURL, "/")
	for index := range result.Pages {
		if strings.TrimSuffix(result.Pages[index].URL, "/") == base {
			return &result.Pages[index]
		}
	}
	if len(result.Pages) > 0 {
		return &result.Pages[0]
	}
	return nil
}

func (c *SiteIdentityChecker) siteName(home *crawler.PageData) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("site_name_schema", valueobject.CategoryStructuredData, valueobject.SeverityLow)
	if home == nil {
		rule.Skip("Homepage not crawled")
		return rule
	}
	rule.AffectedURL = home.URL
	for _, node := range crawler.JSONLDNodes(home.Document) {
		for _, schemaType := range crawler.JSONLDTypes(node) {
			if strings.EqualFold(schemaType, "WebSite") {
				if name, ok := node["name"].(string); ok && strings.TrimSpace(name) != "" {
					rule.Pass("Homepage declares the site name: " + name)
					return rule
				}
			}
		}
	}
	rule.Warn(
		"No WebSite structured data with a site name on the homepage",
		`Add WebSite markup to the homepage so Google shows your preferred site name in results: {"@context":"https://schema.org","@type":"WebSite","name":"Your Site","url":"https://example.com/"} (alternateName is optional).`,
	)
	return rule
}

func (c *SiteIdentityChecker) favicon(result crawler.CrawlResult, home *crawler.PageData) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("favicon", valueobject.CategoryOnPage, valueobject.SeverityLow)
	defer result.Progress.Done(1)
	if home == nil || home.Document == nil {
		rule.Skip("Homepage not crawled")
		return rule
	}
	rule.AffectedURL = home.URL
	base, err := url.Parse(home.URL)
	if err != nil {
		rule.Skip("Invalid homepage URL")
		return rule
	}

	iconURL, largest, inlineIcon := "", 0, false
	home.Document.Find(`link[rel]`).Each(func(_ int, selection *goquery.Selection) {
		rel := " " + strings.ToLower(selection.AttrOr("rel", "")) + " "
		if !strings.Contains(rel, " icon ") && !strings.Contains(rel, "apple-touch-icon") {
			return
		}
		href, ok := selection.Attr("href")
		if !ok {
			return
		}
		// Inline data: icons work in browsers, but Google needs a crawlable file.
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(href)), "data:") {
			inlineIcon = true
			return
		}
		resolved, err := base.Parse(strings.TrimSpace(href))
		if err != nil {
			return
		}
		size := 0
		if match := iconSizes.FindStringSubmatch(selection.AttrOr("sizes", "")); match != nil {
			size, _ = strconv.Atoi(match[1])
		}
		if iconURL == "" || size > largest {
			iconURL, largest = resolved.String(), size
		}
	})
	declared := iconURL != ""
	if !declared {
		iconURL = base.Scheme + "://" + base.Host + "/favicon.ico"
	}

	status := c.fetchStatus(iconURL)
	switch {
	case status != http.StatusOK && declared:
		rule.Fail(fmt.Sprintf("Favicon %s is not reachable (HTTP %d)", iconURL, status),
			"Make the favicon file crawlable (HTTP 200, not blocked in robots.txt) so Google can show it next to your results.")
	case status != http.StatusOK:
		if inlineIcon {
			rule.Warn("Favicon is only an inline data: URI and /favicon.ico is not reachable",
				`Google cannot use inline (data:) favicons. Serve the icon as a file, e.g. <link rel="icon" href="/favicon.png" sizes="48x48">.`)
			break
		}
		rule.Warn("No favicon declared and /favicon.ico is not reachable",
			`Add <link rel="icon" href="/favicon.png" sizes="48x48"> (square, a multiple of 48 px) to the homepage so Google can show it in results.`)
	case largest > 0 && largest < 48:
		rule.Warn(fmt.Sprintf("Largest declared favicon is %dx%d px", largest, largest),
			"Google recommends a square favicon of at least 48x48 px (a multiple of 48). Add a larger icon with a sizes attribute.")
	default:
		rule.Pass("Favicon is declared and reachable: " + iconURL)
	}
	return rule
}

func (c *SiteIdentityChecker) fetchStatus(target string) int {
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return 0
	}
	request.Header.Set("User-Agent", crawler.BrowserUserAgent)
	response, err := client.Do(request)
	if err != nil {
		return 0
	}
	response.Body.Close()
	return response.StatusCode
}
