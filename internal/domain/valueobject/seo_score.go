package valueobject

import "fmt"

type SeoScore struct {
	Overall        float64
	CategoryScores map[Category]float64
	TotalRules     int
	PassedRules    int
	FailedRules    int
	WarningRules   int
	CriticalIssues int
	// GoogleIssues is the number of distinct failing/warning Google rules and
	// GooglePenalty the points they took off Overall (not persisted).
	GoogleIssues  int
	GooglePenalty float64
}

// googleIssuePenalty is what one distinct failing Google rule costs (a
// warning costs half); criticals also cap the score.
var googleIssuePenalty = map[Severity]float64{
	SeverityCritical: 10,
	SeverityHigh:     6,
	SeverityMedium:   3,
	SeverityLow:      1,
}

const searchConsolePenaltyFactor = 1.5

func NewSeoScore() SeoScore {
	return SeoScore{
		CategoryScores: make(map[Category]float64),
	}
}

func (s *SeoScore) Calculate(rules []AuditRule) {
	type ruleScore struct {
		maxPoints float64
		earned    float64
	}

	categoryRules := make(map[Category][]ruleScore)
	// Worst result per Google rule, for the issue penalty below.
	googleIssues := make(map[string]AuditRule)

	for _, rule := range rules {
		// Ads and Analytics are scored, but only when present: their rules are
		// skipped on sites without ad code / tracking, so those categories then
		// get no entry here and do not affect the weighted average.
		if rule.Category == CategoryGEO || rule.Category == CategoryAgentReadiness {
			continue
		}
		if rule.Result == RuleResultSkipped {
			continue
		}

		s.TotalRules++
		severityWeight := float64(rule.Severity.Weight())
		if severityWeight == 0 {
			severityWeight = 1
		}
		// Google-based rules count 2.5x as much as SEO rules of thumb.
		basis := BasisOf(rule.Key, rule.Category)
		severityWeight *= basis.ScoreWeight()

		if basis == RuleBasisGoogle && (rule.Result == RuleResultFail || rule.Result == RuleResultWarning) {
			if previous, seen := googleIssues[rule.Key]; !seen || (previous.Result == RuleResultWarning && rule.Result == RuleResultFail) {
				googleIssues[rule.Key] = rule
			}
		}

		var earned float64
		switch rule.Result {
		case RuleResultPass:
			s.PassedRules++
			earned = severityWeight
		case RuleResultFail:
			s.FailedRules++
			earned = 0
			// Only Google-based critical failures cap the overall score.
			if rule.Severity == SeverityCritical && basis == RuleBasisGoogle {
				s.CriticalIssues++
			}
		case RuleResultWarning:
			s.WarningRules++
			earned = severityWeight * 0.5
		}

		categoryRules[rule.Category] = append(categoryRules[rule.Category], ruleScore{
			maxPoints: severityWeight,
			earned:    earned,
		})
	}

	weightedSum := 0.0
	totalWeight := 0.0

	for category, scores := range categoryRules {
		var maxPoints, earnedPoints float64
		for _, score := range scores {
			maxPoints += score.maxPoints
			earnedPoints += score.earned
		}

		var categoryScore float64
		if maxPoints > 0 {
			categoryScore = (earnedPoints / maxPoints) * 100
		}
		s.CategoryScores[category] = categoryScore

		weight := CategoryWeights[category]
		weightedSum += categoryScore * weight
		totalWeight += weight
	}

	if totalWeight > 0 {
		s.Overall = weightedSum / totalWeight
	}

	// The ratio above counts every rule on every page, so a handful of Google
	// problems among hundreds of passing checks barely moves it. Each distinct
	// Google issue therefore also costs fixed points by severity; issues that
	// Search Console reports cost 1.5x.
	s.GooglePenalty = 0
	for key, rule := range googleIssues {
		points := googleIssuePenalty[rule.Severity]
		if rule.Result == RuleResultWarning {
			points /= 2
		}
		if SearchConsoleReport(key) != "" {
			points *= searchConsolePenaltyFactor
		}
		s.GooglePenalty += points
	}
	s.GoogleIssues = len(googleIssues)
	s.Overall -= s.GooglePenalty
	if s.Overall < 0 {
		s.Overall = 0
	}

	if s.CriticalIssues > 0 {
		cap := 60.0 - float64(s.CriticalIssues-1)*5.0
		if cap < 20 {
			cap = 20
		}
		if s.Overall > cap {
			s.Overall = cap
		}
	}
}

func (s SeoScore) Validate() error {
	if s.Overall < 0 || s.Overall > 100 {
		return fmt.Errorf("SEO score must be between 0 and 100, got %.2f", s.Overall)
	}
	return nil
}

func (s SeoScore) Grade() string {
	switch {
	case s.Overall >= 90:
		return "A"
	case s.Overall >= 80:
		return "B"
	case s.Overall >= 70:
		return "C"
	case s.Overall >= 60:
		return "D"
	default:
		return "F"
	}
}
