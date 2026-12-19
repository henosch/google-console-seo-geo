package technical

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// JSContentChecker flags pages whose HTML contains (almost) no text but an
// empty app container or a "please enable JavaScript" notice: the content
// only exists after JavaScript runs. Google can render JavaScript, but
// rendering is deferred and can fail; other search engines and most AI
// crawlers do not run JavaScript at all.
type JSContentChecker struct{}

var appContainers = `#root, #app, #__next, #__nuxt, #___gatsby, [data-reactroot], app-root, #svelte, [ng-version]`

func (c *JSContentChecker) Check(page crawler.PageData) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("js_dependent_content", valueobject.CategoryTechnical, valueobject.SeverityMedium)
	rule.AffectedURL = page.URL
	if page.Document == nil || page.StatusCode >= 300 {
		rule.Skip("No HTML to check")
		return []valueobject.AuditRule{rule}
	}

	words := len(strings.Fields(page.BodyText))
	if words >= 80 {
		rule.Pass("Content is present in the HTML without JavaScript")
		return []valueobject.AuditRule{rule}
	}

	emptyContainer := false
	page.Document.Find(appContainers).Each(func(_ int, selection *goquery.Selection) {
		if len(strings.Fields(selection.Text())) < 20 {
			emptyContainer = true
		}
	})
	noscript := strings.ToLower(page.Document.Find("noscript").Text())
	needsJS := strings.Contains(noscript, "javascript")

	if (emptyContainer || needsJS) && len(page.Scripts) > 0 {
		rule.Warn(
			"Page content is only created by JavaScript (almost no text in the HTML)",
			"Render the main content on the server (SSR, static generation or prerendering). Google renders JavaScript later and not always; Bing and most AI crawlers do not execute it.",
		)
		return []valueobject.AuditRule{rule}
	}
	rule.Pass("No sign of JavaScript-only content")
	return []valueobject.AuditRule{rule}
}
