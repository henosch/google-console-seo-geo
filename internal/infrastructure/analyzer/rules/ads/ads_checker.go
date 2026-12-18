// Package ads checks ad monetization readiness, mainly for Google AdSense:
// ads.txt (IAB Tech Lab spec), the publisher ID in ads.txt, a consent management
// platform (required by Google for the EEA, UK and Switzerland since January 2024),
// access for the AdSense crawler and a privacy policy that covers ad cookies.
package ads

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// googleSellerCertID is the TAG certification ID Google publishes for ads.txt.
const googleSellerCertID = "f08c47fec0942fa0"

var publisherIDPattern = regexp.MustCompile(`ca-pub-(\d{10,20})`)

// Script/markup signatures of Google ad products.
var adCodeSignatures = []string{
	"pagead2.googlesyndication.com",
	"adsbygoogle",
	"securepubads.g.doubleclick.net",
	"googletag.pubads",
}

// Signatures of consent management platforms (TCF API stub or well-known CMP scripts).
var cmpSignatures = map[string]string{
	"__tcfapi":                          "IAB TCF API",
	"fundingchoicesmessages.google.com": "Google Privacy & messaging",
	"cookiebot":                         "Cookiebot",
	"cookielaw.org":                     "OneTrust",
	"onetrust":                          "OneTrust",
	"usercentrics":                      "Usercentrics",
	"didomi":                            "Didomi",
	"quantcast.mgr.consensu.org":        "Quantcast Choice",
	"cmp.quantcast.com":                 "Quantcast Choice",
	"consentmanager.net":                "consentmanager",
	"sourcepoint":                       "Sourcepoint",
	"privacy-mgmt.com":                  "Sourcepoint",
	"iubenda":                           "iubenda",
	"borlabs":                           "Borlabs Cookie",
	"complianz":                         "Complianz",
	"cookieyes":                         "CookieYes",
	"cookie-script.com":                 "Cookie Script",
	"termly.io":                         "Termly",
	"axeptio":                           "Axeptio",
	"sibboventures":                     "Sibbo",
	"cmp.inmobi.com":                    "InMobi Choice",
}

var privacyPathPattern = regexp.MustCompile(`(?i)(privacy|datenschutz|privacidad|confidentialite|privacybeleid|gdpr|dsgvo)`)

type AdsChecker struct{}

type adsTxtRecord struct {
	domain       string
	accountID    string
	relationship string
	certID       string
}

func (c *AdsChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	usesAds, publisherIDs, adPages := detectAdCode(result)
	adsTxt := normalizeAdsTxt(result.AdsTxt)
	records, invalidLines := parseAdsTxt(adsTxt)

	// Ads count towards the overall score only if the site monetizes with ads:
	// without ad code and without ads.txt every rule is skipped.
	rules = append(rules, checkAdsTxtExists(usesAds, adsTxt))
	rules = append(rules, checkAdsTxtValid(adsTxt, records, invalidLines))
	rules = append(rules, checkPublisherMatch(usesAds, adsTxt, records, publisherIDs))
	rules = append(rules, checkConsentPlatform(usesAds, result, adPages))
	rules = append(rules, checkAdSenseCrawler(usesAds, result.RobotsTxt))
	rules = append(rules, checkPrivacyPolicy(usesAds, result))

	return rules
}

