// Package analytics checks the tracking setup of a site: which tools are used,
// deprecated Universal Analytics code, Google consent mode v2, duplicate tags,
// render-blocking tracking scripts and tracking without a consent banner.
// Every rule is skipped when no tracking is detected, so the category only
// counts towards the overall score for sites that actually use tracking.
package analytics

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/ads"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type trackingTool struct {
	name       string
	signatures []string
	cookieless bool // works without cookies/consent (no banner required for it)
}

var trackingTools = []trackingTool{
	{name: "Google Analytics 4", signatures: []string{"googletagmanager.com/gtag/js?id=g-", "'config', 'g-", `"config", "g-`, "'config','g-", `"config","g-`}},
	{name: "Google Tag Manager", signatures: []string{"googletagmanager.com/gtm.js", "googletagmanager.com/ns.html"}},
	{name: "Universal Analytics", signatures: []string{"google-analytics.com/analytics.js", "google-analytics.com/ga.js", "ga('create'", `ga("create"`}},
	{name: "Google Ads conversion tag", signatures: []string{"googletagmanager.com/gtag/js?id=aw-", "'config', 'aw-", `"config", "aw-`}},
	{name: "Matomo", signatures: []string{"matomo.js", "piwik.js", "_paq.push"}},
	{name: "Microsoft Clarity", signatures: []string{"clarity.ms/tag"}},
	{name: "Meta Pixel", signatures: []string{"connect.facebook.net", "fbq('init'", `fbq("init"`}},
	{name: "Hotjar", signatures: []string{"static.hotjar.com"}},
	{name: "LinkedIn Insight", signatures: []string{"snap.licdn.com"}},
	{name: "TikTok Pixel", signatures: []string{"analytics.tiktok.com"}},
	{name: "Plausible", signatures: []string{"plausible.io/js"}, cookieless: true},
	{name: "Fathom", signatures: []string{"cdn.usefathom.com"}, cookieless: true},
	{name: "Simple Analytics", signatures: []string{"simpleanalyticscdn.com"}, cookieless: true},
	{name: "Umami", signatures: []string{"umami.is/script.js", "data-website-id"}, cookieless: true},
}

// Hosts/files of tracking scripts, for the render-blocking check.
var trackingScriptMarkers = []string{
	"googletagmanager.com", "google-analytics.com", "matomo.js", "piwik.js", "clarity.ms",
	"connect.facebook.net", "static.hotjar.com", "snap.licdn.com", "analytics.tiktok.com",
	"plausible.io", "usefathom.com", "simpleanalyticscdn.com",
}

var (
	universalAnalyticsID = regexp.MustCompile(`\bUA-\d{4,10}-\d{1,4}\b`)
	gtagScriptID         = regexp.MustCompile(`googletagmanager\.com/gtag/js\?id=((?:G|AW|DC|GT)-[A-Z0-9]+)`)
	gtagConfigID         = regexp.MustCompile(`gtag\(\s*['"]config['"]\s*,\s*['"]((?:G|AW|DC|GT)-[A-Z0-9]+)['"]`)
	gtmContainerID       = regexp.MustCompile(`\b(GTM-[A-Z0-9]{4,10})\b`)
	consentDefault       = regexp.MustCompile(`(?s)['"]consent['"]\s*,\s*['"]default['"]`)
)

type pageTracking struct {
	page            crawler.PageData
	tools           []string
	googleTag       bool // gtag.js / GA4 / Google Ads
	gtm             bool
	universalIDs    []string
	duplicateIDs    []string
	consentDefault  string // consent default block, if any
	needsConsent    bool   // at least one cookie-based tool
	consentPlatform []string
	blockingScripts []string
}

type AnalyticsChecker struct{}

func (c *AnalyticsChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var tracked []pageTracking
	allTools := map[string]bool{}
	allIDs := map[string]bool{}
	for _, page := range result.Pages {
		info := inspectPage(page)
		if len(info.tools) == 0 {
			continue
		}
		tracked = append(tracked, info)
		for _, tool := range info.tools {
			allTools[tool] = true
		}
		pageHTML := crawler.WithoutCodeSamples(page.HTML)
		for _, id := range append(append(gtagScriptID.FindAllStringSubmatch(pageHTML, -1), gtagConfigID.FindAllStringSubmatch(pageHTML, -1)...), gtmContainerID.FindAllStringSubmatch(pageHTML, -1)...) {
			allIDs[id[1]] = true
		}
	}

	if len(tracked) == 0 {
		return skipAll("No analytics or tracking code detected")
	}

	return []valueobject.AuditRule{
		detectedRule(allTools, allIDs, len(tracked)),
		universalAnalyticsRule(tracked),
		consentModeRule(tracked),
		duplicateTagRule(tracked),
		asyncRule(tracked),
		consentBannerRule(tracked),
	}
}

