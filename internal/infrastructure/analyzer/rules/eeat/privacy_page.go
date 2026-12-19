package eeat

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// privacyTerms matches "privacy policy" in the languages the crawler supports.
var privacyTerms = regexp.MustCompile(`(?i)(privacy|privacidad|privacidade|confidentialit|protection des donn|datenschutz|dsgvo|gdpr|rgpd|informativa)`)

// imprintPath matches legal-notice pages, which in Germany often contain the
// privacy policy as well ("Impressum & Datenschutz").
var imprintPath = regexp.MustCompile(`(?i)(impressum|imprint|legal|mentions-legales|aviso-legal|note-legali|colofon)`)

var personalDataTerms = []string{
	"personenbezogen", "personal data", "personal information", "données personnelles",
	"datos personales", "dados pessoais", "dati personali", "dsgvo", "gdpr",
}

// FindPrivacyPolicyPage returns the crawled page that holds the privacy
// policy, and how it was recognized, or nil. It checks, in this order:
// the URL path (/privacy, /datenschutz, ...), a page heading
// ("Impressum & Datenschutz"), the text of internal links pointing to a
// crawled page ("Datenschutz" -> /impressum.html#datenschutz) and finally a
// legal-notice page (/impressum) whose text covers personal data.
func FindPrivacyPolicyPage(pages []crawler.PageData) (*crawler.PageData, string) {
	byURL := make(map[string]int, len(pages))
	for index := range pages {
		byURL[withoutFragment(pages[index].URL)] = index
		if parsed, err := url.Parse(pages[index].URL); err == nil && privacyTerms.MatchString(parsed.Path) {
			return &pages[index], "URL"
		}
	}

	for index := range pages {
		if pages[index].Document == nil {
			continue
		}
		found := false
		pages[index].Document.Find("h1, h2, h3").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
			found = privacyTerms.MatchString(heading.Text())
			return !found
		})
		if found {
			return &pages[index], "heading"
		}
	}

	for index := range pages {
		for _, link := range pages[index].InternalLinks {
			if !privacyTerms.MatchString(link.AnchorText) {
				continue
			}
			target := withoutFragment(link.URL)
			if targetIndex, ok := byURL[target]; ok {
				return &pages[targetIndex], "link text"
			}
			if targetIndex, ok := byURL[crawler.DirectoryIndexURL(target)]; ok {
				return &pages[targetIndex], "link text"
			}
		}
	}

	for index := range pages {
		parsed, err := url.Parse(pages[index].URL)
		if err != nil || !imprintPath.MatchString(parsed.Path) {
			continue
		}
		text := strings.ToLower(pages[index].BodyText)
		if !privacyTerms.MatchString(text) {
			continue
		}
		for _, term := range personalDataTerms {
			if strings.Contains(text, term) {
				return &pages[index], "legal notice"
			}
		}
	}
	return nil, ""
}

func withoutFragment(rawURL string) string {
	if cut := strings.IndexByte(rawURL, '#'); cut >= 0 {
		return rawURL[:cut]
	}
	return rawURL
}
