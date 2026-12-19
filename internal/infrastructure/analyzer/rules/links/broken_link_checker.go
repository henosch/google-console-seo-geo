package links

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

var antiBotDomains = []string{
	"linkedin.com",
	"www.linkedin.com",
	"facebook.com",
	"www.facebook.com",
	"instagram.com",
	"www.instagram.com",
	"twitter.com",
	"x.com",
	"pinterest.com",
	"www.pinterest.com",
}

type BrokenLinkChecker struct{}

const (
	maxInternalLinksChecked = 50
	maxExternalLinksChecked = 30
)

func (c *BrokenLinkChecker) EstimateWork(result crawler.CrawlResult) int {
	internal, external := collectUniqueLinks(result)
	return min(len(internal), maxInternalLinksChecked) + min(len(external), maxExternalLinksChecked)
}

func (c *BrokenLinkChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	uniqueInternalLinks, uniqueExternalLinks := collectUniqueLinks(result)

	cache := result.URLStatusCache
	brokenInternal, brokenInternalDetails, challengedInternal := checkLinksWithCache(cache, uniqueInternalLinks, maxInternalLinksChecked, 3)
	brokenExternal, brokenExternalDetails, challengedExternal := checkLinksWithCache(cache, uniqueExternalLinks, maxExternalLinksChecked, 3)

	internalRule := valueobject.NewAuditRule("broken_internal_links", valueobject.CategoryLinks, valueobject.SeverityHigh)
	if brokenInternal > 0 {
		internalRule.Fail(
			fmt.Sprintf("%d broken internal links detected", brokenInternal),
			"Fix or remove broken internal links. They waste crawl budget and create poor user experience.",
		)
		if len(brokenInternalDetails) > 0 {
			internalRule.WithDetails(strings.Join(brokenInternalDetails, "\n"))
		}
	} else {
		internalRule.Pass("No broken internal links detected" + challengeNote(challengedInternal))
		withChallengeDetails(&internalRule, challengedInternal)
	}
	rules = append(rules, internalRule)

	externalRule := valueobject.NewAuditRule("broken_external_links", valueobject.CategoryLinks, valueobject.SeverityMedium)
	if brokenExternal > 0 {
		externalRule.Warn(
			fmt.Sprintf("%d broken external links detected", brokenExternal),
			"Fix or remove broken external links. They negatively impact user trust and may harm SEO.",
		)
		if len(brokenExternalDetails) > 0 {
			externalRule.WithDetails(strings.Join(brokenExternalDetails, "\n"))
		}
	} else {
		externalRule.Pass("No broken external links detected" + challengeNote(challengedExternal))
		withChallengeDetails(&externalRule, challengedExternal)
	}
	rules = append(rules, externalRule)

	return rules
}

func collectUniqueLinks(result crawler.CrawlResult) (map[string]string, map[string]string) {
	uniqueInternalLinks := make(map[string]string)
	uniqueExternalLinks := make(map[string]string)

	for _, page := range result.Pages {
		for _, link := range page.InternalLinks {
			if _, exists := uniqueInternalLinks[link.URL]; !exists {
				uniqueInternalLinks[link.URL] = page.URL
			}
		}
		for _, link := range page.ExternalLinks {
			if isNonHTTPScheme(link.URL) || isAntiBotDomain(link.URL) {
				continue
			}
			if _, exists := uniqueExternalLinks[link.URL]; !exists {
				uniqueExternalLinks[link.URL] = page.URL
			}
		}
	}
	return uniqueInternalLinks, uniqueExternalLinks
}

// checkLinksWithCache returns the number of broken links, their details and
// the links that answered with a bot challenge (not counted as broken: they
// work in a browser, only automated clients get a captcha).
func checkLinksWithCache(cache *crawler.URLStatusCache, links map[string]string, maxCheck int, concurrency int) (int, []string, []string) {
	statusResults := cache.CheckConcurrent(links, maxCheck, concurrency)

	brokenCount := 0
	var details, challenged []string

	for targetURL, statusResult := range statusResults {
		sourceURL := links[targetURL]
		if statusResult.BotChallenge {
			challenged = append(challenged, fmt.Sprintf("%s (from %s, bot protection, HTTP %d)", targetURL, sourceURL, statusResult.StatusCode))
		} else if statusResult.Error != nil {
			brokenCount++
			details = append(details, fmt.Sprintf("%s (from %s, %s)", targetURL, sourceURL, crawler.DescribeError(statusResult.Error)))
		} else if statusResult.StatusCode >= 400 {
			brokenCount++
			details = append(details, fmt.Sprintf("%s (from %s, HTTP %d)", targetURL, sourceURL, statusResult.StatusCode))
		}
	}

	sort.Strings(details)
	sort.Strings(challenged)
	return brokenCount, details, challenged
}

func challengeNote(challenged []string) string {
	if len(challenged) == 0 {
		return ""
	}
	return fmt.Sprintf(" (%d link(s) behind bot protection could not be verified automatically and are not counted as broken)", len(challenged))
}

func withChallengeDetails(rule *valueobject.AuditRule, challenged []string) {
	if len(challenged) > 0 {
		rule.WithDetails("Not verified (captcha/bot challenge, work in a browser):\n" + strings.Join(challenged, "\n"))
	}
}

func isAntiBotDomain(targetURL string) bool {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return false
	}
	hostname := strings.ToLower(parsed.Hostname())
	for _, domain := range antiBotDomains {
		if hostname == domain {
			return true
		}
	}
	return false
}

func isNonHTTPScheme(targetURL string) bool {
	nonHTTPPrefixes := []string{"mailto:", "tel:", "javascript:", "data:", "ftp:", "file:"}
	for _, prefix := range nonHTTPPrefixes {
		if strings.HasPrefix(targetURL, prefix) {
			return true
		}
	}
	return false
}