// detectAdCode reports whether pages embed Google ad code, which AdSense
// publisher IDs they use and on which pages ad code was found.
func detectAdCode(result crawler.CrawlResult) (bool, []string, []crawler.PageData) {
	ids := map[string]bool{}
	var adPages []crawler.PageData
	for _, page := range result.Pages {
		html := strings.ToLower(page.HTML)
		found := false
		for _, signature := range adCodeSignatures {
			if strings.Contains(html, signature) {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		adPages = append(adPages, page)
		for _, match := range publisherIDPattern.FindAllStringSubmatch(page.HTML, -1) {
			ids["pub-"+match[1]] = true
		}
	}
	sorted := make([]string, 0, len(ids))
	for id := range ids {
		sorted = append(sorted, id)
	}
	sort.Strings(sorted)
	return len(adPages) > 0, sorted, adPages
}

// normalizeAdsTxt drops responses that are not a text file, e.g. an HTML
// error page served with status 200 for /ads.txt (soft 404).
func normalizeAdsTxt(body string) string {
	trimmed := strings.TrimSpace(body)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "<!doctype") || strings.HasPrefix(lower, "<html") || strings.Contains(lower, "<body") {
		return ""
	}
	return trimmed
}

// parseAdsTxt parses records per the IAB Tech Lab ads.txt spec:
// <domain>, <account id>, <DIRECT|RESELLER>[, <certification authority id>].
// Comments (#) and variable lines (contact=, subdomain=, ownerdomain=, ...) are allowed.
func parseAdsTxt(content string) ([]adsTxtRecord, []string) {
	var records []adsTxtRecord
	var invalid []string
	for number, rawLine := range strings.Split(content, "\n") {
		line := rawLine
		if index := strings.Index(line, "#"); index >= 0 {
			line = line[:index]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.Contains(line, ",") && strings.Contains(line, "=") {
			continue // variable declaration
		}
		fields := strings.Split(line, ",")
		for index := range fields {
			fields[index] = strings.TrimSpace(fields[index])
		}
		relationship := ""
		if len(fields) >= 3 {
			relationship = strings.ToUpper(fields[2])
		}
		if (len(fields) != 3 && len(fields) != 4) || fields[0] == "" || fields[1] == "" ||
			!strings.Contains(fields[0], ".") || (relationship != "DIRECT" && relationship != "RESELLER") {
			invalid = append(invalid, fmt.Sprintf("line %d: %s", number+1, strings.TrimSpace(rawLine)))
			continue
		}
		record := adsTxtRecord{domain: strings.ToLower(fields[0]), accountID: strings.ToLower(fields[1]), relationship: relationship}
		if len(fields) == 4 {
			record.certID = strings.ToLower(fields[3])
		}
		records = append(records, record)
	}
	return records, invalid
}

func checkAdsTxtExists(usesAds bool, adsTxt string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_txt_exists", valueobject.CategoryAds, valueobject.SeverityHigh)
	switch {
	case adsTxt != "":
		rule.Pass("ads.txt is published at the domain root")
	case usesAds:
		rule.Fail(
			"Ad code found, but /ads.txt is missing",
			"Publish an ads.txt file at the root of your domain (https://example.com/ads.txt) listing every seller authorized to sell your inventory. Buyers may stop bidding on unauthorized inventory.",
		)
	default:
		rule.Skip("No ad code detected and no ads.txt published")
	}
	return rule
}

func checkAdsTxtValid(adsTxt string, records []adsTxtRecord, invalidLines []string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_txt_valid", valueobject.CategoryAds, valueobject.SeverityMedium)
	switch {
	case adsTxt == "":
		rule.Skip("No ads.txt to validate")
	case len(invalidLines) > 0:
		rule.Fail(
			fmt.Sprintf("%d malformed line(s) in ads.txt", len(invalidLines)),
			"Each record must be '<ad system domain>, <publisher account ID>, DIRECT|RESELLER[, <certification ID>]'. Check for typos, missing commas and stray characters.",
		)
		rule.WithDetails(strings.Join(limit(invalidLines, 20), "\n"))
	case len(records) == 0:
		rule.Warn(
			"ads.txt contains no seller records",
			"Add at least one record, e.g. 'google.com, pub-0000000000000000, DIRECT, f08c47fec0942fa0' for AdSense.",
		)
	default:
		rule.Pass(fmt.Sprintf("ads.txt is well-formed (%d records)", len(records)))
	}
	return rule
}

func checkPublisherMatch(usesAds bool, adsTxt string, records []adsTxtRecord, publisherIDs []string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_txt_publisher_match", valueobject.CategoryAds, valueobject.SeverityHigh)
	if len(publisherIDs) == 0 {
		if usesAds {
			rule.Skip("Ad code found, but no AdSense publisher ID (ca-pub-…) in the page source")
		} else {
			rule.Skip("No AdSense publisher ID found on the site")
		}
		return rule
	}
	if adsTxt == "" {
		rule.Fail(
			"AdSense publisher ID(s) in use but no ads.txt to authorize them",
			"Add 'google.com, "+publisherIDs[0]+", DIRECT, "+googleSellerCertID+"' to /ads.txt.",
		)
		return rule
	}

	var missing []string
	for _, publisherID := range publisherIDs {
		authorized := false
		for _, record := range records {
			if record.domain == "google.com" && record.accountID == publisherID && record.relationship == "DIRECT" {
				authorized = true
				break
			}
		}
		if !authorized {
			missing = append(missing, publisherID)
		}
	}
	if len(missing) > 0 {
		lines := make([]string, len(missing))
		for index, publisherID := range missing {
			lines[index] = "google.com, " + publisherID + ", DIRECT, " + googleSellerCertID
		}
		rule.Fail(
			fmt.Sprintf("%d AdSense publisher ID(s) used on the site are not authorized in ads.txt", len(missing)),
			"Add the missing line(s) to /ads.txt exactly as AdSense shows them under Sites > ads.txt.",
		)
		rule.WithDetails(strings.Join(lines, "\n"))
		return rule
	}
	rule.Pass(fmt.Sprintf("ads.txt authorizes the AdSense publisher ID(s) in use: %s", strings.Join(publisherIDs, ", ")))
	return rule
}

func checkConsentPlatform(usesAds bool, result crawler.CrawlResult, adPages []crawler.PageData) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_consent_cmp", valueobject.CategoryAds, valueobject.SeverityHigh)
	if !usesAds {
		rule.Skip("No ad code detected — no ad consent banner required for ads")
		return rule
	}
	var names []string
	for _, page := range append(adPages, result.Pages...) {
		if names = DetectConsentPlatforms(page.HTML); len(names) > 0 {
			break
		}
	}
	if len(names) == 0 {
		rule.Warn(
			"Ad code found, but no consent management platform (CMP) detected",
			"Google requires a Google-certified CMP integrated with the IAB TCF for ads shown to users in the EEA, the UK and Switzerland; without it only limited/non-personalized ads may serve. Use AdSense's Privacy & messaging or another certified CMP. (A CMP loaded only dynamically may not be visible to this check.)",
		)
		return rule
	}
	rule.Pass("Consent management platform detected: " + strings.Join(names, ", "))
	return rule
}

// checkAdSenseCrawler verifies robots.txt does not shut out Mediapartners-Google,
// the crawler AdSense uses to understand page content for ad targeting.
func checkAdSenseCrawler(usesAds bool, robotsTxt string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_crawler_access", valueobject.CategoryAds, valueobject.SeverityMedium)
	if !usesAds {
		rule.Skip("No ad code detected")
		return rule
	}
	disallowed := disallowsForAgent(robotsTxt, "mediapartners-google")
	switch {
	case containsRootDisallow(disallowed):
		rule.Fail(
			"robots.txt blocks Mediapartners-Google (the AdSense crawler) from the whole site",
			"Remove 'Disallow: /' from the 'User-agent: Mediapartners-Google' group. Without access AdSense cannot match ads to your content, which lowers fill rate and revenue.",
		)
	case len(disallowed) > 0:
		rule.Warn(
			"robots.txt blocks Mediapartners-Google from some paths",
			"Make sure no pages that show ads are disallowed for 'User-agent: Mediapartners-Google'.",
		)
		rule.WithDetails(strings.Join(disallowed, "\n"))
	default:
		rule.Pass("The AdSense crawler (Mediapartners-Google) is not blocked")
	}
	return rule
}

func checkPrivacyPolicy(usesAds bool, result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("ads_privacy_policy", valueobject.CategoryAds, valueobject.SeverityMedium)
	if !usesAds {
		rule.Skip("No ad code detected")
		return rule
	}
	var privacyPage *crawler.PageData
	for index := range result.Pages {
		parsed, err := url.Parse(result.Pages[index].URL)
		if err == nil && privacyPathPattern.MatchString(parsed.Path) {
			privacyPage = &result.Pages[index]
			break
		}
	}
	if privacyPage == nil {
		rule.Warn(
			"No privacy policy page found among the crawled pages",
			"AdSense publishers must have a privacy policy that discloses the use of cookies by Google and third-party vendors for ads. Link it from every page (e.g. footer).",
		)
		return rule
	}
	text := strings.ToLower(privacyPage.BodyText)
	mentionsCookies := strings.Contains(text, "cookie")
	mentionsAds := false
	for _, term := range []string{"adsense", "google", "advertis", "werbung", "anzeigen", "publicidad", "publicité"} {
		if strings.Contains(text, term) {
			mentionsAds = true
			break
		}
	}
	rule.AffectedURL = privacyPage.URL
	if mentionsCookies && mentionsAds {
		rule.Pass("Privacy policy mentions cookies and advertising/Google")
		return rule
	}
	rule.Warn(
		"Privacy policy does not clearly cover advertising cookies",
		"State that Google and third-party vendors use cookies to serve ads based on prior visits, and how users can opt out of personalized advertising (Google Ads Settings).",
	)
	return rule
}

// DetectConsentPlatforms returns the names of consent management platforms
// whose signature appears in the page source (sorted, deduplicated).
func DetectConsentPlatforms(html string) []string {
	lower := strings.ToLower(html)
	found := map[string]bool{}
	for signature, name := range cmpSignatures {
		if strings.Contains(lower, signature) {
			found[name] = true
		}
	}
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// disallowsForAgent returns the Disallow paths of groups that name the agent
// explicitly (the AdSense crawler ignores the global '*' group).
func disallowsForAgent(robotsTxt string, agent string) []string {
	var paths []string
	inGroup := false
	previousWasAgent := false
	for _, rawLine := range strings.Split(robotsTxt, "\n") {
		line := rawLine
		if index := strings.Index(line, "#"); index >= 0 {
			line = line[:index]
		}
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "user-agent:"):
			name := strings.TrimSpace(lower[len("user-agent:"):])
			if !previousWasAgent {
				inGroup = false
			}
			if name == agent {
				inGroup = true
			}
			previousWasAgent = true
		case strings.HasPrefix(lower, "disallow:"):
			previousWasAgent = false
			path := strings.TrimSpace(line[len("disallow:"):])
			if inGroup && path != "" {
				paths = append(paths, path)
			}
		case line != "":
			previousWasAgent = false
		}
	}
	return paths
}

func containsRootDisallow(paths []string) bool {
	for _, path := range paths {
		if path == "/" || path == "/*" {
			return true
		}
	}
	return false
}

func limit(items []string, maxItems int) []string {
	if len(items) <= maxItems {
		return items
	}
	return append(items[:maxItems:maxItems], fmt.Sprintf("… and %d more", len(items)-maxItems))
}
