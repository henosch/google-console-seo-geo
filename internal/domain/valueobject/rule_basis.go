package valueobject

// RuleBasis says what a rule is based on. It is shown next to every finding
// and weights the SEO score: Google-based rules count more than rules of thumb.
type RuleBasis string

const (
	// RuleBasisGoogle: documented by Google as a requirement or recommendation
	// (Search Central, web.dev/Core Web Vitals, AdSense/Ads consent and ads.txt
	// policies).
	RuleBasisGoogle RuleBasis = "google"
	// RuleBasisRuleOfThumb: common SEO practice without a Google requirement
	// (fixed title lengths, word counts, file counts, social tags, ...).
	RuleBasisRuleOfThumb RuleBasis = "rule_of_thumb"
	// RuleBasisAI: GEO / agent-readiness rules for AI search engines and
	// agents; they have their own scores.
	RuleBasisAI RuleBasis = "ai"
	// RuleBasisBing: Bing Webmaster Guidelines / Bing webmaster blog.
	RuleBasisBing RuleBasis = "bing"
)

// Score weights per basis: Google rules count 2.5x as much as rules of thumb;
// Bing (an official search-engine source, but not Google) lies in between.
const (
	googleBasisWeight      = 1.0
	bingBasisWeight        = 0.7
	ruleOfThumbBasisWeight = 0.4
)

// ruleOfThumbKeys lists rules in SEO-scored categories that Google does not
// require. Every other rule there is Google-based.
var ruleOfThumbKeys = map[string]bool{
	// On-page: Google has no length limits (titles/snippets are cut by pixel
	// width and often rewritten) and is fine with several H1s.
	"title_length": true, "title_multiple": true,
	"meta_description_length": true, "meta_description_multiple": true,
	"h1_count": true, "h1_not_empty": true, "heading_hierarchy": true, "heading_not_empty": true,
	// Content: Google has no minimum word count or text/HTML ratio.
	"content_word_count": true, "content_text_html_ratio": true,
	// Technical: Google no longer uses rel=prev/next; lastmod is only used
	// when accurate; crawl depth and orphan URLs are structure heuristics.
	"crawl_depth": true, "pagination_rel_tags": true, "robots_txt_sitemap": true,
	"sitemap_freshness": true, "sitemap_orphan_urls": true,
	// URLs: Google recommends hyphens and simple parameters, nothing else here.
	"url_lowercase": true, "url_length": true, "url_special_chars": true, "url_double_slash": true,
	// Accessibility: Google detects the language itself and ignores lang;
	// landmarks/charset/empty links are accessibility, not ranking.
	// Mobile readability: Google retired the Mobile Usability report (2023) and
	// Lighthouse 13 dropped the font-size audit as no SEO concern.
	"mobile_zoom_allowed": true, "mobile_font_size": true, "mobile_tap_targets": true,
	"html_lang": true, "charset_meta": true, "empty_links": true, "aria_landmarks": true,
	// E-E-A-T pages: quality rater guidelines, not a technical requirement.
	"eeat_copyright": true, "eeat_about_page": true, "eeat_contact_page": true,
	"eeat_privacy_policy": true, "eeat_terms": true,
	// Social tags are for social networks, not Google Search.
	"og_title": true, "og_description": true, "og_image": true, "og_url": true, "og_type": true,
	"og_site_name": true, "og_locale": true, "twitter_card": true, "twitter_title": true,
	"twitter_description": true, "twitter_image": true, "twitter_site": true,
	// Security headers besides HTTPS/HSTS: security, not ranking.
	"security_xcto": true, "security_xfo": true, "security_csp": true, "security_referrer": true,
	"security_permissions": true, "security_server_disclosure": true,
	// Links: counts and noopener are heuristics; broken outbound links do not
	// hurt the linking page in Google.
	"internal_links_count": true, "external_links_rel": true, "broken_external_links": true,
	// Structured data: duplicate types are allowed.
	"jsonld_duplicate_types": true,
	// Performance: Google measures Core Web Vitals, not sizes or file counts.
	"page_size": true, "html_size": true, "js_file_count": true, "css_file_count": true, "total_requests": true,
	// Analytics: tool inventory and tag hygiene, no Google requirement.
	"analytics_detected": true, "analytics_duplicate_tag": true, "analytics_async": true,
}

// BasisOf returns the basis of a rule.
func BasisOf(key string, category Category) RuleBasis {
	if category == CategoryGEO || category == CategoryAgentReadiness {
		return RuleBasisAI
	}
	if category == CategoryBing {
		return RuleBasisBing
	}
	if ruleOfThumbKeys[key] && searchConsoleReports[key] == "" {
		return RuleBasisRuleOfThumb
	}
	return RuleBasisGoogle
}

func (b RuleBasis) Label() string {
	switch b {
	case RuleBasisGoogle:
		return "Google"
	case RuleBasisRuleOfThumb:
		return "SEO rule of thumb"
	case RuleBasisAI:
		return "AI search (GEO)"
	case RuleBasisBing:
		return "Bing"
	default:
		return string(b)
	}
}

// ScoreWeight is the factor applied to a rule's severity weight in the SEO score.
func (b RuleBasis) ScoreWeight() float64 {
	switch b {
	case RuleBasisRuleOfThumb:
		return ruleOfThumbBasisWeight
	case RuleBasisBing:
		return bingBasisWeight
	}
	return googleBasisWeight
}
