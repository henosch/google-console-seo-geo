package analyzer_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/ads"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/analytics"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

const ga4Snippet = `<script async src="https://www.googletagmanager.com/gtag/js?id=G-ABC123XYZ"></script>
<script>window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments);}
gtag('js', new Date());gtag('config', 'G-ABC123XYZ');</script>`

const consentV2 = `<script>gtag('consent', 'default', {'ad_storage':'denied','analytics_storage':'denied','ad_user_data':'denied','ad_personalization':'denied'});</script>`

func analyticsRules(html string) []valueobject.AuditRule {
	page := makePageData("<html><head>" + html + "</head><body></body></html>")
	crawler.ExtractResources(page.Document, mustParseURL("https://example.com/"), &page)
	return (&analytics.AnalyticsChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{page}})
}

func TestAnalytics_NoTrackingSkipsAll(t *testing.T) {
	for _, rule := range analyticsRules("") {
		if rule.Result != valueobject.RuleResultSkipped {
			t.Errorf("%s should be skipped without tracking, got %s", rule.Key, rule.Result)
		}
	}
}

func TestAnalytics_GA4WithoutConsent(t *testing.T) {
	rules := analyticsRules(ga4Snippet)
	expectResult(t, rules, "analytics_detected", valueobject.RuleResultPass)
	expectResult(t, rules, "analytics_ua_deprecated", valueobject.RuleResultPass)
	expectResult(t, rules, "analytics_consent_mode", valueobject.RuleResultFail)
	expectResult(t, rules, "analytics_consent_banner", valueobject.RuleResultWarning)
	expectResult(t, rules, "analytics_async", valueobject.RuleResultPass)
}

func TestAnalytics_ConsentModeV2AndCMP(t *testing.T) {
	rules := analyticsRules(consentV2 + ga4Snippet + `<script src="https://consent.cookiebot.com/uc.js" async></script>`)
	expectResult(t, rules, "analytics_consent_mode", valueobject.RuleResultPass)
	expectResult(t, rules, "analytics_consent_banner", valueobject.RuleResultPass)
}

func TestAnalytics_ConsentModeV1Warns(t *testing.T) {
	rules := analyticsRules(`<script>gtag('consent','default',{'ad_storage':'denied','analytics_storage':'denied'});</script>` + ga4Snippet)
	expectResult(t, rules, "analytics_consent_mode", valueobject.RuleResultWarning)
}

func TestAnalytics_GTMOnlyWarns(t *testing.T) {
	rules := analyticsRules(`<script>(function(w,d,s,l,i){j.src='https://www.googletagmanager.com/gtm.js?id='+i;})(window,document,'script','dataLayer','GTM-ABCD123');</script>`)
	expectResult(t, rules, "analytics_consent_mode", valueobject.RuleResultWarning)
}

func TestAnalytics_UniversalDuplicateAndBlocking(t *testing.T) {
	rules := analyticsRules(`<script src="https://www.google-analytics.com/analytics.js"></script>
<script>ga('create', 'UA-1234567-1', 'auto');</script>` + ga4Snippet + `<script>gtag('config', 'G-ABC123XYZ');</script>`)
	expectResult(t, rules, "analytics_ua_deprecated", valueobject.RuleResultFail)
	expectResult(t, rules, "analytics_duplicate_tag", valueobject.RuleResultWarning)
	expectResult(t, rules, "analytics_async", valueobject.RuleResultWarning)
}

func TestAnalytics_CookielessNeedsNoBanner(t *testing.T) {
	rules := analyticsRules(`<script defer data-domain="example.com" src="https://plausible.io/js/script.js"></script>`)
	expectResult(t, rules, "analytics_consent_banner", valueobject.RuleResultPass)
	expectResult(t, rules, "analytics_consent_mode", valueobject.RuleResultSkipped)
}

// Ads and Analytics may only change the overall score when the site uses them.
func TestOverallScore_AdsAndAnalyticsOnlyWhenPresent(t *testing.T) {
	baseRules := []valueobject.AuditRule{}
	pass := valueobject.NewAuditRule("title_exists", valueobject.CategoryOnPage, valueobject.SeverityHigh)
	pass.Pass("ok")
	fail := valueobject.NewAuditRule("canonical_exists", valueobject.CategoryTechnical, valueobject.SeverityHigh)
	fail.Fail("missing", "add")
	baseRules = append(baseRules, pass, fail)

	score := func(rules []valueobject.AuditRule) float64 {
		s := valueobject.NewSeoScore()
		s.Calculate(rules)
		return s.Overall
	}
	base := score(baseRules)

	plainPage := makePageData("<html><body>no ads, no tracking</body></html>")
	absent := append(append([]valueobject.AuditRule{}, baseRules...),
		(&ads.AdsChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{plainPage}})...)
	absent = append(absent, (&analytics.AnalyticsChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{plainPage}})...)
	if got := score(absent); got != base {
		t.Errorf("without ads/tracking the score must not change: base %.2f, got %.2f", base, got)
	}

	present := append(append([]valueobject.AuditRule{}, baseRules...),
		(&ads.AdsChecker{}).Check(crawler.CrawlResult{Pages: []crawler.PageData{makePageData(adSensePage)}})...)
	if got := score(present); got >= base {
		t.Errorf("a site with ads but no ads.txt/CMP should score lower: base %.2f, got %.2f", base, got)
	}
}
