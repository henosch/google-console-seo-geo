package structured_data

import (
	"fmt"
	"sort"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// RichResultsChecker checks the properties Google requires for rich results
// (Search Central structured data docs). Missing required properties make
// the markup ineligible; for Article Google has no required properties, so
// missing recommended ones only warn.
type RichResultsChecker struct{}

type richResultSpec struct {
	required    [][]string // each entry: any one of these properties
	recommended []string
	feature     string
}

var localBusinessTypes = []string{"localbusiness", "restaurant", "store", "dentist", "physician", "hotel", "lodgingbusiness",
	"autorepair", "beautysalon", "barorpub", "cafeorcoffeeshop", "bakery", "legalservice", "attorney", "realestateagent",
	"medicalbusiness", "foodestablishment", "homeandconstructionbusiness", "professionalservice", "sportsactivitylocation"}

var richResultSpecs = map[string]richResultSpec{
	"product":     {feature: "Product snippets", required: [][]string{{"name"}, {"offers", "review", "aggregateRating"}}},
	"event":       {feature: "Event", required: [][]string{{"name"}, {"startDate"}, {"location"}}},
	"recipe":      {feature: "Recipe", required: [][]string{{"name"}, {"image"}}},
	"videoobject": {feature: "Video", required: [][]string{{"name"}, {"thumbnailUrl"}, {"uploadDate"}}},
	"jobposting": {feature: "Job posting", required: [][]string{{"title"}, {"description"}, {"datePosted"}, {"hiringOrganization"},
		{"jobLocation", "applicantLocationRequirements"}}},
	"localbusiness": {feature: "Local business", required: [][]string{{"name"}, {"address"}}},
	"article":       {feature: "Article", recommended: []string{"headline", "image", "datePublished", "author"}},
	"newsarticle":   {feature: "Article", recommended: []string{"headline", "image", "datePublished", "author"}},
	"blogposting":   {feature: "Article", recommended: []string{"headline", "image", "datePublished", "author"}},
}

func specFor(types []string) (string, richResultSpec, bool) {
	for _, schemaType := range types {
		lower := strings.ToLower(schemaType)
		if spec, ok := richResultSpecs[lower]; ok {
			return schemaType, spec, true
		}
		for _, business := range localBusinessTypes {
			if lower == business {
				return schemaType, richResultSpecs["localbusiness"], true
			}
		}
	}
	return "", richResultSpec{}, false
}

func hasProperty(node map[string]interface{}, property string) bool {
	value, ok := node[property]
	if !ok || value == nil {
		return false
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) != ""
	case []interface{}:
		return len(typed) > 0
	}
	return true
}

func (c *RichResultsChecker) Check(page crawler.PageData) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("jsonld_required_properties", valueobject.CategoryStructuredData, valueobject.SeverityHigh)
	rule.AffectedURL = page.URL

	var errors, warnings []string
	checked := 0
	for _, node := range crawler.JSONLDNodes(page.Document) {
		schemaType, spec, ok := specFor(crawler.JSONLDTypes(node))
		if !ok {
			continue
		}
		checked++
		var missing []string
		for _, alternatives := range spec.required {
			found := false
			for _, property := range alternatives {
				if hasProperty(node, property) {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, strings.Join(alternatives, " or "))
			}
		}
		if len(missing) > 0 {
			errors = append(errors, fmt.Sprintf("%s (%s): missing required %s", schemaType, spec.feature, strings.Join(missing, ", ")))
			continue
		}
		var missingRecommended []string
		for _, property := range spec.recommended {
			if !hasProperty(node, property) {
				missingRecommended = append(missingRecommended, property)
			}
		}
		if len(missingRecommended) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s (%s): missing recommended %s", schemaType, spec.feature, strings.Join(missingRecommended, ", ")))
		}
	}
	sort.Strings(errors)
	sort.Strings(warnings)

	switch {
	case checked == 0:
		rule.Skip("No structured data type with Google rich result requirements")
	case len(errors) > 0:
		rule.Fail(
			fmt.Sprintf("%d structured data item(s) miss properties Google requires for rich results", len(errors)),
			"Add the missing required properties (see Google's structured data docs for the type) and test the page with the Rich Results Test. Without them the item is not eligible for rich results.",
		)
		rule.WithDetails(strings.Join(append(errors, warnings...), "\n"))
	case len(warnings) > 0:
		rule.Warn(
			fmt.Sprintf("%d structured data item(s) miss recommended properties", len(warnings)),
			"Add the recommended properties (for Article: headline, image, datePublished, author) so Google can show richer results.",
		)
		rule.WithDetails(strings.Join(warnings, "\n"))
	default:
		rule.Pass(fmt.Sprintf("%d structured data item(s) have the properties Google requires", checked))
	}
	return []valueobject.AuditRule{rule}
}
