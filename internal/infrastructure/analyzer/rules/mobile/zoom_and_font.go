package mobile

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

var maximumScale = regexp.MustCompile(`maximum-scale\s*=\s*([0-9.]+)`)

// zoomRule flags viewports that stop users from zooming (user-scalable=no or
// maximum-scale below 2). Lighthouse lists this under accessibility
// (meta-viewport); people with small screens or poor eyesight need zoom.
func zoomRule(pageURL, viewport string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("mobile_zoom_allowed", valueobject.CategoryMobile, valueobject.SeverityLow)
	rule.AffectedURL = pageURL
	lower := strings.ToLower(strings.ReplaceAll(viewport, " ", ""))
	if strings.Contains(lower, "user-scalable=no") || strings.Contains(lower, "user-scalable=0") {
		rule.Warn("Viewport disables zoom (user-scalable=no)",
			"Remove user-scalable=no from the viewport meta tag so visitors can zoom text on mobile.")
		return rule
	}
	if match := maximumScale.FindStringSubmatch(lower); match != nil {
		if value, err := strconv.ParseFloat(match[1], 64); err == nil && value < 2 {
			rule.Warn(fmt.Sprintf("Viewport limits zoom (maximum-scale=%s)", match[1]),
				"Remove maximum-scale or set it to at least 5 so visitors can zoom text on mobile.")
			return rule
		}
	}
	rule.Pass("Visitors can zoom on mobile")
	return rule
}

// FontSizeChecker looks for small base font sizes in the site's CSS (inline
// <style> blocks and up to maxStylesheets same-site stylesheets): font-size
// below 12px on html, body, p, li or td. Google retired its Mobile Usability
// report in 2023 and Lighthouse 13 dropped the font-size audit as no longer
// an SEO concern, so this is a readability rule of thumb.
type FontSizeChecker struct {
	Client *http.Client // optional, for tests
}

const (
	maxStylesheets = 5
	minFontSizePx  = 12.0
)

var (
	cssRuleBlock  = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	fontSizeDecl  = regexp.MustCompile(`(?i)font-size\s*:\s*([0-9.]+)(px|pt)\b`)
	textSelectors = regexp.MustCompile(`(?i)(^|[\s,>+~])(html|body|p|li|td|article|main)([\s,.:#\[>+~]|$)`)
	mediaPrint    = regexp.MustCompile(`(?is)@media\s+print[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}`)
)

func (c *FontSizeChecker) EstimateWork(result crawler.CrawlResult) int {
	return len(sameSiteStylesheets(result))
}

func (c *FontSizeChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("mobile_font_size", valueobject.CategoryMobile, valueobject.SeverityLow)

	var findings []string
	seen := map[string]bool{}
	addFindings := func(source, css string) {
		for _, finding := range smallFontSizes(css) {
			line := source + ": " + finding
			if !seen[line] {
				seen[line] = true
				findings = append(findings, line)
			}
		}
	}

	for _, page := range result.Pages {
		if page.Document == nil {
			continue
		}
		page.Document.Find("style").Each(func(_ int, selection *goquery.Selection) {
			addFindings(page.URL+" (inline <style>)", selection.Text())
		})
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	for _, stylesheet := range sameSiteStylesheets(result) {
		addFindings(stylesheet, fetchCSS(client, stylesheet))
		result.Progress.Done(1)
	}

	if len(findings) == 0 {
		rule.Pass("No base font size below 12px found in the CSS")
		return []valueobject.AuditRule{rule}
	}
	sort.Strings(findings)
	if len(findings) > 20 {
		findings = append(findings[:20], fmt.Sprintf("… and %d more", len(findings)-20))
	}
	rule.Warn(fmt.Sprintf("Text styles with font-size below %.0fpx found", minFontSizePx),
		"Use at least 16px for body text on mobile (12px as an absolute minimum for small print). Small text is hard to read on phones; Lighthouse used to report it as \"Document doesn't use legible font sizes\".")
	rule.WithDetails(strings.Join(findings, "\n"))
	return []valueobject.AuditRule{rule}
}

// smallFontSizes returns "selector { font-size: Npx }" for text selectors
// with a font size below the minimum (print styles ignored).
func smallFontSizes(css string) []string {
	css = mediaPrint.ReplaceAllString(css, "")
	var findings []string
	for _, block := range cssRuleBlock.FindAllStringSubmatch(css, -1) {
		selector := strings.TrimSpace(block[1])
		if !textSelectors.MatchString(selector) {
			continue
		}
		for _, declaration := range fontSizeDecl.FindAllStringSubmatch(block[2], -1) {
			size, err := strconv.ParseFloat(declaration[1], 64)
			if err != nil {
				continue
			}
			if strings.EqualFold(declaration[2], "pt") {
				size *= 4.0 / 3.0
			}
			if size > 0 && size < minFontSizePx {
				if len(selector) > 80 {
					selector = selector[:80] + "…"
				}
				findings = append(findings, fmt.Sprintf("%s { font-size: %s%s }", selector, declaration[1], strings.ToLower(declaration[2])))
			}
		}
	}
	return findings
}

func sameSiteStylesheets(result crawler.CrawlResult) []string {
	seen := map[string]bool{}
	var stylesheets []string
	base := strings.TrimSuffix(result.BaseURL, "/")
	for _, page := range result.Pages {
		for _, stylesheet := range page.Stylesheets {
			if base == "" || !strings.HasPrefix(stylesheet.URL, base+"/") || seen[stylesheet.URL] {
				continue
			}
			seen[stylesheet.URL] = true
			stylesheets = append(stylesheets, stylesheet.URL)
			if len(stylesheets) == maxStylesheets {
				return stylesheets
			}
		}
	}
	return stylesheets
}

func fetchCSS(client *http.Client, target string) string {
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return ""
	}
	request.Header.Set("User-Agent", crawler.BrowserUserAgent)
	response, err := client.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ""
	}
	body, _ := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	return string(body)
}
