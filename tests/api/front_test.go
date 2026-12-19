package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/henosch/google-console-seo-geo/internal/api"
)

func newFront(t *testing.T, trustProxy bool) (http.Handler, *string, *string) {
	t.Helper()
	var apiPath, apiForwarded string
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiPath, apiForwarded = r.URL.Path, r.Header.Get("X-Forwarded-For")
		_, _ = io.WriteString(w, "api")
	})
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "web "+r.URL.Path)
	}))
	t.Cleanup(web.Close)
	front, err := api.NewFrontHandler(apiHandler, api.FrontOptions{BasePath: "/seo/", WebURL: web.URL, TrustProxy: trustProxy})
	if err != nil {
		t.Fatal(err)
	}
	return front, &apiPath, &apiForwarded
}

func serve(handler http.Handler, path string, header map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	for key, value := range header {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestFront_RoutesAPIUnderBasePath(t *testing.T) {
	front, apiPath, _ := newFront(t, false)
	for _, path := range []string{"/seo/api/health", "/api/health"} {
		if body := serve(front, path, nil).Body.String(); body != "api" || *apiPath != "/api/health" {
			t.Errorf("%s: got body %q, api path %q", path, body, *apiPath)
		}
	}
}

func TestFront_PassesOtherPathsToWebUI(t *testing.T) {
	front, _, _ := newFront(t, false)
	if body := serve(front, "/seo/docs", nil).Body.String(); body != "web /seo/docs" {
		t.Errorf("got %q", body)
	}
	if body := serve(front, "/seo/apidocs", nil).Body.String(); body != "web /seo/apidocs" {
		t.Errorf("/seo/apidocs must not hit the API, got %q", body)
	}
	if recorder := serve(front, "/", nil); recorder.Code != http.StatusFound || recorder.Header().Get("Location") != "/seo/" {
		t.Errorf("root should redirect to /seo/, got %d %q", recorder.Code, recorder.Header().Get("Location"))
	}
}

func TestFront_DropsForwardedHeadersUnlessTrusted(t *testing.T) {
	front, _, forwarded := newFront(t, false)
	serve(front, "/api/health", map[string]string{"X-Forwarded-For": "127.0.0.1"})
	if *forwarded != "" {
		t.Errorf("untrusted X-Forwarded-For must be dropped, got %q", *forwarded)
	}
	trusted, _, forwardedTrusted := newFront(t, true)
	serve(trusted, "/api/health", map[string]string{"X-Forwarded-For": "203.0.113.9"})
	if *forwardedTrusted != "203.0.113.9" {
		t.Errorf("trusted X-Forwarded-For must be kept, got %q", *forwardedTrusted)
	}
}
