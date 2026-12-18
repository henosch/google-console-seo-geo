package analyzer

import (
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type PageRuleChecker interface {
	Check(page crawler.PageData) []valueobject.AuditRule
}

type SiteRuleChecker interface {
	Check(result crawler.CrawlResult) []valueobject.AuditRule
}

// WorkEstimator is implemented by site checkers that make network requests.
// EstimateWork returns how many progress units (requests) Check will report
// to result.Progress; it drives the remaining-time estimate in the UI.
type WorkEstimator interface {
	EstimateWork(result crawler.CrawlResult) int
}
