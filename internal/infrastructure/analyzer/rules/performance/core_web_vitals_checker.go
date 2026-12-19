package performance

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/pagespeed"
)

// CoreWebVitalsChecker reports LCP, INP and CLS of the homepage from the
// PageSpeed Insights API (mobile). Google uses real-user data from the Chrome
// UX Report; without field data the Lighthouse lab values are shown. When
// PageSpeed is not available the rules are skipped (not shown, not scored).
type CoreWebVitalsChecker struct{}

// Thresholds from web.dev (p75): good / needs improvement / poor.
var cwvThresholds = map[string][2]float64{
	"cwv_lcp": {2500, 4000}, // ms
	"cwv_inp": {200, 500},   // ms
	"cwv_cls": {0.1, 0.25},
}

func (c *CoreWebVitalsChecker) EstimateWork(result crawler.CrawlResult) int {
	if result.PageSpeed == nil {
		return 0
	}
	return 1
}

func (c *CoreWebVitalsChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	if result.PageSpeed == nil {
		return skipCoreWebVitals("PageSpeed Insights not available for this crawl")
	}
	pageURL := strings.TrimSuffix(result.BaseURL, "/") + "/"
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	psi, err := result.PageSpeed.Run(ctx, pageURL)
	result.Progress.Done(1)
	if err != nil {
		log.Printf("[pagespeed] %s: %v", pageURL, err)
		return skipCoreWebVitals("PageSpeed Insights request failed")
	}

	source := "lab data (Lighthouse, no real-user data in the Chrome UX Report)"
	switch psi.FieldScope {
	case "url":
		source = "real-user data (Chrome UX Report, p75, mobile)"
	case "origin":
		source = "real-user data for the whole origin (Chrome UX Report, p75, mobile)"
	}

	rules := []valueobject.AuditRule{
		vitalRule("cwv_lcp", valueobject.SeverityHigh, "Largest Contentful Paint", psi.LCP, formatMillis, source, pageURL,
			"Speed up the largest element above the fold: optimize/compress the hero image, preload it or give it fetchpriority=\"high\", never lazy-load it, reduce server response time and render-blocking CSS/JS."),
		vitalRule("cwv_inp", valueobject.SeverityHigh, "Interaction to Next Paint", psi.INP, formatMillis, source, pageURL,
			"Reduce long JavaScript tasks: split or defer heavy scripts, remove unused third-party tags, avoid large DOM updates on click/input, yield to the main thread."),
		vitalRule("cwv_cls", valueobject.SeverityMedium, "Cumulative Layout Shift", psi.CLS, formatShift, source, pageURL,
			"Reserve space for images, ads and embeds (width/height or aspect-ratio), avoid inserting content above existing content, use font-display with matching fallback fonts."),
		tapTargetRule(psi.TargetSize, pageURL),
	}
	return rules
}

func vitalRule(key string, severity valueobject.Severity, name string, metric *pagespeed.Metric, format func(float64) string, source, pageURL, fix string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule(key, valueobject.CategoryPerformance, severity)
	rule.AffectedURL = pageURL
	if metric == nil {
		rule.Skip(name + ": no data available")
		return rule
	}
	thresholds := cwvThresholds[key]
	if !metric.Field {
		source = "lab data (Lighthouse, no real-user data in the Chrome UX Report)"
	}
	value := format(metric.Value)
	goodLimit, poorLimit := format(thresholds[0]), format(thresholds[1])
	rule.WithDetails(fmt.Sprintf("%s: %s\nSource: %s\nGood ≤ %s, poor > %s", name, value, source, goodLimit, poorLimit))
	switch {
	case metric.Value <= thresholds[0]:
		rule.Pass(fmt.Sprintf("%s is good: %s", name, value))
	case metric.Value <= thresholds[1]:
		rule.Warn(fmt.Sprintf("%s needs improvement: %s (good ≤ %s)", name, value, goodLimit), fix)
	default:
		rule.Fail(fmt.Sprintf("%s is poor: %s (good ≤ %s)", name, value, goodLimit), fix)
	}
	return rule
}

// tapTargetRule reports Lighthouse's accessibility audit target-size (WCAG
// 2.2: touch targets at least 24x24 px or spaced apart). It replaced the old
// "tap targets" check of Google's retired Mobile Usability report.
func tapTargetRule(audit *pagespeed.Audit, pageURL string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("mobile_tap_targets", valueobject.CategoryMobile, valueobject.SeverityLow)
	rule.AffectedURL = pageURL
	switch {
	case audit == nil:
		rule.Skip("No tap target data from PageSpeed Insights")
	case audit.Score >= 1:
		rule.Pass("Touch targets are large enough on mobile")
	default:
		rule.Warn(fmt.Sprintf("%d touch target(s) are too small or too close together on mobile", len(audit.Items)),
			"Make links and buttons at least 24x24 CSS px (48x48 is comfortable) or leave enough space between them, e.g. padding on menu links and footer links.")
		rule.WithDetails(strings.Join(audit.Items, "\n"))
	}
	return rule
}

func formatMillis(value float64) string {
	if value >= 1000 {
		return fmt.Sprintf("%.1f s", value/1000)
	}
	return fmt.Sprintf("%.0f ms", value)
}

func formatShift(value float64) string { return fmt.Sprintf("%.2f", value) }

func skipCoreWebVitals(reason string) []valueobject.AuditRule {
	var rules []valueobject.AuditRule
	for _, entry := range []struct {
		key      string
		severity valueobject.Severity
	}{{"cwv_lcp", valueobject.SeverityHigh}, {"cwv_inp", valueobject.SeverityHigh}, {"cwv_cls", valueobject.SeverityMedium}, {"mobile_tap_targets", valueobject.SeverityLow}} {
		category := valueobject.CategoryPerformance
		if entry.key == "mobile_tap_targets" {
			category = valueobject.CategoryMobile
		}
		rule := valueobject.NewAuditRule(entry.key, category, entry.severity)
		rule.Skip(reason)
		rules = append(rules, rule)
	}
	return rules
}
