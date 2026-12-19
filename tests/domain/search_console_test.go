package domain_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer"
)

// Every Search Console mapping names a real rule, and those rules are Google rules.
func TestSearchConsole_KeysAreGoogleRules(t *testing.T) {
	categories := map[string]valueobject.Category{}
	for _, rule := range analyzer.AllRuleDefinitions() {
		categories[rule.Key] = rule.Category
	}
	for _, key := range valueobject.SearchConsoleKeys() {
		category, ok := categories[key]
		if !ok {
			t.Errorf("Search Console key %q is not in the manifest", key)
			continue
		}
		if basis := valueobject.BasisOf(key, category); basis != valueobject.RuleBasisGoogle {
			t.Errorf("Search Console rule %q has basis %q, want google", key, basis)
		}
	}
}

func passingRules(n int) []valueobject.AuditRule {
	rules := make([]valueobject.AuditRule, 0, n)
	for i := 0; i < n; i++ {
		rule := valueobject.NewAuditRule("title_exists", valueobject.CategoryOnPage, valueobject.SeverityHigh)
		rule.Pass("ok")
		rules = append(rules, rule)
	}
	return rules
}

// Hundreds of passing checks must not hide Google issues: each distinct one
// costs points, Search Console issues more, repeated pages count once.
func TestSeoScore_GoogleIssuesCostPoints(t *testing.T) {
	clean := valueobject.NewSeoScore()
	clean.Calculate(passingRules(500))
	if clean.Overall != 100 {
		t.Fatalf("clean site: got %.1f, want 100", clean.Overall)
	}

	high := func(key string, category valueobject.Category) valueobject.AuditRule {
		rule := valueobject.NewAuditRule(key, category, valueobject.SeverityHigh)
		rule.Fail("x", "y")
		return rule
	}
	withIssue := func(rules ...valueobject.AuditRule) valueobject.SeoScore {
		score := valueobject.NewSeoScore()
		score.Calculate(append(passingRules(500), rules...))
		return score
	}

	plain := withIssue(high("meta_description_exists", valueobject.CategoryOnPage))
	console := withIssue(high("sitemap_noindex_urls", valueobject.CategoryTechnical))
	thumb := withIssue(high("h1_count", valueobject.CategoryOnPage))
	repeated := withIssue(high("meta_description_exists", valueobject.CategoryOnPage), high("meta_description_exists", valueobject.CategoryOnPage))

	if clean.Overall-plain.Overall < 6 {
		t.Errorf("one high Google issue should cost at least 6 points, cost %.1f", clean.Overall-plain.Overall)
	}
	if console.Overall >= plain.Overall {
		t.Errorf("Search Console issue (%.1f) should weigh more than a plain Google issue (%.1f)", console.Overall, plain.Overall)
	}
	if thumb.Overall <= plain.Overall {
		t.Errorf("rule of thumb (%.1f) should weigh less than a Google issue (%.1f)", thumb.Overall, plain.Overall)
	}
	if plain.GoogleIssues != 1 || repeated.GoogleIssues != 1 {
		t.Errorf("same rule on several pages counts once: got %d / %d", plain.GoogleIssues, repeated.GoogleIssues)
	}

	many := make([]valueobject.AuditRule, 0)
	for _, key := range []string{"meta_description_exists", "images_dimensions", "images_modern_format", "canonical_exists", "jsonld_required_properties", "site_name_schema", "http_status_ok", "robots_nosnippet", "favicon", "uses_https", "hsts_header", "soft_404"} {
		rule := valueobject.NewAuditRule(key, valueobject.CategoryTechnical, valueobject.SeverityMedium)
		rule.Warn("x", "y")
		many = append(many, rule)
	}
	if score := withIssue(many...); score.Overall > 85 {
		t.Errorf("12 Google warnings should not leave an A-grade score, got %.1f", score.Overall)
	}
}
