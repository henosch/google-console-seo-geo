package analyzer_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/bing"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/performance"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/structured_data"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/technical"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/pagespeed"
)

func longText() string { return strings.Repeat("word ", 120) }

func TestSnippetControls(t *testing.T) {
	cases := map[string]valueobject.RuleResult{
		`<meta name="robots" content="index, nosnippet">`: valueobject.RuleResultFail,
		`<meta name="googlebot" content="max-snippet:0">`: valueobject.RuleResultFail,
		`<meta name="robots" content="max-snippet:20">`:   valueobject.RuleResultWarning,
		`<meta name="robots" content="max-snippet:-1">`:   valueobject.RuleResultPass,
		`<meta name="bingbot" content="nosnippet">`:       valueobject.RuleResultPass,
	}
	for head, want := range cases {
		page := makePageData("<html><head>" + head + "</head><body><p>" + longText() + "</p></body></html>")
		page.StatusCode = 200
		page.BodyText = longText()
		rules := (&technical.SnippetControlsChecker{}).Check(page)
		if rules[0].Result != want {
			t.Errorf("%s: want %s, got %s (%s)", head, want, rules[0].Result, rules[0].Message)
		}
	}

	page := makePageData(`<html><body><div data-nosnippet><p>` + longText() + `</p></div></body></html>`)
	page.StatusCode, page.BodyText = 200, longText()
	if rules := (&technical.SnippetControlsChecker{}).Check(page); rules[0].Result != valueobject.RuleResultWarning {
		t.Errorf("data-nosnippet around the main content should warn, got %s", rules[0].Result)
	}

	page = makePageData(`<html><body></body></html>`)
	page.StatusCode, page.Headers = 200, http.Header{"X-Robots-Tag": {"googlebot: nosnippet"}}
	if rules := (&technical.SnippetControlsChecker{}).Check(page); rules[0].Result != valueobject.RuleResultFail {
		t.Errorf("X-Robots-Tag googlebot: nosnippet should fail, got %s", rules[0].Result)
	}
}

func TestJSContent(t *testing.T) {
	spa := makePageData(`<html><body><div id="root"></div><noscript>Please enable JavaScript</noscript><script src="/app.js"></script></body></html>`)
	spa.StatusCode = 200
	crawler.ExtractResources(spa.Document, mustParseURL("https://example.com/"), &spa)
	if rules := (&technical.JSContentChecker{}).Check(spa); rules[0].Result != valueobject.RuleResultWarning {
		t.Errorf("empty app shell should warn, got %s", rules[0].Result)
	}
	ssr := makePageData(`<html><body><div id="root"><p>` + longText() + `</p></div></body></html>`)
	ssr.StatusCode, ssr.BodyText = 200, longText()
	if rules := (&technical.JSContentChecker{}).Check(ssr); rules[0].Result != valueobject.RuleResultPass {
		t.Errorf("server-rendered page should pass, got %s", rules[0].Result)
	}
}

func TestSoft404(t *testing.T) {
	soft := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte("home"))
	}))
	defer soft.Close()
	rules := (&technical.Soft404Checker{}).Check(crawler.CrawlResult{BaseURL: soft.URL})
	if rules[0].Result != valueobject.RuleResultFail {
		t.Errorf("200 for a missing URL should fail, got %s", rules[0].Result)
	}

	proper := httptest.NewServer(http.NotFoundHandler())
	defer proper.Close()
	errorPage := makePageDataWithURL(proper.URL+"/old", `<html><head><title>Seite nicht gefunden</title></head><body><h1>404</h1></body></html>`)
	errorPage.StatusCode = 200
	rules = (&technical.Soft404Checker{}).Check(crawler.CrawlResult{BaseURL: proper.URL, Pages: []crawler.PageData{errorPage}})
	if rules[0].Result != valueobject.RuleResultFail || !strings.Contains(rules[0].Details, "/old") {
		t.Errorf("error page with 200 should fail, got %s %q", rules[0].Result, rules[0].Details)
	}
	rules = (&technical.Soft404Checker{}).Check(crawler.CrawlResult{BaseURL: proper.URL})
	if rules[0].Result != valueobject.RuleResultPass {
		t.Errorf("proper 404 should pass, got %s", rules[0].Result)
	}
}

