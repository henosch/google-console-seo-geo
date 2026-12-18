package geo

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// AuthorEntityChecker verifies that article markup names its author as a
// structured entity (Person/Organization with a name), ideally linked to a
// profile via url or sameAs. Search engines and AI answer engines use this to
// attribute content and judge source authority.
type AuthorEntityChecker struct{}

var articleTypes = map[string]bool{
	"article": true, "blogposting": true, "newsarticle": true, "techarticle": true,
	"scholarlyarticle": true, "report": true, "liveblogposting": true,
}

func (c *AuthorEntityChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("geo_schema_author_entity", valueobject.CategoryGEO, valueobject.SeverityMedium)

	articles, withAuthor, withProfile := 0, 0, 0
	var missingAuthor []string
	for _, page := range result.Pages {
		if page.Document == nil {
			continue
		}
		for _, node := range jsonLDNodes(page.Document) {
			if !hasArticleType(node) {
				continue
			}
			articles++
			named, linked := authorQuality(node["author"])
			if named {
				withAuthor++
			} else if len(missingAuthor) < 20 {
				missingAuthor = append(missingAuthor, page.URL)
			}
			if linked {
				withProfile++
			}
		}
	}

	switch {
	case articles == 0:
		rule.Skip("No Article/BlogPosting structured data found")
	case withAuthor < articles:
		rule.Warn(
			fmt.Sprintf("%d of %d article schemas have no author entity with a name", articles-withAuthor, articles),
			`Set "author" to an object, e.g. {"@type": "Person", "name": "Jane Doe", "url": "https://example.com/team/jane", "sameAs": ["https://www.linkedin.com/in/janedoe"]}. A plain string or missing author gives no attributable entity.`,
		)
		rule.WithDetails(strings.Join(missingAuthor, "\n"))
	case withProfile == 0:
		rule.Warn(
			"Article authors are named but not linked to a profile",
			`Add "url" (author page on your site) and/or "sameAs" (LinkedIn, Wikipedia, ORCID, …) to the author object so the person can be identified as an entity.`,
		)
	default:
		rule.Pass(fmt.Sprintf("%d of %d article schemas name an author entity, %d with a profile link", withAuthor, articles, withProfile))
	}
	return []valueobject.AuditRule{rule}
}

// jsonLDNodes returns all top-level and @graph objects of a page's JSON-LD blocks.
func jsonLDNodes(document *goquery.Document) []map[string]interface{} {
	var nodes []map[string]interface{}
	document.Find(`script[type="application/ld+json"]`).Each(func(_ int, selection *goquery.Selection) {
		var parsed interface{}
		if json.Unmarshal([]byte(strings.TrimSpace(selection.Text())), &parsed) != nil {
			return
		}
		var collect func(value interface{})
		collect = func(value interface{}) {
			switch typed := value.(type) {
			case []interface{}:
				for _, item := range typed {
					collect(item)
				}
			case map[string]interface{}:
				nodes = append(nodes, typed)
				if graph, ok := typed["@graph"]; ok {
					collect(graph)
				}
			}
		}
		collect(parsed)
	})
	return nodes
}

func hasArticleType(node map[string]interface{}) bool {
	switch typed := node["@type"].(type) {
	case string:
		return articleTypes[strings.ToLower(typed)]
	case []interface{}:
		for _, item := range typed {
			if name, ok := item.(string); ok && articleTypes[strings.ToLower(name)] {
				return true
			}
		}
	}
	return false
}

// authorQuality reports whether any author is a typed entity with a name, and
// whether any author links to a profile (url or sameAs).
func authorQuality(author interface{}) (named bool, linked bool) {
	switch typed := author.(type) {
	case []interface{}:
		for _, item := range typed {
			itemNamed, itemLinked := authorQuality(item)
			named = named || itemNamed
			linked = linked || itemLinked
		}
	case map[string]interface{}:
		name, _ := typed["name"].(string)
		_, hasType := typed["@type"]
		_, hasID := typed["@id"] // reference to a Person node elsewhere in @graph
		named = (hasType && strings.TrimSpace(name) != "") || hasID
		_, hasURL := typed["url"]
		_, hasSameAs := typed["sameAs"]
		linked = hasURL || hasSameAs || hasID
	}
	return named, linked
}
