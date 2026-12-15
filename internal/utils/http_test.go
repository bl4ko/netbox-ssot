package utils

import (
	"crypto/tls"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewHTTPClient(t *testing.T) {
	_, err := NewHTTPClient(false, "")
	if err != nil {
		t.Errorf("not expecting error, but got: %s", err)
	}

	_, err = NewHTTPClient(true, "\\//")
	if err == nil {
		t.Error("expected error but got none")
	}

	_, err = NewHTTPClient(false, "\\//")
	if err == nil {
		t.Error("expected error when caFile is unreadable even with validateCert=false")
	}

	insecureClient, err := NewHTTPClient(false, "")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	transport := insecureClient.Transport.(*http.Transport) //nolint:forcetypeassert
	if transport.TLSClientConfig.InsecureSkipVerify != true {
		t.Errorf("expected InsecureSkipVerify to be true, got false")
	}

	certClient, err := NewHTTPClient(true, "")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	transport = certClient.Transport.(*http.Transport) //nolint:forcetypeassert
	if transport.TLSClientConfig.RootCAs == nil {
		t.Errorf("expected RootCAs to be set, got nil")
	}
	if transport.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Errorf("expected MinVersion TLS 1.2, got %d", transport.TLSClientConfig.MinVersion)
	}

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer tlsSrv.Close()
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsSrv.Certificate().Raw})
	const testFilePerm = 0o600
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, caPEM, testFilePerm); err != nil {
		t.Fatalf("write temp ca: %v", err)
	}
	caClient, err := NewHTTPClient(false, caPath)
	if err != nil {
		t.Fatalf("NewHTTPClient(false, caPath) error = %v", err)
	}
	transport = caClient.Transport.(*http.Transport) //nolint:forcetypeassert
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Errorf("expected InsecureSkipVerify false when caFile is provided")
	}
	if transport.TLSClientConfig.RootCAs == nil {
		t.Errorf("expected RootCAs non-nil when caFile is provided")
	}
}
