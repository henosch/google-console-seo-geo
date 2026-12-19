package crawler

import (
	"encoding/json"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// JSONLDNodes returns every object of a page's JSON-LD blocks, including
// array items and @graph members. Invalid blocks are ignored.
func JSONLDNodes(document *goquery.Document) []map[string]interface{} {
	if document == nil {
		return nil
	}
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

// JSONLDTypes returns the @type values of a node (string or array).
func JSONLDTypes(node map[string]interface{}) []string {
	switch typed := node["@type"].(type) {
	case string:
		return []string{typed}
	case []interface{}:
		var types []string
		for _, item := range typed {
			if name, ok := item.(string); ok {
				types = append(types, name)
			}
		}
		return types
	}
	return nil
}

// RobotsDirectives returns the lower-cased directives that apply to the named
// crawler ("googlebot", "bingbot"): the generic robots meta tag, the
// crawler-specific meta tag and the X-Robots-Tag header (also when it is
// prefixed with the crawler name).
func RobotsDirectives(page PageData, crawlerName string) []string {
	var directives []string
	add := func(content string) {
		for _, part := range strings.Split(strings.ToLower(content), ",") {
			if part = strings.TrimSpace(part); part != "" {
				directives = append(directives, part)
			}
		}
	}
	if page.Document != nil {
		page.Document.Find(`meta[name]`).Each(func(_ int, selection *goquery.Selection) {
			name := strings.ToLower(selection.AttrOr("name", ""))
			if name == "robots" || name == crawlerName {
				add(selection.AttrOr("content", ""))
			}
		})
	}
	if page.Headers != nil {
		for _, value := range page.Headers.Values("X-Robots-Tag") {
			lower := strings.ToLower(value)
			if prefix, rest, found := strings.Cut(lower, ":"); found && !strings.Contains(prefix, "-") && !strings.Contains(prefix, " ") && prefix != "max-snippet" && prefix != "max-image-preview" && prefix != "max-video-preview" && prefix != "unavailable_after" {
				if prefix != crawlerName {
					continue
				}
				lower = rest
			}
			add(lower)
		}
	}
	return directives
}
