package pagespeed_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/pagespeed"
)

const fieldResponse = `{
 "loadingExperience": {"metrics": {
  "LARGEST_CONTENTFUL_PAINT_MS": {"percentile": 2100, "category": "FAST"},
  "INTERACTION_TO_NEXT_PAINT": {"percentile": 350, "category": "AVERAGE"},
  "CUMULATIVE_LAYOUT_SHIFT_SCORE": {"percentile": 30, "category": "SLOW"}}},
 "lighthouseResult": {"categories": {"performance": {"score": 0.82}},
  "audits": {"largest-contentful-paint": {"numericValue": 3000}, "cumulative-layout-shift": {"numericValue": 0.05},
   "odd-audit": {"score": null, "details": {"items": [{"node": "text instead of object"}]}},
   "target-size": {"score": 1, "details": {"type": "table", "items": []}}}}
}`

func TestClient_ParsesFieldData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("key") != "test-key" || request.URL.Query().Get("strategy") != "mobile" {
			t.Errorf("unexpected query %s", request.URL.RawQuery)
		}
		writer.Write([]byte(fieldResponse))
	}))
	defer server.Close()

	result, err := pagespeed.NewClient("test-key", server.URL).Run(context.Background(), "https://example.com/")
	if err != nil {
		t.Fatal(err)
	}
	if result.TargetSize == nil || result.TargetSize.Score != 1 {
		t.Errorf("target-size not parsed: %+v", result.TargetSize)
	}
	if result.FieldScope != "url" || result.LCP.Value != 2100 || !result.LCP.Field || result.INP.Value != 350 || result.CLS.Value != 0.3 {
		t.Errorf("unexpected result %+v lcp=%+v inp=%+v cls=%+v", result, result.LCP, result.INP, result.CLS)
	}
}

func TestClient_LabFallbackAndRedaction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(`{"lighthouseResult":{"audits":{"largest-contentful-paint":{"numericValue":4200},"cumulative-layout-shift":{"numericValue":0.02}}}}`))
	}))
	result, err := pagespeed.NewClient("k", server.URL).Run(context.Background(), "https://example.com/")
	server.Close()
	if err != nil || result.FieldScope != "" || result.LCP.Field || result.LCP.Value != 4200 || result.INP != nil {
		t.Fatalf("lab fallback: %+v %v", result, err)
	}

	_, err = pagespeed.NewClient("secret-key-123", "http://127.0.0.1:1").Run(context.Background(), "https://example.com/")
	if err == nil || strings.Contains(err.Error(), "secret-key-123") {
		t.Errorf("error must not contain the API key: %v", err)
	}
}

func request(remote, forwarded string) *http.Request {
	r := httptest.NewRequest("POST", "/api/crawl", nil)
	r.RemoteAddr = remote + ":5555"
	if forwarded != "" {
		r.Header.Set("X-Forwarded-For", forwarded)
	}
	return r
}

func TestGate_LimitsExternalClientsOnly(t *testing.T) {
	gate := pagespeed.NewGate(true, 3, []string{"10.10.0.0/24"}, []string{"home.example"})
	gate.SetResolver(func(host string) ([]net.IP, error) { return []net.IP{net.ParseIP("203.0.113.7")}, nil })
	day := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	gate.SetClock(func() time.Time { return day })

	for i := 0; i < 10; i++ {
		if !gate.Allow(request("172.17.0.1", "10.10.0.20")) {
			t.Fatal("LAN client must be unlimited")
		}
		if !gate.Allow(request("172.17.0.1", "203.0.113.7")) {
			t.Fatal("own DynDNS address must be unlimited")
		}
	}
	external := request("172.17.0.1", "198.51.100.9")
	for i := 0; i < 3; i++ {
		if !gate.Allow(external) {
			t.Fatalf("external request %d should be allowed", i+1)
		}
	}
	if gate.Allow(external) {
		t.Error("4th external request on the same day must be refused")
	}
	// A spoofed first X-Forwarded-For entry is ignored: the proxy appends the real address.
	if gate.Allow(request("172.17.0.1", "10.10.0.20, 198.51.100.9")) {
		t.Error("spoofed LAN address in X-Forwarded-For must not bypass the limit")
	}
	day = day.Add(24 * time.Hour)
	if !gate.Allow(external) {
		t.Error("budget must reset the next day")
	}
}

func TestGate_DisabledWithoutKey(t *testing.T) {
	if pagespeed.NewGate(false, -1, nil, nil).Allow(request("127.0.0.1", "")) {
		t.Error("gate without API key must never allow PageSpeed")
	}
	var nilGate *pagespeed.Gate
	if nilGate.Allow(request("127.0.0.1", "")) {
		t.Error("nil gate must not allow")
	}
}
