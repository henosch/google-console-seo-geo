package api

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// FrontOptions configures the single public entry point of the Docker image.
type FrontOptions struct {
	// BasePath is the public subpath, e.g. "/seo"; "" or "/" for the root.
	BasePath string
	// WebURL is the internal address of the web UI (Astro). Empty = API only.
	WebURL string
	// TrustProxy keeps X-Forwarded-For and similar headers. Only enable it
	// behind a reverse proxy that sets them; otherwise clients could fake
	// their IP address (rate limit, PageSpeed budget).
	TrustProxy bool
}

var clientIPHeaders = []string{"X-Forwarded-For", "X-Real-IP", "True-Client-IP", "Forwarded"}

// NewFrontHandler serves the API under /api and <base>/api and passes every
// other request to the web UI, so one port serves the whole app without a
// reverse proxy.
func NewFrontHandler(apiHandler http.Handler, options FrontOptions) (http.Handler, error) {
	base := NormalizeBasePath(options.BasePath)

	var web http.Handler
	if options.WebURL != "" {
		target, err := url.Parse(options.WebURL)
		if err != nil {
			return nil, err
		}
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.FlushInterval = -1
		proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, err error) {
			log.Printf("web UI unavailable: %v", err)
			http.Error(writer, "The web UI is starting, please reload in a few seconds.", http.StatusBadGateway)
		}
		web = proxy
	}

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if !options.TrustProxy {
			for _, header := range clientIPHeaders {
				request.Header.Del(header)
			}
		}

		path := request.URL.Path
		if base != "" && isAPIPath(strings.TrimPrefix(path, base)) && strings.HasPrefix(path, base+"/") {
			stripped := request.Clone(request.Context())
			stripped.URL.Path = strings.TrimPrefix(path, base)
			stripped.URL.RawPath = ""
			apiHandler.ServeHTTP(writer, stripped)
			return
		}
		if isAPIPath(path) {
			apiHandler.ServeHTTP(writer, request)
			return
		}
		if web == nil {
			http.NotFound(writer, request)
			return
		}
		if base != "" && (path == "/" || path == base) {
			http.Redirect(writer, request, base+"/", http.StatusFound)
			return
		}
		web.ServeHTTP(writer, request)
	}), nil
}

// NormalizeBasePath turns "seo/", "/seo" or "/seo/" into "/seo" and "/" into "".
func NormalizeBasePath(base string) string {
	base = strings.Trim(strings.TrimSpace(base), "/")
	if base == "" {
		return ""
	}
	return "/" + base
}

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}
