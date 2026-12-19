package links

import (
	"fmt"
	"sort"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// IndexFileLinkChecker reports internal links to a directory's default
// document (/index.html, /index.php, ...). The crawler audits them as the
// directory URL, but search engines see two URLs for the same page.
// It emits one finding per index URL (not per linking page), with the index
// URL as affected URL, so a site-wide menu link ("HOME" -> index.html) shows
// up once in "Links That Need Changes" together with the fix.
type IndexFileLinkChecker struct{}

const maxLinkingPagesListed = 15

func (c *IndexFileLinkChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	linkingPages := map[string][]string{} // index URL -> pages linking to it
	anchorTexts := map[string]string{}    // index URL -> link text
	for _, page := range result.Pages {
		seen := map[string]bool{}
		for _, link := range page.InternalLinks {
			target := strings.SplitN(link.URL, "#", 2)[0]
			if !crawler.IsDirectoryIndexURL(target) || seen[target] {
				continue
			}
			seen[target] = true
			linkingPages[target] = append(linkingPages[target], page.URL)
			if _, ok := anchorTexts[target]; !ok && link.AnchorText != "" {
				anchorTexts[target] = strings.TrimSpace(link.AnchorText)
			}
		}
	}

	if len(linkingPages) == 0 {
		rule := valueobject.NewAuditRule("links_index_file", valueobject.CategoryLinks, valueobject.SeverityLow)
		rule.Pass("No internal links point to index files")
		return []valueobject.AuditRule{rule}
	}

	canonicals := map[string]string{}
	for _, page := range result.Pages {
		if page.Document != nil {
			if href, ok := page.Document.Find(`link[rel="canonical"]`).First().Attr("href"); ok {
				canonicals[strings.TrimSuffix(page.URL, "/")] = strings.TrimSpace(href)
			}
		}
	}

	targets := make([]string, 0, len(linkingPages))
	for target := range linkingPages {
		targets = append(targets, target)
	}
	sort.Strings(targets)

	rules := make([]valueobject.AuditRule, 0, len(targets))
	for _, target := range targets {
		directory := crawler.DirectoryIndexURL(target)
		pages := linkingPages[target]
		sort.Strings(pages)
		file := target[strings.LastIndex(target, "/")+1:]

		rule := valueobject.NewAuditRule("links_index_file", valueobject.CategoryLinks, valueobject.SeverityLow)
		rule.AffectedURL = target

		canonicalNote := "The page has no canonical pointing to " + directory + ", so Google may index both URLs."
		if canonical, ok := canonicals[strings.TrimSuffix(directory, "/")]; ok &&
			strings.TrimSuffix(canonical, "/") == strings.TrimSuffix(directory, "/") {
			canonicalNote = "The canonical already points to " + canonical + ", so Google consolidates both URLs; the steps remove the second URL completely."
		}

		anchor := ""
		if text := anchorTexts[target]; text != "" {
			anchor = fmt.Sprintf(" (link text \"%s\")", text)
		}
		rule.Warn(
			fmt.Sprintf("Google sees %s and %s as two URLs for the same page: %d page(s) link to %s", target, directory, len(pages), file),
			fmt.Sprintf("1) Change href=\"%s\" to href=\"%s\"%s on the linking pages, e.g. in the shared navigation. "+
				"2) Redirect %s permanently (301) to %s, Apache: RewriteCond %%{THE_REQUEST} \\s/(.*/)?(index|default)\\.(html?|php)[\\s?] and RewriteRule ^/?(.*/)?(index|default)\\.(html?|php)$ /$1 [R=301,L] (nginx in the details). "+
				"3) Keep a canonical to %s on the page. %s",
				file, directoryPath(directory), anchor, file, directory, directory, canonicalNote),
		)

		details := []string{fmt.Sprintf("Linked from %d page(s):", len(pages))}
		for index, page := range pages {
			if index == maxLinkingPagesListed {
				details = append(details, fmt.Sprintf("… and %d more", len(pages)-maxLinkingPagesListed))
				break
			}
			details = append(details, "  "+page)
		}
		details = append(details,
			"Apache (.htaccess or vhost):",
			"  RewriteEngine On",
			`  RewriteCond %{THE_REQUEST} \s/(.*/)?(index|default)\.(html?|php)[\s?]`,
			`  RewriteRule ^/?(.*/)?(index|default)\.(html?|php)$ /$1 [R=301,L]`,
			"nginx:",
			`  if ($request_uri ~ "^(.*/)(index|default)\.(html?|php)(\?.*)?$") { return 301 $1$4; }`,
			"(THE_REQUEST / $request_uri match only what the browser asked for, so the internal DirectoryIndex lookup does not loop.)",
		)
		rule.WithDetails(strings.Join(details, "\n"))
		rules = append(rules, rule)
	}
	return rules
}

// directoryPath returns the path part of a directory URL ("/" or "/blog/").
func directoryPath(directoryURL string) string {
	if index := strings.Index(directoryURL, "://"); index >= 0 {
		rest := directoryURL[index+3:]
		if slash := strings.Index(rest, "/"); slash >= 0 {
			return rest[slash:]
		}
	}
	return "/"
}
