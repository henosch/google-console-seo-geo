// Package bing checks what Bing (and Copilot, which uses the Bing index)
// needs, based on the Bing Webmaster Guidelines and Bing's webmaster blog.
package bing

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type BingChecker struct {
	Client *http.Client // optional, for tests
}

func (c *BingChecker) EstimateWork(result crawler.CrawlResult) int { return 1 }

func (c *BingChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	return []valueobject.AuditRule{
		sitemapInRobots(result),
		sitemapLastmod(result),
		copilotSnippet(result),
		c.webmasterVerification(result),
	}
}

func sitemapInRobots(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("bing_sitemap_in_robots", valueobject.CategoryBing, valueobject.SeverityMedium)
	if strings.TrimSpace(result.RobotsTxt) == "" {
		rule.Warn("No robots.txt, so Bing cannot discover the sitemap from it",
			"Add a robots.txt with a Sitemap: line, or submit the sitemap in Bing Webmaster Tools.")
		return rule
	}
	for _, line := range strings.Split(result.RobotsTxt, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "sitemap:") {
			rule.Pass("robots.txt references the sitemap")
			return rule
		}
	}
	rule.Warn("robots.txt does not reference a sitemap",
		"Bing discovers sitemaps via robots.txt or Bing Webmaster Tools. Add: Sitemap: https://example.com/sitemap.xml")
	return rule
}

type lastmodEntry struct {
	Loc     string `xml:"loc"`
	Lastmod string `xml:"lastmod"`
}

type lastmodDocument struct {
	URLs     []lastmodEntry `xml:"url"`
	Sitemaps []lastmodEntry `xml:"sitemap"`
}

func sitemapLastmod(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("bing_sitemap_lastmod", valueobject.CategoryBing, valueobject.SeverityMedium)
	if strings.TrimSpace(result.SitemapXML) == "" {
		rule.Skip("No sitemap found")
		return rule
	}
	var document lastmodDocument
	if xml.Unmarshal([]byte(result.SitemapXML), &document) != nil {
		rule.Skip("Sitemap could not be parsed")
		return rule
	}
	entries := append(document.URLs, document.Sitemaps...)
	if len(entries) == 0 {
		rule.Skip("Sitemap has no entries")
		return rule
	}
	withLastmod := 0
	for _, entry := range entries {
		if strings.TrimSpace(entry.Lastmod) != "" {
			withLastmod++
		}
	}
	if withLastmod*10 >= len(entries)*8 {
		rule.Pass(fmt.Sprintf("%d of %d sitemap entries have lastmod", withLastmod, len(entries)))
		return rule
	}
	rule.Warn(fmt.Sprintf("Only %d of %d sitemap entries have lastmod", withLastmod, len(entries)),
		"Bing uses accurate lastmod dates to decide what to recrawl, which matters for fresh answers in Bing and Copilot. Set lastmod to the real last content change (not the build time) for every URL.")
	return rule
}

func copilotSnippet(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("bing_copilot_snippet", valueobject.CategoryBing, valueobject.SeverityHigh)
	var findings []string
	for _, page := range result.Pages {
		if page.IsNoindex {
			continue
		}
		for _, directive := range crawler.RobotsDirectives(page, "bingbot") {
			switch directive {
			case "noarchive":
				findings = append(findings, page.URL+": noarchive (content not used in Copilot/Bing chat answers)")
			case "nocache":
				findings = append(findings, page.URL+": nocache (Copilot/Bing chat may only use URL, title and snippet)")
			}
		}
	}
	if len(findings) == 0 {
		rule.Pass("No noarchive/nocache directives limit use in Copilot answers")
		return rule
	}
	rule.Warn(fmt.Sprintf("%d page(s) limit their use in Copilot / Bing chat answers", len(findings)),
		"Bing documents noarchive (no use in chat answers) and nocache (only URL, title and snippet) for its AI answers. Remove them from robots meta / X-Robots-Tag if the pages should be cited in Copilot.")
	rule.WithDetails(strings.Join(findings, "\n"))
	return rule
}

func (c *BingChecker) webmasterVerification(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("bing_webmaster_verification", valueobject.CategoryBing, valueobject.SeverityLow)
	defer result.Progress.Done(1)
	for _, page := range result.Pages {
		if page.Document != nil && page.Document.Find(`meta[name="msvalidate.01"]`).Length() > 0 {
			rule.Pass("Bing Webmaster Tools verification meta tag found")
			return rule
		}
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	authURL := strings.TrimSuffix(result.BaseURL, "/") + "/BingSiteAuth.xml"
	if request, err := http.NewRequest(http.MethodGet, authURL, nil); err == nil {
		request.Header.Set("User-Agent", crawler.BrowserUserAgent)
		if response, err := client.Do(request); err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				rule.Pass("BingSiteAuth.xml found (site verified in Bing Webmaster Tools)")
				return rule
			}
		}
	}
	rule.Warn("No Bing Webmaster Tools verification found",
		"Verify the site in Bing Webmaster Tools (meta tag msvalidate.01, BingSiteAuth.xml or DNS) to submit sitemaps, use IndexNow and see how often Copilot cites your pages (AI Performance report). DNS verification cannot be detected by this check.")
	return rule
}
