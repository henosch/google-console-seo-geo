package analyzer_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/structured_data"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/technical"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func TestSitemapChecker_NoindexURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()

	sitemap := `<urlset><url><loc>` + server.URL + `/a</loc></url><url><loc>` + server.URL + `/b</loc></url></urlset>`
	indexable := makePageDataWithURL(server.URL+"/a", `<html><head></head></html>`)
	hidden := makePageDataWithURL(server.URL+"/b", `<html><head><meta name="robots" content="noindex, follow"></head></html>`)

	result := crawler.CrawlResult{BaseURL: server.URL, SitemapXML: sitemap, Pages: []crawler.PageData{indexable, hidden}}
	expectResult(t, (&technical.SitemapChecker{}).Check(result), "sitemap_noindex_urls", valueobject.RuleResultFail)

	result.Pages = []crawler.PageData{indexable}
	expectResult(t, (&technical.SitemapChecker{}).Check(result), "sitemap_noindex_urls", valueobject.RuleResultPass)
}

// Tracking and ad snippets shown as code examples are not live tracking.
func TestCodeSamplesAreNotTracking(t *testing.T) {
	html := `<html><body><pre><code>&lt;script async src="https://www.googletagmanager.com/gtag/js?id=UA-1234567-1"&gt;&lt;/script&gt;
&lt;script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-1234567890123456"&gt;</code></pre></body></html>`
	if got := crawler.WithoutCodeSamples(html); strings.Contains(got, "UA-1234567-1") || strings.Contains(got, "adsbygoogle") {
		t.Fatalf("code sample not removed: %s", got)
	}
	live := `<script async src="https://www.googletagmanager.com/gtag/js?id=G-ABC"></script>`
	if got := crawler.WithoutCodeSamples(live); got != live {
		t.Errorf("live tag must be kept, got %s", got)
	}
}

// A nested Organization (publisher) next to an Organization block is not a duplicate item.
func TestJsonLdDuplicateTypes_TopLevelOnly(t *testing.T) {
	nested := makePageData(`<html><head>
<script type="application/ld+json">{"@type":"WebSite","publisher":{"@type":"Organization","name":"A"}}</script>
<script type="application/ld+json">{"@type":"Organization","name":"A"}</script></head></html>`)
	expectResult(t, (&structured_data.JsonLdChecker{}).Check(nested), "jsonld_duplicate_types", valueobject.RuleResultPass)

	twice := makePageData(`<html><head>
<script type="application/ld+json">{"@type":"Organization","name":"A"}</script>
<script type="application/ld+json">{"@graph":[{"@type":"Organization","name":"A"}]}</script></head></html>`)
	expectResult(t, (&structured_data.JsonLdChecker{}).Check(twice), "jsonld_duplicate_types", valueobject.RuleResultFail)
}
