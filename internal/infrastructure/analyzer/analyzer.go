package analyzer

import (
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/accessibility"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/ads"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/analytics"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/bing"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/agent_readiness"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/content"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/duplicate_content"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/eeat"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/geo"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/links"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/mobile"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/on_page"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/performance"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/security"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/social"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/structured_data"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/technical"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/url_structure"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/internationalization"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type SiteAnalyzer struct {
	registry        *Registry
	ExcludeNoindex  bool
}

var noindexAllowedCategories = map[valueobject.Category]bool{
	valueobject.CategoryTechnical:   true,
	valueobject.CategoryPerformance: true,
	valueobject.CategorySecurity:    true,
}

func NewSiteAnalyzer() *SiteAnalyzer {
	registry := NewRegistry()

	registry.RegisterPageChecker(&on_page.TitleChecker{})
	registry.RegisterPageChecker(&on_page.MetaDescriptionChecker{})
	registry.RegisterPageChecker(&on_page.HeadingChecker{})
	registry.RegisterPageChecker(&on_page.ImageChecker{})
	registry.RegisterPageChecker(&content.ContentQualityChecker{})
	registry.RegisterPageChecker(&technical.CanonicalChecker{})
	registry.RegisterPageChecker(&technical.MetaRobotsChecker{})
	registry.RegisterPageChecker(&technical.SnippetControlsChecker{})
	registry.RegisterPageChecker(&technical.JSContentChecker{})
	registry.RegisterPageChecker(&technical.HTTPStatusChecker{})
	registry.RegisterPageChecker(&technical.CrawlDepthChecker{})
	registry.RegisterPageChecker(&links.InternalLinkChecker{})
	registry.RegisterPageChecker(&links.ExternalLinkChecker{})
	registry.RegisterPageChecker(&performance.PageSpeedChecker{})
	registry.RegisterPageChecker(&performance.ResourceChecker{})
	registry.RegisterPageChecker(&structured_data.JsonLdChecker{})
	registry.RegisterPageChecker(&structured_data.RichResultsChecker{})
	registry.RegisterPageChecker(&security.HTTPSChecker{})
	registry.RegisterPageChecker(&security.SecurityHeaderChecker{})
	registry.RegisterPageChecker(&accessibility.AccessibilityChecker{})
	registry.RegisterPageChecker(&social.OpenGraphChecker{})
	registry.RegisterPageChecker(&social.TwitterCardChecker{})
	registry.RegisterPageChecker(&mobile.MobileChecker{})
	registry.RegisterPageChecker(&url_structure.URLStructureChecker{})
	registry.RegisterPageChecker(&internationalization.HreflangChecker{})
	registry.RegisterPageChecker(&eeat.EEATPageChecker{})
	registry.RegisterPageChecker(&technical.PaginationChecker{})

	registry.RegisterSiteChecker(&technical.RobotsTxtChecker{})
	registry.RegisterSiteChecker(&technical.SitemapChecker{})
	registry.RegisterSiteChecker(&technical.RedirectChecker{})
	registry.RegisterSiteChecker(&links.BrokenLinkChecker{})
	registry.RegisterSiteChecker(&geo.AICrawlerAccessChecker{})
	registry.RegisterSiteChecker(&geo.LlmsTxtChecker{})
	registry.RegisterSiteChecker(&geo.CitabilityChecker{})
	registry.RegisterSiteChecker(&geo.EntityAuthorityChecker{})
	registry.RegisterSiteChecker(&geo.AIFriendlyChecker{})
	registry.RegisterSiteChecker(&geo.AuthorEntityChecker{})
	registry.RegisterSiteChecker(&eeat.EEATSiteChecker{})
	registry.RegisterSiteChecker(&duplicate_content.DuplicateContentChecker{})
	registry.RegisterSiteChecker(&internationalization.HreflangReciprocityChecker{})
	registry.RegisterSiteChecker(&performance.BrokenAssetChecker{})
	registry.RegisterSiteChecker(&agent_readiness.DiscoveryChecker{})
	registry.RegisterSiteChecker(&agent_readiness.ContentChecker{})
	registry.RegisterSiteChecker(&agent_readiness.BotControlChecker{})
	registry.RegisterSiteChecker(&agent_readiness.ProtocolChecker{})
	registry.RegisterSiteChecker(&agent_readiness.CommerceChecker{})
	registry.RegisterSiteChecker(&links.IndexFileLinkChecker{})
	registry.RegisterSiteChecker(&technical.Soft404Checker{})
	registry.RegisterSiteChecker(&structured_data.SiteIdentityChecker{})
	registry.RegisterSiteChecker(&performance.CoreWebVitalsChecker{})
	registry.RegisterSiteChecker(&bing.BingChecker{})
	registry.RegisterSiteChecker(&mobile.FontSizeChecker{})
	registry.RegisterSiteChecker(&ads.AdsChecker{})
	registry.RegisterSiteChecker(&analytics.AnalyticsChecker{})

	return &SiteAnalyzer{registry: registry}
}

func (a *SiteAnalyzer) AnalyzePage(page crawler.PageData) []valueobject.AuditRule {
	var allRules []valueobject.AuditRule

	for _, checker := range a.registry.PageCheckers() {
		rules := checker.Check(page)
		allRules = append(allRules, rules...)
	}

	if a.ExcludeNoindex && page.IsNoindex {
		return filterNoindexRules(allRules)
	}

	return allRules
}

func filterNoindexRules(rules []valueobject.AuditRule) []valueobject.AuditRule {
	filtered := make([]valueobject.AuditRule, 0, len(rules))
	for _, rule := range rules {
		if noindexAllowedCategories[rule.Category] {
			filtered = append(filtered, rule)
		}
	}
	return filtered
}

func (a *SiteAnalyzer) AnalyzeSite(result crawler.CrawlResult) []valueobject.AuditRule {
	var allRules []valueobject.AuditRule

	checkers := a.registry.SiteCheckers()
	// Each checker counts one unit for finishing, plus its estimated requests.
	estimates := make([]int, len(checkers))
	total := 0
	for index, checker := range checkers {
		estimates[index] = 1
		if estimator, ok := checker.(WorkEstimator); ok {
			estimates[index] += estimator.EstimateWork(result)
		}
		total += estimates[index]
	}
	result.Progress.SetTotal(total)

	expected := 0
	for index, checker := range checkers {
		rules := checker.Check(result)
		allRules = append(allRules, rules...)
		expected += estimates[index]
		result.Progress.Done(1)
		result.Progress.AtLeast(expected)
	}

	return allRules
}
