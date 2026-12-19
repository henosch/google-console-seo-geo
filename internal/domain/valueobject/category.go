package valueobject

type Category string

const (
	CategoryTechnical            Category = "technical"
	CategoryOnPage               Category = "on_page"
	CategoryLinks                Category = "links"
	CategoryPerformance          Category = "performance"
	CategoryStructuredData       Category = "structured_data"
	CategorySecurity             Category = "security"
	CategoryAccessibility        Category = "accessibility"
	CategorySocial               Category = "social"
	CategoryMobile               Category = "mobile"
	CategoryURLStructure         Category = "url_structure"
	CategoryInternationalization Category = "internationalization"
	CategoryEEAT                 Category = "eeat"
	CategoryContent              Category = "content"
	CategoryDuplicateContent     Category = "duplicate_content"
	CategoryGEO                  Category = "geo"
	CategoryAgentReadiness       Category = "agent_readiness"
	// CategoryAds covers ad monetization readiness (ads.txt, consent, AdSense
	// crawler); CategoryAnalytics covers tracking setup (GA4, consent mode, ...).
	// Both only count towards the overall score when the site uses ads/tracking.
	CategoryAds       Category = "ads"
	CategoryAnalytics Category = "analytics"
	// CategoryBing covers Bing / Copilot (Bing Webmaster Guidelines).
	CategoryBing Category = "bing"
)

func (c Category) IsValid() bool {
	switch c {
	case CategoryTechnical, CategoryOnPage, CategoryLinks, CategoryPerformance,
		CategoryStructuredData, CategorySecurity, CategoryAccessibility,
		CategorySocial, CategoryMobile, CategoryURLStructure,
		CategoryInternationalization, CategoryEEAT, CategoryContent,
		CategoryDuplicateContent, CategoryGEO, CategoryAgentReadiness, CategoryAds, CategoryAnalytics, CategoryBing:
		return true
	}
	return false
}

func (c Category) Label() string {
	labels := map[Category]string{
		CategoryTechnical:            "Technical SEO",
		CategoryOnPage:               "On-Page SEO",
		CategoryLinks:                "Links",
		CategoryPerformance:          "Performance",
		CategoryStructuredData:       "Structured Data",
		CategorySecurity:             "Security",
		CategoryAccessibility:        "Accessibility",
		CategorySocial:               "Social / Open Graph",
		CategoryMobile:               "Mobile",
		CategoryURLStructure:         "URL Structure",
		CategoryInternationalization: "Internationalization",
		CategoryEEAT:                 "E-E-A-T",
		CategoryContent:              "Content Quality",
		CategoryDuplicateContent:     "Duplicate Content",
		CategoryGEO:                  "GEO (AI Search)",
		CategoryAgentReadiness:       "Agent Readiness",
		CategoryAds:                  "Ads & AdSense",
		CategoryAnalytics:            "Analytics & Tracking",
		CategoryBing:                 "Bing & Copilot",
	}
	if label, exists := labels[c]; exists {
		return label
	}
	return string(c)
}

func AllCategories() []Category {
	return []Category{
		CategoryTechnical, CategoryOnPage, CategoryLinks, CategoryPerformance,
		CategoryStructuredData, CategorySecurity, CategoryAccessibility,
		CategorySocial, CategoryMobile, CategoryURLStructure,
		CategoryInternationalization, CategoryEEAT, CategoryContent,
		CategoryDuplicateContent, CategoryGEO, CategoryAgentReadiness, CategoryAds, CategoryAnalytics, CategoryBing,
	}
}

var CategoryWeights = map[Category]float64{
	CategoryTechnical:            0.15,
	CategoryOnPage:               0.13,
	CategoryPerformance:          0.13,
	CategoryLinks:                0.09,
	CategoryStructuredData:       0.06,
	CategorySecurity:             0.07,
	CategoryAccessibility:        0.04,
	CategorySocial:               0.04,
	CategoryMobile:               0.04,
	CategoryURLStructure:         0.03,
	CategoryInternationalization: 0.02,
	CategoryEEAT:                 0.05,
	CategoryContent:              0.10,
	CategoryDuplicateContent:     0.05,
	// Only applied when the site uses ads / tracking (see SeoScore.Calculate).
	CategoryAds:       0.05,
	CategoryAnalytics: 0.04,
	CategoryBing:      0.04,
}