func inspectPage(page crawler.PageData) pageTracking {
	info := pageTracking{page: page}
	// Code samples (<pre>/<code>) show tracking snippets but do not run them.
	html := crawler.WithoutCodeSamples(page.HTML)
	lower := strings.ToLower(html)
	for _, tool := range trackingTools {
		for _, signature := range tool.signatures {
			if strings.Contains(lower, signature) {
				info.tools = append(info.tools, tool.name)
				if !tool.cookieless {
					info.needsConsent = true
				}
				break
			}
		}
	}
	if len(info.tools) == 0 {
		return info
	}

	info.gtm = strings.Contains(lower, "googletagmanager.com/gtm.js")
	info.googleTag = strings.Contains(lower, "googletagmanager.com/gtag/js") || gtagConfigID.MatchString(html)
	info.universalIDs = unique(universalAnalyticsID.FindAllString(html, -1))
	info.consentPlatform = ads.DetectConsentPlatforms(html)
	if location := consentDefault.FindStringIndex(html); location != nil {
		end := min(len(html), location[1]+600)
		info.consentDefault = html[location[0]:end]
	}

	counts := map[string]int{}
	for _, match := range gtagScriptID.FindAllStringSubmatch(html, -1) {
		counts["script "+match[1]]++
	}
	for _, match := range gtagConfigID.FindAllStringSubmatch(html, -1) {
		counts["config "+match[1]]++
	}
	for key, count := range counts {
		if count > 1 {
			info.duplicateIDs = append(info.duplicateIDs, fmt.Sprintf("%s ×%d", key, count))
		}
	}
	sort.Strings(info.duplicateIDs)

	for _, script := range page.Scripts {
		if script.IsAsync || script.IsDefer || !strings.EqualFold(script.Location, "head") {
			continue
		}
		scriptURL := strings.ToLower(script.URL)
		for _, marker := range trackingScriptMarkers {
			if strings.Contains(scriptURL, marker) {
				info.blockingScripts = append(info.blockingScripts, script.URL)
				break
			}
		}
	}
	return info
}

func detectedRule(tools map[string]bool, ids map[string]bool, pages int) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_detected", valueobject.CategoryAnalytics, valueobject.SeverityInfo)
	rule.Pass(fmt.Sprintf("Tracking found on %d page(s): %s", pages, strings.Join(sortedKeys(tools), ", ")))
	if len(ids) > 0 {
		rule.WithDetails("IDs: " + strings.Join(sortedKeys(ids), ", "))
	}
	return rule
}

func universalAnalyticsRule(tracked []pageTracking) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_ua_deprecated", valueobject.CategoryAnalytics, valueobject.SeverityHigh)
	var findings []string
	for _, info := range tracked {
		if len(info.universalIDs) > 0 {
			findings = append(findings, fmt.Sprintf("%s (%s)", info.page.URL, strings.Join(info.universalIDs, ", ")))
		}
	}
	if len(findings) == 0 {
		rule.Pass("No Universal Analytics (UA-…) code found")
		return rule
	}
	rule.Fail(
		fmt.Sprintf("Universal Analytics code found on %d page(s)", len(findings)),
		"Universal Analytics was shut down by Google (no longer available since July 1, 2024); UA-… tags collect nothing. Remove them and measure with a GA4 property (G-… measurement ID).",
	)
	rule.WithDetails(strings.Join(limit(findings, 20), "\n"))
	return rule
}

func consentModeRule(tracked []pageTracking) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_consent_mode", valueobject.CategoryAnalytics, valueobject.SeverityHigh)
	var missing, v1Only, gtmOnly, cmpOnly []string
	googlePages := 0
	for _, info := range tracked {
		if !info.googleTag && !info.gtm {
			continue
		}
		googlePages++
		switch {
		case info.consentDefault != "":
			block := strings.ToLower(info.consentDefault)
			if !strings.Contains(block, "ad_user_data") || !strings.Contains(block, "ad_personalization") {
				v1Only = append(v1Only, info.page.URL)
			}
		case len(info.consentPlatform) > 0:
			cmpOnly = append(cmpOnly, info.page.URL)
		case info.gtm:
			gtmOnly = append(gtmOnly, info.page.URL)
		default:
			missing = append(missing, info.page.URL)
		}
	}

	switch {
	case googlePages == 0:
		rule.Skip("No Google tag (gtag.js / Google Tag Manager) found")
	case len(missing) > 0:
		rule.Fail(
			fmt.Sprintf("Google tag without consent mode on %d page(s)", len(missing)),
			"Set a consent default before the Google tag, e.g. gtag('consent', 'default', {ad_storage: 'denied', analytics_storage: 'denied', ad_user_data: 'denied', ad_personalization: 'denied'}), and update it from your consent banner. Google requires consent signals (consent mode v2) for users in the EEA to keep measurement, ad personalization and remarketing features.",
		)
		rule.WithDetails(strings.Join(limit(missing, 20), "\n"))
	case len(v1Only) > 0:
		rule.Warn(
			fmt.Sprintf("Consent mode without the v2 parameters on %d page(s)", len(v1Only)),
			"Add ad_user_data and ad_personalization to the consent default and update calls (consent mode v2). Both must be granted for personalized advertising.",
		)
		rule.WithDetails(strings.Join(limit(v1Only, 20), "\n"))
	case len(gtmOnly) > 0 || len(cmpOnly) > 0:
		rule.Warn(
			"Consent mode is not visible in the page source",
			"Consent mode may be configured inside Google Tag Manager or by your consent platform. Verify in Tag Assistant that a consent default (incl. ad_user_data and ad_personalization) is set before tags fire.",
		)
		rule.WithDetails(strings.Join(limit(append(gtmOnly, cmpOnly...), 20), "\n"))
	default:
		rule.Pass("Google consent mode v2 is set before the Google tag")
	}
	return rule
}

