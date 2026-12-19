package valueobject

// searchConsoleReports maps rules to the Google Search Console report (and
// reason) that shows the same problem. The crawler has no access to Search
// Console; these rules find the causes before Google reports them. Mapped
// rules are Google rules and weigh more in the SEO score.
var searchConsoleReports = map[string]string{
	// Page indexing report ("Why pages aren't indexed").
	"http_status_ok":          "Page indexing · Not found (404) / Server error (5xx)",
	"broken_internal_links":   "Page indexing · Not found (404)",
	"soft_404":                "Page indexing · Soft 404",
	"meta_robots_noindex":     "Page indexing · Excluded by 'noindex' tag",
	"sitemap_noindex_urls":    "Page indexing · Submitted URL marked 'noindex'",
	"sitemap_robots_conflict": "Page indexing · Blocked by robots.txt",
	"sitemap_broken_urls":     "Page indexing · Submitted URL not found (404)",
	"sitemap_redirect_urls":   "Page indexing · Page with redirect",
	"temporary_redirects":     "Page indexing · Page with redirect",
	"redirect_chains":         "Page indexing · Redirect error",
	"canonical_exists":        "Page indexing · Duplicate without user-selected canonical",
	"canonical_conflict":      "Page indexing · Duplicate, Google chose different canonical than user",
	"canonical_self_ref":      "Page indexing · Alternate page with proper canonical tag",
	"duplicate_content_body":  "Page indexing · Duplicate without user-selected canonical",
	"links_index_file":        "Page indexing · Duplicate without user-selected canonical",
	// Sitemaps report and robots.txt report (Settings).
	"sitemap_exists":    "Sitemaps · Couldn't fetch",
	"sitemap_valid_xml": "Sitemaps · Sitemap could not be read",
	"sitemap_size":      "Sitemaps · Sitemap is too large",
	"robots_txt_syntax": "Settings · robots.txt report",
	// Experience reports.
	"cwv_lcp":       "Core Web Vitals · LCP issue (mobile)",
	"cwv_inp":       "Core Web Vitals · INP issue (mobile)",
	"cwv_cls":       "Core Web Vitals · CLS issue (mobile)",
	"uses_https":    "HTTPS · HTTP pages",
	"mixed_content": "HTTPS · Insecure content",
	// Enhancements (rich results).
	"jsonld_valid":               "Enhancements · Unparsable structured data",
	"jsonld_required_properties": "Enhancements · Missing field (rich result invalid)",
	"jsonld_breadcrumb":          "Enhancements · Breadcrumbs",
	"jsonld_aggregate_rating":    "Enhancements · Review snippets",
}

// SearchConsoleReport returns the Search Console report that shows the
// problem found by the rule, or "".
func SearchConsoleReport(key string) string {
	return searchConsoleReports[key]
}

// SearchConsoleKeys returns every rule key mapped to a Search Console report.
func SearchConsoleKeys() []string {
	keys := make([]string, 0, len(searchConsoleReports))
	for key := range searchConsoleReports {
		keys = append(keys, key)
	}
	return keys
}
