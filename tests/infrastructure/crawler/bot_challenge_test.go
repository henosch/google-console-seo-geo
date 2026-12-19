package crawler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

// A Cloudflare captcha (403 + cf-mitigated: challenge) is not a broken link.
func TestURLStatusCache_BotChallengeIsNotBroken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/challenge":
			writer.Header().Set("cf-mitigated", "challenge")
			writer.WriteHeader(http.StatusForbidden)
		case "/forbidden":
			writer.WriteHeader(http.StatusForbidden)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	cache := crawler.NewURLStatusCache()
	if result := cache.Check(server.URL + "/challenge"); !result.BotChallenge || result.StatusCode != 403 {
		t.Errorf("challenge: want BotChallenge with 403, got %+v", result)
	}
	if result := cache.Check(server.URL + "/forbidden"); result.BotChallenge {
		t.Errorf("a plain 403 must stay a real error, got %+v", result)
	}
	if result := cache.Check(server.URL + "/missing"); result.BotChallenge || result.StatusCode != 404 {
		t.Errorf("404: want plain 404, got %+v", result)
	}
}
