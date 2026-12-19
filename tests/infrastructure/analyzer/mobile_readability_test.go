package analyzer_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/mobile"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func TestMobileZoom(t *testing.T) {
	cases := map[string]valueobject.RuleResult{
		"width=device-width, initial-scale=1":                    valueobject.RuleResultPass,
		"width=device-width, initial-scale=1, user-scalable=no":  valueobject.RuleResultWarning,
		"width=device-width, initial-scale=1, maximum-scale=1.0": valueobject.RuleResultWarning,
		"width=device-width, initial-scale=1, maximum-scale=5":   valueobject.RuleResultPass,
	}
	for viewport, want := range cases {
		page := makePageData(`<html><head><meta name="viewport" content="` + viewport + `"></head></html>`)
		expectResult(t, (&mobile.MobileChecker{}).Check(page), "mobile_zoom_allowed", want)
	}
}

func TestMobileFontSize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/small.css":
			writer.Write([]byte(`@media print { body { font-size: 9pt } } .nav, p.note { font-size: 10px; } h1 { font-size: 8px }`))
		case "/ok.css":
			writer.Write([]byte(`body { font-size: 16px } small { font-size: 10px }`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	page := func(css string) crawler.PageData {
		p := makePageDataWithURL(server.URL+"/", `<html><head><link rel="stylesheet" href="`+css+`"></head></html>`)
		crawler.ExtractResources(p.Document, mustParseURL(server.URL+"/"), &p)
		return p
	}
	rules := (&mobile.FontSizeChecker{}).Check(crawler.CrawlResult{BaseURL: server.URL, Pages: []crawler.PageData{page("/small.css")}})
	expectResult(t, rules, "mobile_font_size", valueobject.RuleResultWarning)

	rules = (&mobile.FontSizeChecker{}).Check(crawler.CrawlResult{BaseURL: server.URL, Pages: []crawler.PageData{page("/ok.css")}})
	expectResult(t, rules, "mobile_font_size", valueobject.RuleResultPass)

	inline := makePageData(`<html><head><style>body{font-size:11px}</style></head></html>`)
	rules = (&mobile.FontSizeChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{inline}})
	expectResult(t, rules, "mobile_font_size", valueobject.RuleResultWarning)
}
