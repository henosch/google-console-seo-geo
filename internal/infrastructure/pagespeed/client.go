// Package pagespeed queries the PageSpeed Insights API for Core Web Vitals
// (real-user field data from the Chrome UX Report, with Lighthouse lab values
// as fallback). It is optional: without PAGESPEED_API_KEY nothing is queried
// and the Core Web Vitals rules are skipped.
package pagespeed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const endpoint = "https://www.googleapis.com/pagespeedonline/v5/runPagespeed"

// Client calls the PageSpeed Insights API. A nil *Client is valid and
// reports ErrDisabled.
type Client struct {
	apiKey     string
	httpClient *http.Client
	endpoint   string
}

var ErrDisabled = errors.New("pagespeed: no API key configured")

// NewClientFromEnv returns a client if PAGESPEED_API_KEY is set, else nil.
func NewClientFromEnv() *Client {
	key := strings.TrimSpace(os.Getenv("PAGESPEED_API_KEY"))
	if key == "" {
		return nil
	}
	return NewClient(key, endpoint)
}

// NewClient is exported for tests (custom endpoint).
func NewClient(apiKey, apiEndpoint string) *Client {
	return &Client{apiKey: apiKey, endpoint: apiEndpoint, httpClient: &http.Client{Timeout: 120 * time.Second}}
}

// Metric is one Core Web Vital. Value is milliseconds for LCP/INP and the
// unitless score for CLS. Field is true for real-user data (CrUX).
type Metric struct {
	Value    float64
	Field    bool
	Category string // FAST, AVERAGE, SLOW (field data only)
}

// Result holds the Core Web Vitals of one URL (mobile).
type Result struct {
	URL              string
	LCP, INP, CLS    *Metric
	FieldScope       string // "url", "origin" or "" (lab only)
	PerformanceScore float64
	// TargetSize is the Lighthouse accessibility audit "target-size" (tap
	// targets at least 24x24 px): nil if not reported.
	TargetSize *Audit
}

// Audit is a Lighthouse audit result (score 0..1) with the failing items.
type Audit struct {
	Score float64
	Items []string
}

type apiMetric struct {
	Percentile float64 `json:"percentile"`
	Category   string  `json:"category"`
}

type apiExperience struct {
	Metrics map[string]apiMetric `json:"metrics"`
}

type apiResponse struct {
	LoadingExperience       *apiExperience `json:"loadingExperience"`
	OriginLoadingExperience *apiExperience `json:"originLoadingExperience"`
	LighthouseResult        struct {
		Categories struct {
			Performance struct {
				Score float64 `json:"score"`
			} `json:"performance"`
		} `json:"categories"`
		Audits map[string]struct {
			NumericValue float64 `json:"numericValue"`
			// score and details differ in shape between audits: decoded lazily.
			Score   json.RawMessage `json:"score"`
			Details json.RawMessage `json:"details"`
		} `json:"audits"`
	} `json:"lighthouseResult"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Run analyzes pageURL with the mobile strategy (Google indexes mobile-first).
func (c *Client) Run(ctx context.Context, pageURL string) (*Result, error) {
	if c == nil {
		return nil, ErrDisabled
	}
	query := url.Values{}
	query.Set("url", pageURL)
	query.Set("strategy", "mobile")
	query.Add("category", "performance")
	query.Add("category", "accessibility")
	query.Set("key", c.apiKey)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, c.redact(err)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, c.redact(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return nil, c.redact(err)
	}

	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("pagespeed: HTTP %d, unreadable response", response.StatusCode)
	}
	if parsed.Error != nil || response.StatusCode != http.StatusOK {
		message := ""
		if parsed.Error != nil {
			message = parsed.Error.Message
		}
		return nil, c.redact(fmt.Errorf("pagespeed: HTTP %d: %s", response.StatusCode, message))
	}
	return toResult(pageURL, parsed), nil
}

func toResult(pageURL string, parsed apiResponse) *Result {
	result := &Result{URL: pageURL, PerformanceScore: parsed.LighthouseResult.Categories.Performance.Score * 100}

	experience := parsed.LoadingExperience
	result.FieldScope = "url"
	if experience == nil || len(experience.Metrics) == 0 {
		experience = parsed.OriginLoadingExperience
		result.FieldScope = "origin"
	}
	if experience != nil && len(experience.Metrics) > 0 {
		if metric, ok := experience.Metrics["LARGEST_CONTENTFUL_PAINT_MS"]; ok {
			result.LCP = &Metric{Value: metric.Percentile, Field: true, Category: metric.Category}
		}
		if metric, ok := experience.Metrics["INTERACTION_TO_NEXT_PAINT"]; ok {
			result.INP = &Metric{Value: metric.Percentile, Field: true, Category: metric.Category}
		}
		if metric, ok := experience.Metrics["CUMULATIVE_LAYOUT_SHIFT_SCORE"]; ok {
			// CrUX reports CLS multiplied by 100.
			result.CLS = &Metric{Value: metric.Percentile / 100, Field: true, Category: metric.Category}
		}
	} else {
		result.FieldScope = ""
	}

	// Lab fallback (Lighthouse); INP has no lab equivalent.
	audits := parsed.LighthouseResult.Audits
	if result.LCP == nil {
		if audit, ok := audits["largest-contentful-paint"]; ok {
			result.LCP = &Metric{Value: audit.NumericValue}
		}
	}
	if result.CLS == nil {
		if audit, ok := audits["cumulative-layout-shift"]; ok {
			result.CLS = &Metric{Value: audit.NumericValue}
		}
	}
	if audit, ok := audits["target-size"]; ok {
		var score float64
		if json.Unmarshal(audit.Score, &score) == nil {
			targetSize := &Audit{Score: score}
			var details struct {
				Items []struct {
					Node struct {
						Snippet string `json:"snippet"`
					} `json:"node"`
				} `json:"items"`
			}
			if json.Unmarshal(audit.Details, &details) == nil {
				for _, item := range details.Items {
					if snippet := strings.TrimSpace(item.Node.Snippet); snippet != "" && len(targetSize.Items) < 15 {
						targetSize.Items = append(targetSize.Items, snippet)
					}
				}
			}
			result.TargetSize = targetSize
		}
	}
	return result
}

// redact removes the API key from error texts (URLs in net/http errors).
func (c *Client) redact(err error) error {
	if err == nil || c.apiKey == "" {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), c.apiKey, "***"))
}
