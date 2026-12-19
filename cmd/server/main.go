package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/henosch/google-console-seo-geo/internal/api"
	"github.com/henosch/google-console-seo-geo/internal/application/usecase"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/analyzer"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/crawler"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/pagespeed"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/persistence/sqlite"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/queue"
)

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	api.Version = version
	log.Printf("google-console-seo-geo %s", version)

	// DB_PATH lets Docker keep the job history in a volume (default: ./data.db).
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data.db"
	}
	database, err := sqlite.NewConnection(dbPath)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := sqlite.RunMigrations(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	crawlJobRepo := sqlite.NewCrawlJobRepository(database)
	pageAuditRepo := sqlite.NewPageAuditRepository(database)

	siteAnalyzer := analyzer.NewSiteAnalyzer()
	siteCrawler := crawler.NewSiteCrawler()

	progressBroker := queue.NewProgressBroker()
	workerPool := queue.NewWorkerPool(envInt("CRAWL_WORKERS", 3), crawlJobRepo, pageAuditRepo, siteCrawler, siteAnalyzer, progressBroker)

	// Optional PageSpeed Insights (Core Web Vitals); see config/default.env.
	pageSpeedClient := pagespeed.NewClientFromEnv()
	workerPool.WithPageSpeed(pageSpeedClient)
	pageSpeedGate := pagespeed.NewGateFromEnv(pageSpeedClient != nil)
	if pageSpeedClient != nil {
		log.Printf("PageSpeed Insights enabled")
	}

	startCrawl := usecase.NewStartCrawlUseCase(crawlJobRepo, workerPool)
	getReport := usecase.NewGetReportUseCase(crawlJobRepo, pageAuditRepo)
	getProgress := usecase.NewGetProgressUseCase(progressBroker)

	api.RateLimitPerMinute = envInt("API_RATE_LIMIT", api.RateLimitPerMinute)
	router := api.NewRouter(startCrawl, getReport, getProgress, pageSpeedGate)

	// One public port for API and web UI (WEB_URL = internal Astro server, set
	// by the Docker entrypoint). Without WEB_URL only the API is served.
	handler, err := api.NewFrontHandler(router, api.FrontOptions{
		BasePath:   os.Getenv("BASE_PATH"),
		WebURL:     os.Getenv("WEB_URL"),
		TrustProxy: envBool("TRUST_PROXY"),
	})
	if err != nil {
		log.Fatalf("invalid WEB_URL: %v", err)
	}

	// PORT (Docker image default 9911, see config/default.env); 8080 in local development.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tlsOptions := api.TLSOptions{
		CertFile:        os.Getenv("TLS_CERT_FILE"),
		KeyFile:         os.Getenv("TLS_KEY_FILE"),
		ACMEDomains:     splitList(os.Getenv("ACME_DOMAINS")),
		ACMEEmail:       os.Getenv("ACME_EMAIL"),
		ACMECacheDir:    os.Getenv("ACME_CACHE_DIR"),
		ACMEStaging:     envBool("ACME_STAGING"),
		PublicHTTPSPort: os.Getenv("PUBLIC_PORT"),
	}

	server := newServer(":"+port, handler)
	servers := []*http.Server{server}
	if tlsOptions.Enabled() {
		tlsConfig, httpHandler, err := api.NewTLS(tlsOptions)
		if err != nil {
			log.Fatalf("HTTPS: %v", err)
		}
		server.TLSConfig = tlsConfig
		go serve(server, "HTTPS", func() error { return server.ListenAndServeTLS("", "") })
		// Plain HTTP: redirect to HTTPS (and Let's Encrypt HTTP challenges).
		if httpPort := os.Getenv("HTTP_PORT"); httpPort != "" {
			redirect := newServer(":"+httpPort, httpHandler)
			servers = append(servers, redirect)
			go serve(redirect, "HTTP redirect", redirect.ListenAndServe)
		}
	} else {
		go serve(server, "HTTP", server.ListenAndServe)
	}
	// Plain HTTP on loopback for the web UI's server-side requests and the
	// health check, independent of certificates.
	if internalPort := os.Getenv("INTERNAL_PORT"); internalPort != "" {
		internal := newServer("127.0.0.1:"+internalPort, handler)
		servers = append(servers, internal)
		go serve(internal, "internal", internal.ListenAndServe)
	}

	workerPool.Start()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	workerPool.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("server forced to shutdown: %v", err)
		}
	}

	log.Println("server stopped")
}

// envInt reads a positive integer setting, or returns def.
func envInt(name string, def int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value <= 0 {
		return def
	}
	return value
}

// envBool reads a yes/no setting (true, 1, yes, on).
func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}
}

func serve(server *http.Server, name string, listen func() error) {
	log.Printf("%s server listening on %s", name, server.Addr)
	if err := listen(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("%s server failed: %v", name, err)
	}
}

func splitList(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
}
