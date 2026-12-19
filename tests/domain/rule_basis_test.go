package domain_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer"
)

// Every rule has a basis, and the rule-of-thumb list only names real rules.
func TestRuleBasis_CoversManifest(t *testing.T) {
	counts := map[valueobject.RuleBasis]int{}
	for _, definition := range analyzer.AllRuleDefinitions() {
		if definition.Basis == "" {
			t.Errorf("%s has no basis", definition.Key)
		}
		counts[definition.Basis]++
	}
	if counts[valueobject.RuleBasisGoogle] == 0 || counts[valueobject.RuleBasisRuleOfThumb] == 0 || counts[valueobject.RuleBasisAI] == 0 {
		t.Errorf("expected all three bases, got %v", counts)
	}
	if got := valueobject.BasisOf("title_length", valueobject.CategoryOnPage); got != valueobject.RuleBasisRuleOfThumb {
		t.Errorf("title_length should be a rule of thumb, got %s", got)
	}
	if got := valueobject.BasisOf("canonical_exists", valueobject.CategoryTechnical); got != valueobject.RuleBasisGoogle {
		t.Errorf("canonical_exists should be Google, got %s", got)
	}
}

// A failed Google rule costs more than a failed rule of thumb of the same severity.
func TestSeoScore_GoogleRulesWeighMore(t *testing.T) {
	score := func(failedKey string) float64 {
		failed := valueobject.NewAuditRule(failedKey, valueobject.CategoryOnPage, valueobject.SeverityMedium)
		failed.Fail("x", "y")
		passed := valueobject.NewAuditRule("images_alt_text", valueobject.CategoryOnPage, valueobject.SeverityMedium)
		passed.Pass("ok")
		s := valueobject.NewSeoScore()
		s.Calculate([]valueobject.AuditRule{failed, passed})
		return s.Overall
	}
	googleFail := score("images_alt_descriptive") // Google
	thumbFail := score("title_length")            // rule of thumb
	if !(googleFail < thumbFail) {
		t.Errorf("failing a Google rule should lower the score more: google %.1f, rule of thumb %.1f", googleFail, thumbFail)
	}
}
