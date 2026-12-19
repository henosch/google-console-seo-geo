package analyzer_test

import (
	"strings"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/eeat"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/links"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func TestFindPrivacyPolicyPage(t *testing.T) {
	home := makePageDataWithURL("https://example.com/", `<html><body><h1>Willkommen</h1></body></html>`)

	cases := []struct {
		name  string
		pages []crawler.PageData
		how   string
	}{
		{"url", []crawler.PageData{home, makePageDataWithURL("https://example.com/datenschutz/", `<html><body><h1>DS</h1></body></html>`)}, "URL"},
		{"heading in impressum", []crawler.PageData{home, makePageDataWithURL("https://example.com/impressum.html", `<html><body><h1>Impressum &amp; Datenschutz</h1></body></html>`)}, "heading"},
		{"link text", []crawler.PageData{
			func() crawler.PageData {
				page := home
				page.InternalLinks = []crawler.LinkData{{URL: "https://example.com/rechtliches.html#ds", AnchorText: "Datenschutzerklärung"}}
				return page
			}(),
			makePageDataWithURL("https://example.com/rechtliches.html", `<html><body><h1>Rechtliches</h1></body></html>`),
		}, "link text"},
		{"impressum text", []crawler.PageData{home, func() crawler.PageData {
			page := makePageDataWithURL("https://example.com/impressum.html", `<html><body><h1>Impressum</h1></body></html>`)
			page.BodyText = "Angaben gemäß § 5 DDG. Hinweise zum Datenschutz: Wir verarbeiten personenbezogene Daten nur ..."
			return page
		}()}, "legal notice"},
	}
	for _, testCase := range cases {
		page, how := eeat.FindPrivacyPolicyPage(testCase.pages)
		if page == nil || how != testCase.how {
			t.Errorf("%s: want found via %q, got page=%v how=%q", testCase.name, testCase.how, page != nil, how)
		}
	}

	if page, _ := eeat.FindPrivacyPolicyPage([]crawler.PageData{home, makePageDataWithURL("https://example.com/impressum.html", `<html><body><h1>Impressum</h1></body></html>`)}); page != nil {
		t.Errorf("an imprint without privacy content must not count, got %s", page.URL)
	}
}

func TestIndexFileLinkChecker(t *testing.T) {
	page := makePageDataWithURL("https://example.com/about.html", `<html></html>`)
	page.InternalLinks = []crawler.LinkData{{URL: "https://example.com/index.html", AnchorText: "HOME"}}
	other := makePageDataWithURL("https://example.com/", `<html></html>`)
	other.InternalLinks = page.InternalLinks

	rules := (&links.IndexFileLinkChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{page, other}})
	if len(rules) != 1 || rules[0].Result != valueobject.RuleResultWarning {
		t.Fatalf("want one warning, got %+v", rules)
	}
	if rules[0].AffectedURL != "https://example.com/index.html" {
		t.Errorf("affected URL should be the index URL, got %q", rules[0].AffectedURL)
	}
	if !strings.Contains(rules[0].Recommendation, `href="/"`) || !strings.Contains(rules[0].Details, "RewriteRule") {
		t.Errorf("recommendation/details should show the fix, got %q / %q", rules[0].Recommendation, rules[0].Details)
	}

	clean := makePageDataWithURL("https://example.com/", `<html></html>`)
	clean.InternalLinks = []crawler.LinkData{{URL: "https://example.com/", AnchorText: "HOME"}}
	if rules := (&links.IndexFileLinkChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{clean}}); rules[0].Result != valueobject.RuleResultPass {
		t.Errorf("want pass, got %s", rules[0].Result)
	}
}