func TestRichResults(t *testing.T) {
	check := func(jsonld string) valueobject.AuditRule {
		page := makePageData(`<html><head><script type="application/ld+json">` + jsonld + `</script></head></html>`)
		return (&structured_data.RichResultsChecker{}).Check(page)[0]
	}
	if rule := check(`{"@context":"https://schema.org","@type":"Product","name":"Desk"}`); rule.Result != valueobject.RuleResultFail {
		t.Errorf("product without offers/review/rating should fail, got %s", rule.Result)
	}
	if rule := check(`{"@type":"Product","name":"Desk","offers":{"price":"1"}}`); rule.Result != valueobject.RuleResultPass {
		t.Errorf("complete product should pass, got %s", rule.Result)
	}
	if rule := check(`{"@graph":[{"@type":"BlogPosting","headline":"Hi"}]}`); rule.Result != valueobject.RuleResultWarning {
		t.Errorf("article missing recommended properties should warn, got %s", rule.Result)
	}
	if rule := check(`{"@type":"Restaurant","name":"Luigi"}`); rule.Result != valueobject.RuleResultFail {
		t.Errorf("local business without address should fail, got %s", rule.Result)
	}
	if rule := check(`{"@type":"Organization","name":"X"}`); rule.Result != valueobject.RuleResultSkipped {
		t.Errorf("types without requirements are skipped, got %s", rule.Result)
	}
}

func TestSiteIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/icon-96.png" {
			writer.Write([]byte("png"))
			return
		}
		http.NotFound(writer, request)
	}))
	defer server.Close()

	good := makePageDataWithURL(server.URL+"/", `<html><head><link rel="icon" href="/icon-96.png" sizes="96x96">
<script type="application/ld+json">{"@type":"WebSite","name":"Example","url":"/"}</script></head></html>`)
	rules := (&structured_data.SiteIdentityChecker{}).Check(crawler.CrawlResult{BaseURL: server.URL, Pages: []crawler.PageData{good}})
	expectResult(t, rules, "site_name_schema", valueobject.RuleResultPass)
	expectResult(t, rules, "favicon", valueobject.RuleResultPass)

	bad := makePageDataWithURL(server.URL+"/", `<html><head><link rel="icon" href="/missing.png"></head></html>`)
	rules = (&structured_data.SiteIdentityChecker{}).Check(crawler.CrawlResult{BaseURL: server.URL, Pages: []crawler.PageData{bad}})
	expectResult(t, rules, "site_name_schema", valueobject.RuleResultWarning)
	expectResult(t, rules, "favicon", valueobject.RuleResultFail)
}

func TestBingChecker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/BingSiteAuth.xml" {
			writer.Write([]byte("<users><user>X</user></users>"))
			return
		}
		http.NotFound(writer, request)
	}))
	defer server.Close()

	page := makePageDataWithURL(server.URL+"/", `<html><head><meta name="bingbot" content="noarchive"></head></html>`)
	result := crawler.CrawlResult{
		BaseURL:    server.URL,
		RobotsTxt:  "User-agent: *\nDisallow:\nSitemap: " + server.URL + "/sitemap.xml",
		SitemapXML: `<urlset><url><loc>a</loc><lastmod>2026-01-01</lastmod></url><url><loc>b</loc></url></urlset>`,
		Pages:      []crawler.PageData{page},
	}
	rules := (&bing.BingChecker{}).Check(result)
	expectResult(t, rules, "bing_sitemap_in_robots", valueobject.RuleResultPass)
	expectResult(t, rules, "bing_sitemap_lastmod", valueobject.RuleResultWarning)
	expectResult(t, rules, "bing_copilot_snippet", valueobject.RuleResultWarning)
	expectResult(t, rules, "bing_webmaster_verification", valueobject.RuleResultPass)
	for _, rule := range rules {
		if valueobject.BasisOf(rule.Key, rule.Category) != valueobject.RuleBasisBing {
			t.Errorf("%s should have the Bing basis", rule.Key)
		}
	}
}

func TestCoreWebVitalsChecker(t *testing.T) {
	if rules := (&performance.CoreWebVitalsChecker{}).Check(crawler.CrawlResult{BaseURL: "https://example.com"}); rules[0].Result != valueobject.RuleResultSkipped {
		t.Errorf("without PageSpeed the rules are skipped, got %s", rules[0].Result)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(`{"loadingExperience":{"metrics":{
		 "LARGEST_CONTENTFUL_PAINT_MS":{"percentile":2100},"INTERACTION_TO_NEXT_PAINT":{"percentile":350},
		 "CUMULATIVE_LAYOUT_SHIFT_SCORE":{"percentile":30}}},
		 "lighthouseResult":{"audits":{"target-size":{"score":0,"details":{"items":[{"node":{"snippet":"<a href=\"/x\">x</a>"}}]}}}}}`))
	}))
	defer server.Close()
	rules := (&performance.CoreWebVitalsChecker{}).Check(crawler.CrawlResult{BaseURL: "https://example.com", PageSpeed: pagespeed.NewClient("k", server.URL)})
	expectResult(t, rules, "cwv_lcp", valueobject.RuleResultPass)
	expectResult(t, rules, "cwv_inp", valueobject.RuleResultWarning)
	expectResult(t, rules, "cwv_cls", valueobject.RuleResultFail)
	expectResult(t, rules, "mobile_tap_targets", valueobject.RuleResultWarning)
}
