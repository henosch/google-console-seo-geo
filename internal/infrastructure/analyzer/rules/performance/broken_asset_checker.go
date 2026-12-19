package performance

import (
	"fmt"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type BrokenAssetChecker struct{}

const (
	maxScriptsChecked     = 30
	maxStylesheetsChecked = 20
	maxImagesChecked      = 40
)

func (c *BrokenAssetChecker) EstimateWork(result crawler.CrawlResult) int {
	scripts, stylesheets, images := collectUniqueAssets(result)
	return min(len(scripts), maxScriptsChecked) + min(len(stylesheets), maxStylesheetsChecked) + min(len(images), maxImagesChecked)
}

func collectUniqueAssets(result crawler.CrawlResult) (map[string]string, map[string]string, map[string]string) {
	uniqueScripts := make(map[string]string)
	uniqueStylesheets := make(map[string]string)
	uniqueImages := make(map[string]string)

	for _, page := range result.Pages {
		for _, script := range page.Scripts {
			if script.URL != "" {
				if _, exists := uniqueScripts[script.URL]; !exists {
					uniqueScripts[script.URL] = page.URL
				}
			}
		}
		for _, stylesheet := range page.Stylesheets {
			if stylesheet.URL != "" {
				if _, exists := uniqueStylesheets[stylesheet.URL]; !exists {
					uniqueStylesheets[stylesheet.URL] = page.URL
				}
			}
		}
		for _, image := range page.Images {
			if image.URL != "" && !strings.HasPrefix(image.URL, "data:") {
				if _, exists := uniqueImages[image.URL]; !exists {
					uniqueImages[image.URL] = page.URL
				}
			}
		}
	}

	return uniqueScripts, uniqueStylesheets, uniqueImages
}

func (c *BrokenAssetChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	uniqueScripts, uniqueStylesheets, uniqueImages := collectUniqueAssets(result)

	cache := result.URLStatusCache

	scriptResults := cache.CheckConcurrent(uniqueScripts, maxScriptsChecked, 3)
	cssResults := cache.CheckConcurrent(uniqueStylesheets, maxStylesheetsChecked, 3)
	imageResults := cache.CheckConcurrent(uniqueImages, maxImagesChecked, 3)

	brokenScripts, unresolvedScripts, brokenScriptDetails := countBrokenAssets(scriptResults, uniqueScripts)
	brokenCSS, unresolvedCSS, brokenCSSDetails := countBrokenAssets(cssResults, uniqueStylesheets)
	brokenImages, unresolvedImages, brokenImageDetails := countBrokenAssets(imageResults, uniqueImages)

	scriptRule := valueobject.NewAuditRule("broken_scripts", valueobject.CategoryPerformance, valueobject.SeverityHigh)
	if brokenScripts == 0 && unresolvedScripts > 0 {
		scriptRule = unresolvedAssetRule("broken_scripts", "script", unresolvedScripts, brokenScriptDetails)
	} else if brokenScripts > 0 {
		scriptRule.Fail(
			fmt.Sprintf("%d JavaScript files return errors (checked %d)", brokenScripts, len(uniqueScripts)),
			"Fix or remove broken script references. Broken JS files cause functionality failures and degrade user experience.",
		)
		scriptRule.WithDetails(strings.Join(brokenScriptDetails, "\n"))
	} else if len(uniqueScripts) > 0 {
		scriptRule.Pass(fmt.Sprintf("All %d script files are reachable", len(uniqueScripts)))
	} else {
		scriptRule.Pass("No external scripts to check")
	}
	rules = append(rules, scriptRule)

	cssRule := valueobject.NewAuditRule("broken_stylesheets", valueobject.CategoryPerformance, valueobject.SeverityHigh)
	if brokenCSS == 0 && unresolvedCSS > 0 {
		cssRule = unresolvedAssetRule("broken_stylesheets", "stylesheet", unresolvedCSS, brokenCSSDetails)
	} else if brokenCSS > 0 {
		cssRule.Fail(
			fmt.Sprintf("%d CSS files return errors (checked %d)", brokenCSS, len(uniqueStylesheets)),
			"Fix or remove broken stylesheet references. Missing CSS causes unstyled content and poor user experience.",
		)
		cssRule.WithDetails(strings.Join(brokenCSSDetails, "\n"))
	} else if len(uniqueStylesheets) > 0 {
		cssRule.Pass(fmt.Sprintf("All %d stylesheets are reachable", len(uniqueStylesheets)))
	} else {
		cssRule.Pass("No external stylesheets to check")
	}
	rules = append(rules, cssRule)

	imageRule := valueobject.NewAuditRule("broken_images", valueobject.CategoryPerformance, valueobject.SeverityMedium)
	if brokenImages == 0 && unresolvedImages > 0 {
		imageRule = unresolvedAssetRule("broken_images", "image", unresolvedImages, brokenImageDetails)
	} else if brokenImages > 0 {
		imageRule.Warn(
			fmt.Sprintf("%d images return errors (checked %d)", brokenImages, len(uniqueImages)),
			"Fix or remove broken image references. Missing images hurt user experience and waste bandwidth.",
		)
		imageRule.WithDetails(strings.Join(brokenImageDetails, "\n"))
	} else if len(uniqueImages) > 0 {
		imageRule.Pass(fmt.Sprintf("All %d checked images are reachable", min(len(uniqueImages), 40)))
	} else {
		imageRule.Pass("No images to check")
	}
	rules = append(rules, imageRule)

	return rules
}

// unresolvedAssetRule is a low warning for files whose host did not resolve on
// the crawler's network (typically a DNS ad blocker): they could not be
// checked, which is not proof that they are broken.
func unresolvedAssetRule(key, kind string, count int, details []string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule(key, valueobject.CategoryPerformance, valueobject.SeverityLow)
	rule.Warn(
		fmt.Sprintf("%d %s file(s) could not be checked: DNS lookup failed on the crawler's network", count, kind),
		"Probably blocked by a DNS filter or ad blocker where the crawler runs, so Google and visitors likely load it fine. Open the URL from another network to be sure.",
	)
	rule.WithDetails(strings.Join(details, "\n"))
	return rule
}

// countBrokenAssets returns the number of broken files, the number of files
// whose host did not resolve (DNS) and details for both.
func countBrokenAssets(results map[string]crawler.URLStatusResult, sourceMap map[string]string) (int, int, []string) {
	brokenCount := 0
	unresolvedCount := 0
	var details []string

	for targetURL, statusResult := range results {
		sourceURL := sourceMap[targetURL]
		if statusResult.Error != nil && crawler.IsDNSError(statusResult.Error) {
			unresolvedCount++
			details = append(details, fmt.Sprintf("%s (from %s, %s)", targetURL, sourceURL, crawler.DescribeError(statusResult.Error)))
		} else if statusResult.Error != nil {
			brokenCount++
			details = append(details, fmt.Sprintf("%s (from %s, %s)", targetURL, sourceURL, crawler.DescribeError(statusResult.Error)))
		} else if statusResult.StatusCode >= 400 && !statusResult.BotChallenge {
			brokenCount++
			details = append(details, fmt.Sprintf("%s (from %s, HTTP %d)", targetURL, sourceURL, statusResult.StatusCode))
		}
	}

	return brokenCount, unresolvedCount, details
}
