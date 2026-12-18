package analyzer_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/ads"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

const adSensePage = `<html><head>
<script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-1234567890123456" crossorigin="anonymous"></script>
</head><body><p>Article</p></body></html>`

func adsResult(adsTxt string, robotsTxt string, pages ...crawler.PageData) crawler.CrawlResult {
	return crawler.CrawlResult{Pages: pages, AdsTxt: adsTxt, RobotsTxt: robotsTxt}
}

func expectResult(t *testing.T, rules []valueobject.AuditRule, key string, want valueobject.RuleResult) {
	t.Helper()
	rule := findRule(rules, key)
	if rule == nil {
		t.Fatalf("rule %s not emitted", key)
	}
	if rule.Result != want {
		t.Errorf("%s: want %s, got %s (%s)", key, want, rule.Result, rule.Message)
	}
}

func TestAdsChecker_NoAdsSkipsEverything(t *testing.T) {
	rules := (&ads.AdsChecker{}).Check(adsResult("", "", makePageData("<html><body>Hi</body></html>")))
	for _, key := range []string{"ads_txt_exists", "ads_txt_valid", "ads_txt_publisher_match", "ads_consent_cmp", "ads_crawler_access", "ads_privacy_policy"} {
		expectResult(t, rules, key, valueobject.RuleResultSkipped)
	}
}

func TestAdsChecker_AdSenseWithoutAdsTxt(t *testing.T) {
	rules := (&ads.AdsChecker{}).Check(adsResult("", "", makePageData(adSensePage)))
	expectResult(t, rules, "ads_txt_exists", valueobject.RuleResultFail)
	expectResult(t, rules, "ads_txt_publisher_match", valueobject.RuleResultFail)
	expectResult(t, rules, "ads_consent_cmp", valueobject.RuleResultWarning)
	expectResult(t, rules, "ads_crawler_access", valueobject.RuleResultPass)
}

func TestAdsChecker_MatchingAdsTxtAndCMP(t *testing.T) {
	adsTxt := "# ads.txt\ncontact=ads@example.com\ngoogle.com, pub-1234567890123456, DIRECT, f08c47fec0942fa0\n"
	page := makePageData(adSensePage + `<script src="https://fundingchoicesmessages.google.com/i/pub-1234567890123456?ers=1"></script>`)
	rules := (&ads.AdsChecker{}).Check(adsResult(adsTxt, "", page))
	expectResult(t, rules, "ads_txt_exists", valueobject.RuleResultPass)
	expectResult(t, rules, "ads_txt_valid", valueobject.RuleResultPass)
	expectResult(t, rules, "ads_txt_publisher_match", valueobject.RuleResultPass)
	expectResult(t, rules, "ads_consent_cmp", valueobject.RuleResultPass)
}

func TestAdsChecker_WrongPublisherAndMalformedLine(t *testing.T) {
	adsTxt := "google.com, pub-9999999999999999, DIRECT, f08c47fec0942fa0\ngoogle.com pub-1234567890123456 DIRECT\n"
	rules := (&ads.AdsChecker{}).Check(adsResult(adsTxt, "", makePageData(adSensePage)))
	expectResult(t, rules, "ads_txt_valid", valueobject.RuleResultFail)
	expectResult(t, rules, "ads_txt_publisher_match", valueobject.RuleResultFail)
}

func TestAdsChecker_HTMLSoft404IsNotAnAdsTxt(t *testing.T) {
	rules := (&ads.AdsChecker{}).Check(adsResult("<!DOCTYPE html><html><body>Not found</body></html>", "", makePageData(adSensePage)))
	expectResult(t, rules, "ads_txt_exists", valueobject.RuleResultFail)
}

func TestAdsChecker_MediapartnersBlocked(t *testing.T) {
	robots := "User-agent: *\nDisallow:\n\nUser-agent: Mediapartners-Google\nDisallow: /\n"
	rules := (&ads.AdsChecker{}).Check(adsResult("", robots, makePageData(adSensePage)))
	expectResult(t, rules, "ads_crawler_access", valueobject.RuleResultFail)

	// The global group does not apply to the AdSense crawler.
	rules = (&ads.AdsChecker{}).Check(adsResult("", "User-agent: *\nDisallow: /\n", makePageData(adSensePage)))
	expectResult(t, rules, "ads_crawler_access", valueobject.RuleResultPass)
}

func TestAdsChecker_PrivacyPolicyContent(t *testing.T) {
	privacy := makePageDataWithURL("https://example.com/datenschutz/",
		"<html><body>Wir verwenden Cookies. Google AdSense nutzt Cookies für Werbung.</body></html>")
	rules := (&ads.AdsChecker{}).Check(adsResult("", "", makePageData(adSensePage), privacy))
	expectResult(t, rules, "ads_privacy_policy", valueobject.RuleResultPass)

	plain := makePageDataWithURL("https://example.com/privacy", "<html><body>We respect your data.</body></html>")
	rules = (&ads.AdsChecker{}).Check(adsResult("", "", makePageData(adSensePage), plain))
	expectResult(t, rules, "ads_privacy_policy", valueobject.RuleResultWarning)
}
