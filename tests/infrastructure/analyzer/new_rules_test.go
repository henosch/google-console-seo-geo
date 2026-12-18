package analyzer_test

import (
	"net/url"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/geo"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/on_page"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func articlePage(authorJSON string) crawler.PageData {
	return makePageData(`<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@graph":[{"@type":"BlogPosting","headline":"Post","author":` + authorJSON + `}]}
</script></head><body></body></html>`)
}

func TestAuthorEntity_Results(t *testing.T) {
	checker := &geo.AuthorEntityChecker{}
	cases := []struct {
		name   string
		pages  []crawler.PageData
		result valueobject.RuleResult
	}{
		{"no articles", []crawler.PageData{makePageData("<html><body></body></html>")}, valueobject.RuleResultSkipped},
		{"string author", []crawler.PageData{articlePage(`"Jane"`)}, valueobject.RuleResultWarning},
		{"named, no profile", []crawler.PageData{articlePage(`{"@type":"Person","name":"Jane"}`)}, valueobject.RuleResultWarning},
		{"with sameAs", []crawler.PageData{articlePage(`{"@type":"Person","name":"Jane","sameAs":["https://www.linkedin.com/in/jane"]}`)}, valueobject.RuleResultPass},
		{"@id reference", []crawler.PageData{articlePage(`{"@id":"https://example.com/#jane"}`)}, valueobject.RuleResultPass},
	}
	for _, testCase := range cases {
		rules := checker.Check(crawler.CrawlResult{Pages: testCase.pages})
		rule := findRule(rules, "geo_schema_author_entity")
		if rule == nil || rule.Result != testCase.result {
			t.Errorf("%s: want %s, got %+v", testCase.name, testCase.result, rule)
		}
	}
}

func TestAICrawlerAccess_NewBots(t *testing.T) {
	rules := (&geo.AICrawlerAccessChecker{}).Check(crawler.CrawlResult{RobotsTxt: "User-agent: bingbot\nDisallow: /\n"})
	if rule := findRule(rules, "geo_crawler_bingbot"); rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Errorf("expected bingbot blocked to fail, got %+v", rule)
	}
	if rule := findRule(rules, "geo_crawler_chatgpt-user"); rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Errorf("expected chatgpt-user allowed, got %+v", rule)
	}
	if rule := findRule(rules, "geo_crawler_google-extended"); rule == nil || rule.Severity != valueobject.SeverityMedium {
		t.Errorf("google-extended should be medium severity, got %+v", rule)
	}
}

func mustParseURL(raw string) *url.URL {
	parsed, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return parsed
}

func imagePage(images string) crawler.PageData {
	page := makePageData("<html><body>" + images + "</body></html>")
	crawler.ExtractImages(page.Document, mustParseURL("https://example.com/"), &page)
	return page
}

func TestImages_LCPLazyAndFetchPriority(t *testing.T) {
	checker := &on_page.ImageChecker{}

	rules := checker.Check(imagePage(`<img src="/hero.webp" loading="lazy" alt="Hero" width="1" height="1"><img src="/b.webp" loading="lazy" alt="B" width="1" height="1">`))
	if rule := findRule(rules, "images_lcp_not_lazy"); rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Errorf("lazy first image should warn, got %+v", rule)
	}

	rules = checker.Check(imagePage(`<img src="/hero.webp" alt="Hero" width="1" height="1"><img src="/b.webp" loading="lazy" alt="B" width="1" height="1">`))
	if rule := findRule(rules, "images_lcp_not_lazy"); rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Errorf("eager first image should pass, got %+v", rule)
	}
	if rule := findRule(rules, "images_lazy_loading"); rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Errorf("first image must be exempt from the lazy-loading rule, got %+v", rule)
	}

	rules = checker.Check(imagePage(`<img src="/1.webp" fetchpriority="high" alt="a" width="1" height="1"><img src="/2.webp" fetchpriority="high" alt="b" width="1" height="1"><img src="/3.webp" fetchpriority="high" alt="c" width="1" height="1">`))
	if rule := findRule(rules, "images_fetchpriority"); rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Errorf("three high-priority images should warn, got %+v", rule)
	}
}

func TestWorkProgress_ClampsAndResyncs(t *testing.T) {
	progress := crawler.NewWorkProgress()
	progress.SetTotal(10)
	progress.Done(4)
	progress.AtLeast(7)
	progress.AtLeast(5) // never goes backwards
	if done, total := progress.Snapshot(); done != 7 || total != 10 {
		t.Fatalf("want 7/10, got %d/%d", done, total)
	}
	progress.Done(50)
	if done, _ := progress.Snapshot(); done != 10 {
		t.Fatalf("done must not exceed total, got %d", done)
	}
	var nilProgress *crawler.WorkProgress
	nilProgress.Done(1) // must not panic
}

// Every rule key a checker can emit must be in the manifest, otherwise it is
// missing from rule selection, presets and the docs.
func TestManifestCoversEmittedRules(t *testing.T) {
	manifest := map[string]bool{}
	for _, definition := range analyzer.AllRuleDefinitions() {
		manifest[definition.Key] = true
	}

	page := imagePage(`<img src="/hero.webp" loading="lazy" alt="Hero"><img src="/b.webp" fetchpriority="high" alt="">`)
	page.URL = "http://127.0.0.1:1/" // refused at once: no real network traffic
	page.HTML += adSensePage
	progress := crawler.NewWorkProgress()
	result := crawler.CrawlResult{
		Pages:          []crawler.PageData{page, articlePage(`"x"`)},
		BaseURL:        "http://127.0.0.1:1",
		RobotsTxt:      "User-agent: *\nDisallow:\n",
		AdsTxt:         "google.com, pub-1, DIRECT",
		URLStatusCache: crawler.NewURLStatusCache(),
		Progress:       progress,
	}

	siteAnalyzer := analyzer.NewSiteAnalyzer()
	emitted := append(siteAnalyzer.AnalyzePage(page), siteAnalyzer.AnalyzeSite(result)...)
	for _, rule := range emitted {
		if !manifest[rule.Key] {
			t.Errorf("rule %q (category %s) is emitted but missing from rule_manifest.go", rule.Key, rule.Category)
		}
	}
	if done, total := progress.Snapshot(); total == 0 || done != total {
		t.Errorf("analysis progress should end complete, got %d/%d", done, total)
	}
}
