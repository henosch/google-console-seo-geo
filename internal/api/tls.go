package api

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// TLSOptions selects how the public port speaks HTTPS.
type TLSOptions struct {
	// CertFile and KeyFile: an existing certificate (e.g. from certbot).
	// They are re-read when they change, so renewals need no restart.
	CertFile, KeyFile string
	// ACMEDomains: get and renew certificates from Let's Encrypt
	// automatically. Needs the public port 443 (or the HTTP port 80)
	// reachable from the internet for the given domains.
	ACMEDomains  []string
	ACMEEmail    string
	ACMECacheDir string
	ACMEStaging  bool
	// PublicHTTPSPort is the port browsers use for HTTPS ("443" = default,
	// left out of redirect URLs).
	PublicHTTPSPort string
}

// Enabled reports whether HTTPS is configured.
func (options TLSOptions) Enabled() bool {
	return len(options.ACMEDomains) > 0 || (options.CertFile != "" && options.KeyFile != "")
}

// NewTLS returns the TLS configuration for the public port and the handler
// for the plain HTTP port (redirect to HTTPS, plus ACME challenges).
func NewTLS(options TLSOptions) (*tls.Config, http.Handler, error) {
	redirect := httpsRedirect(options.PublicHTTPSPort)
	if len(options.ACMEDomains) > 0 {
		cacheDir := options.ACMECacheDir
		if cacheDir == "" {
			cacheDir = "acme"
		}
		manager := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(options.ACMEDomains...),
			Cache:      autocert.DirCache(cacheDir),
			Email:      options.ACMEEmail,
		}
		if options.ACMEStaging {
			manager.Client = &acme.Client{DirectoryURL: "https://acme-staging-v02.api.letsencrypt.org/directory"}
		}
		config := manager.TLSConfig()
		config.MinVersion = tls.VersionTLS12
		return config, manager.HTTPHandler(redirect), nil
	}
	if options.CertFile == "" || options.KeyFile == "" {
		return nil, nil, fmt.Errorf("no certificate configured")
	}
	reloader := &certReloader{certFile: options.CertFile, keyFile: options.KeyFile}
	if _, err := reloader.get(); err != nil {
		return nil, nil, err
	}
	config := &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return reloader.get()
		},
	}
	return config, redirect, nil
}

func httpsRedirect(publicPort string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		host := request.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		if publicPort != "" && publicPort != "443" {
			host += ":" + publicPort
		}
		http.Redirect(writer, request, "https://"+host+request.URL.RequestURI(), http.StatusMovedPermanently)
	})
}

// certReloader loads a certificate and reloads it when either file changes.
type certReloader struct {
	certFile, keyFile string
	mutex             sync.Mutex
	certificate       *tls.Certificate
	modified          time.Time
	checked           time.Time
}

func (reloader *certReloader) get() (*tls.Certificate, error) {
	reloader.mutex.Lock()
	defer reloader.mutex.Unlock()
	if reloader.certificate != nil && time.Since(reloader.checked) < time.Minute {
		return reloader.certificate, nil
	}
	reloader.checked = time.Now()
	modified := latestModTime(reloader.certFile, reloader.keyFile)
	if reloader.certificate != nil && !modified.After(reloader.modified) {
		return reloader.certificate, nil
	}
	certificate, err := tls.LoadX509KeyPair(reloader.certFile, reloader.keyFile)
	if err != nil {
		if reloader.certificate != nil {
			return reloader.certificate, nil // keep serving the old one
		}
		return nil, fmt.Errorf("load certificate: %w", err)
	}
	reloader.certificate, reloader.modified = &certificate, modified
	return reloader.certificate, nil
}

func latestModTime(paths ...string) time.Time {
	var latest time.Time
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	return latest
}
