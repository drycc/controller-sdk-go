package drycc

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func newTLSTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	return server
}

func writeServerCert(t *testing.T, server *httptest.Server) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "ca.pem")
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestSetCACertFileTrustsSelfSignedServer(t *testing.T) {
	t.Parallel()

	server := newTLSTestServer(t)
	client, err := New(true, server.URL, "")
	if err != nil {
		t.Fatal(err)
	}

	// Without the CA file the self-signed certificate must be rejected.
	if _, err := client.HTTPClient.Get(server.URL); err == nil {
		t.Fatal("Expected certificate verification failure before the CA file is configured")
	}

	if err := client.SetCACertFile(writeServerCert(t, server)); err != nil {
		t.Fatal(err)
	}

	res, err := client.HTTPClient.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("Expected %d, Got %d", http.StatusOK, res.StatusCode)
	}
}

func TestTLSClientConfigReturnsCopy(t *testing.T) {
	t.Parallel()

	client, err := New(true, "https://drycc.example.com", "")
	if err != nil {
		t.Fatal(err)
	}

	config := client.TLSClientConfig()
	if config == nil {
		t.Fatal("Expected a TLS config for the default client")
	}
	if config.InsecureSkipVerify {
		t.Error("Expected certificate verification to stay enabled")
	}

	config.InsecureSkipVerify = true
	if client.TLSClientConfig().InsecureSkipVerify {
		t.Error("Expected TLSClientConfig to return a copy, not the live transport config")
	}
}

func TestTLSClientConfigWithoutTLSTransport(t *testing.T) {
	t.Parallel()

	client, err := New(true, "https://drycc.example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	client.HTTPClient.Transport = nil

	if config := client.TLSClientConfig(); config != nil {
		t.Errorf("Expected no TLS config, Got %v", config)
	}
}

func TestSetCACertFileRejectsMissingFile(t *testing.T) {
	t.Parallel()

	client, err := New(true, "https://drycc.example.com", "")
	if err != nil {
		t.Fatal(err)
	}

	if err := client.SetCACertFile(filepath.Join(t.TempDir(), "missing.pem")); err == nil {
		t.Fatal("Expected an error for a missing CA file")
	}
}

func TestSetCACertFileRejectsClientWithoutTLSTransport(t *testing.T) {
	t.Parallel()

	client, err := New(true, "https://drycc.example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	client.HTTPClient.Transport = nil

	if err := client.SetCACertFile(writeServerCert(t, newTLSTestServer(t))); err == nil {
		t.Fatal("Expected an error for a client without a TLS transport")
	}
}

func TestSetCACertFileRejectsFileWithoutCertificates(t *testing.T) {
	t.Parallel()

	client, err := New(true, "https://drycc.example.com", "")
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "not-a-cert.pem")
	if err := os.WriteFile(path, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := client.SetCACertFile(path); err == nil {
		t.Fatal("Expected an error for a file without certificates")
	}
}
