package handler_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/api/handler"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer"
)

// Every rule of the manifest must be selectable in the UI, i.e. listed by /api/rules.
func TestListRules_CoversEveryManifestRule(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler.NewRulesHandler().ListRules(recorder, httptest.NewRequest("GET", "/api/rules", nil))

	var response handler.RulesListResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	listed := map[string]bool{}
	for _, category := range response.Categories {
		for _, rule := range category.Rules {
			listed[rule.Key] = true
		}
	}
	for _, definition := range analyzer.AllRuleDefinitions() {
		if !listed[definition.Key] {
			t.Errorf("rule %q (category %s) is missing from /api/rules", definition.Key, definition.Category)
		}
	}
}
