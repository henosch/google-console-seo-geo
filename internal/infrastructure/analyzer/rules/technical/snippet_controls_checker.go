package technical

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// SnippetControlsChecker flags preview controls that keep an indexable page
// out of Google snippets and AI features: nosnippet / max-snippet:0 (meta
// robots, googlebot meta, X-Robots-Tag), a very small max-snippet, and
// data-nosnippet around most of the text. Per Google's robots meta spec,
// nosnippet applies to web search, Images, Discover, AI Overviews and AI Mode
// and prevents use as direct input for AI Overviews and AI Mode.
type SnippetControlsChecker struct{}

const smallMaxSnippet = 50

func (c *SnippetControlsChecker) Check(page crawler.PageData) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("robots_nosnippet", valueobject.CategoryTechnical, valueobject.SeverityHigh)
	rule.AffectedURL = page.URL
	if page.IsNoindex || page.StatusCode >= 300 {
		rule.Skip("Page is not indexable")
		return []valueobject.AuditRule{rule}
	}

	directives := crawler.RobotsDirectives(page, "googlebot")
	for _, directive := range directives {
		if directive == "nosnippet" {
			rule.Fail(
				"nosnippet keeps this page out of Google snippets, AI Overviews and AI Mode",
				"Remove nosnippet from the robots meta tag / X-Robots-Tag unless you deliberately want no text preview. To hide only parts of a page, wrap them in data-nosnippet instead.",
			)
			rule.WithDetails("Directives: " + strings.Join(directives, ", "))
			return []valueobject.AuditRule{rule}
		}
		if value, found := strings.CutPrefix(directive, "max-snippet:"); found {
			length, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil || length < 0 {
				continue // -1 = no limit
			}
			if length == 0 {
				rule.Fail(
					"max-snippet:0 works like nosnippet: no Google snippet and no use in AI Overviews/AI Mode",
					"Remove max-snippet:0 or set max-snippet:-1 (no limit).",
				)
				rule.WithDetails("Directives: " + strings.Join(directives, ", "))
				return []valueobject.AuditRule{rule}
			}
			if length < smallMaxSnippet {
				rule.Warn(
					fmt.Sprintf("max-snippet:%d allows only very short Google snippets", length),
					"A small max-snippet limits how much text Google can show and use in AI features. Use max-snippet:-1 unless you need the limit.",
				)
				rule.WithDetails("Directives: " + strings.Join(directives, ", "))
				return []valueobject.AuditRule{rule}
			}
		}
	}

	if page.Document != nil && len(strings.Fields(page.BodyText)) >= 50 {
		hidden := 0
		page.Document.Find("[data-nosnippet]").Each(func(_ int, selection *goquery.Selection) {
			if selection.ParentsFiltered("[data-nosnippet]").Length() == 0 {
				hidden += len(strings.Fields(selection.Text()))
			}
		})
		total := len(strings.Fields(page.BodyText))
		if hidden*2 > total {
			rule.Warn(
				fmt.Sprintf("data-nosnippet hides %d of %d words from Google snippets and AI features", hidden, total),
				"Use data-nosnippet only for parts that must not appear in previews (e.g. legal boilerplate), not for the main content.",
			)
			return []valueobject.AuditRule{rule}
		}
	}

	rule.Pass("No preview controls block Google snippets or AI features")
	return []valueobject.AuditRule{rule}
}
