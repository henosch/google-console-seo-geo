package technical

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// Soft404Checker finds soft 404s (Google Search Central): a URL that does not
// exist must answer 404/410. It requests a random, non-existent URL and looks
// for crawled pages that answer 200 but read like an error page.
type Soft404Checker struct {
	Client *http.Client // optional, for tests
}

var notFoundText = regexp.MustCompile(`(?i)(\b404\b|page not found|not found|nicht gefunden|seite existiert nicht|page introuvable|página no encontrada|pagina non trovata)`)

func (c *Soft404Checker) EstimateWork(result crawler.CrawlResult) int { return 1 }

func (c *Soft404Checker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("soft_404", valueobject.CategoryTechnical, valueobject.SeverityMedium)
	var findings []string

	probeURL := strings.TrimSuffix(result.BaseURL, "/") + "/seo-crawler-404-check-" + randomToken()
	status, finalURL, err := c.probe(probeURL)
	result.Progress.Done(1)
	if err == nil && status == http.StatusOK {
		note := ""
		if finalURL != probeURL {
			note = " after a redirect to " + finalURL
		}
		findings = append(findings, fmt.Sprintf("Non-existent URL %s answers 200%s instead of 404", probeURL, note))
	}

	for _, page := range result.Pages {
		if page.StatusCode != http.StatusOK || page.Document == nil {
			continue
		}
		title := strings.TrimSpace(page.Document.Find("title").First().Text())
		heading := strings.TrimSpace(page.Document.Find("h1").First().Text())
		if (notFoundText.MatchString(title) || notFoundText.MatchString(heading)) && len(strings.Fields(page.BodyText)) < 150 {
			findings = append(findings, fmt.Sprintf("%s answers 200 but looks like an error page (%q)", page.URL, firstNonEmpty(heading, title)))
		}
	}

	if err != nil && len(findings) == 0 {
		rule.Skip("Could not test the 404 handling")
		return []valueobject.AuditRule{rule}
	}
	if len(findings) == 0 {
		rule.Pass("Missing pages answer with a 404 status")
		return []valueobject.AuditRule{rule}
	}
	rule.Fail(
		fmt.Sprintf("%d soft 404(s): missing pages answer 200", len(findings)),
		"Return HTTP 404 (or 410) for pages that do not exist, also on the custom error page, and do not redirect missing URLs to the homepage. Google reports such URLs as soft 404 and wastes crawl budget on them.",
	)
	rule.WithDetails(strings.Join(findings, "\n"))
	return []valueobject.AuditRule{rule}
}

func (c *Soft404Checker) probe(probeURL string) (int, string, error) {
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	request, err := http.NewRequest(http.MethodGet, probeURL, nil)
	if err != nil {
		return 0, "", err
	}
	request.Header.Set("User-Agent", crawler.BrowserUserAgent)
	response, err := client.Do(request)
	if err != nil {
		return 0, "", err
	}
	response.Body.Close()
	return response.StatusCode, response.Request.URL.String(), nil
}

func randomToken() string {
	buffer := make([]byte, 6)
	_, _ = rand.Read(buffer)
	return hex.EncodeToString(buffer)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
