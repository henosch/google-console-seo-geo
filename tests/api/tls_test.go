package api_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/henosch/google-console-seo-geo/internal/api"
)

func writeCert(t *testing.T, dir, name string) (string, string) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name},
		DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, _ := x509.MarshalECPrivateKey(key)
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	_ = os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	_ = os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600)
	return certFile, keyFile
}

func TestTLS_LoadsCertificateFiles(t *testing.T) {
	certFile, keyFile := writeCert(t, t.TempDir(), "seo.example.com")
	config, _, err := api.NewTLS(api.TLSOptions{CertFile: certFile, KeyFile: keyFile})
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := config.GetCertificate(&tls.ClientHelloInfo{ServerName: "seo.example.com"})
	if err != nil || certificate == nil {
		t.Fatalf("no certificate: %v", err)
	}
	leaf, _ := x509.ParseCertificate(certificate.Certificate[0])
	if leaf.Subject.CommonName != "seo.example.com" {
		t.Errorf("wrong certificate %q", leaf.Subject.CommonName)
	}
}

func TestTLS_MissingCertificateFails(t *testing.T) {
	if _, _, err := api.NewTLS(api.TLSOptions{CertFile: "/nope/cert.pem", KeyFile: "/nope/key.pem"}); err == nil {
		t.Error("expected an error for missing files")
	}
}

func TestTLS_HTTPRedirectsToHTTPS(t *testing.T) {
	certFile, keyFile := writeCert(t, t.TempDir(), "seo.example.com")
	for port, want := range map[string]string{"443": "https://seo.example.com/seo/docs?x=1", "8443": "https://seo.example.com:8443/seo/docs?x=1"} {
		_, redirect, _ := api.NewTLS(api.TLSOptions{CertFile: certFile, KeyFile: keyFile, PublicHTTPSPort: port})
		request := httptest.NewRequest(http.MethodGet, "http://seo.example.com:9980/seo/docs?x=1", nil)
		recorder := httptest.NewRecorder()
		redirect.ServeHTTP(recorder, request)
		if got := recorder.Header().Get("Location"); recorder.Code != http.StatusMovedPermanently || got != want {
			t.Errorf("port %s: got %d %q, want %q", port, recorder.Code, got, want)
		}
	}
}