func duplicateTagRule(tracked []pageTracking) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_duplicate_tag", valueobject.CategoryAnalytics, valueobject.SeverityMedium)
	var findings []string
	for _, info := range tracked {
		if len(info.duplicateIDs) > 0 {
			findings = append(findings, fmt.Sprintf("%s: %s", info.page.URL, strings.Join(info.duplicateIDs, ", ")))
		}
	}
	if len(findings) == 0 {
		rule.Pass("No Google tag is loaded or configured twice")
		return rule
	}
	rule.Warn(
		fmt.Sprintf("Same Google tag loaded or configured more than once on %d page(s)", len(findings)),
		"Load gtag.js once and call gtag('config', ID) once per ID. Duplicate tags (e.g. a theme plugin plus a manual snippet) double-count page views and distort reports.",
	)
	rule.WithDetails(strings.Join(limit(findings, 20), "\n"))
	return rule
}

func asyncRule(tracked []pageTracking) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_async", valueobject.CategoryAnalytics, valueobject.SeverityLow)
	seen := map[string]bool{}
	var blocking []string
	for _, info := range tracked {
		for _, scriptURL := range info.blockingScripts {
			if !seen[scriptURL] {
				seen[scriptURL] = true
				blocking = append(blocking, scriptURL)
			}
		}
	}
	if len(blocking) == 0 {
		rule.Pass("Tracking scripts load asynchronously")
		return rule
	}
	rule.Warn(
		fmt.Sprintf("%d tracking script(s) block rendering in <head>", len(blocking)),
		"Add async (or defer) to tracking <script> tags so they do not delay rendering.",
	)
	rule.WithDetails(strings.Join(limit(blocking, 20), "\n"))
	return rule
}

func consentBannerRule(tracked []pageTracking) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("analytics_consent_banner", valueobject.CategoryAnalytics, valueobject.SeverityHigh)
	needsConsent := false
	for _, info := range tracked {
		if !info.needsConsent {
			continue
		}
		needsConsent = true
		if len(info.consentPlatform) > 0 {
			rule.Pass("Consent banner found: " + strings.Join(info.consentPlatform, ", "))
			return rule
		}
	}
	if !needsConsent {
		rule.Pass("Only cookieless analytics in use; no consent banner needed for it")
		return rule
	}
	rule.Warn(
		"Cookie-based tracking without a detectable consent banner",
		"Under GDPR/ePrivacy, cookie-based tracking for EU visitors needs prior consent. Add a consent management platform that blocks tags until consent (and feeds Google consent mode). A banner injected only at runtime may not be visible to this check.",
	)
	return rule
}

func skipAll(reason string) []valueobject.AuditRule {
	keys := []struct {
		key      string
		severity valueobject.Severity
	}{
		{"analytics_detected", valueobject.SeverityInfo},
		{"analytics_ua_deprecated", valueobject.SeverityHigh},
		{"analytics_consent_mode", valueobject.SeverityHigh},
		{"analytics_duplicate_tag", valueobject.SeverityMedium},
		{"analytics_async", valueobject.SeverityLow},
		{"analytics_consent_banner", valueobject.SeverityHigh},
	}
	rules := make([]valueobject.AuditRule, len(keys))
	for index, entry := range keys {
		rules[index] = valueobject.NewAuditRule(entry.key, valueobject.CategoryAnalytics, entry.severity)
		rules[index].Skip(reason)
	}
	return rules
}

func unique(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func limit(items []string, maxItems int) []string {
	if len(items) <= maxItems {
		return items
	}
	return append(items[:maxItems:maxItems], fmt.Sprintf("… and %d more", len(items)-maxItems))
}
