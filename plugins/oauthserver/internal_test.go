package oauthserver

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicIP(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "::1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "0.0.0.0", "fe80::1", "fd00::1"} {
		if publicIP(net.ParseIP(s)) {
			t.Errorf("%s counted as public", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111"} {
		if !publicIP(net.ParseIP(s)) {
			t.Errorf("%s counted as private", s)
		}
	}
}

// The default client refuses to connect to the own computer, before any
// TLS or HTTP happens.
func TestSafeHTTPClientRefusesLocal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("reached") }))
	defer srv.Close()
	_, err := safeHTTPClient().Get(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "refusing to fetch") {
		t.Fatalf("err = %v", err)
	}
}

func TestRedirectURIs(t *testing.T) {
	for _, s := range []string{"https://app.example/cb", "http://127.0.0.1/cb", "http://localhost:8080/cb", "http://[::1]/cb", "com.example.app:/oauth"} {
		if !validRedirectURI(s) {
			t.Errorf("%s refused", s)
		}
	}
	for _, s := range []string{"http://app.example/cb", "javascript:alert(1)", "https://app.example/cb#x", "/relative", "https://user:pw@app.example/cb", "myapp:/cb"} {
		if validRedirectURI(s) {
			t.Errorf("%s accepted", s)
		}
	}
	reg := []string{"http://127.0.0.1/cb", "https://app.example/cb"}
	if !matchRedirect(reg, "http://127.0.0.1:51234/cb") || matchRedirect(reg, "http://127.0.0.1:51234/other") ||
		matchRedirect(reg, "https://app.example:8443/cb") || matchRedirect(reg, "https://app.example/cb?x=1") {
		t.Error("matchRedirect")
	}
}

func TestCanonicalResource(t *testing.T) {
	for in, want := range map[string]string{
		"HTTPS://App.Example.com/":    "https://app.example.com",
		"https://app.example.com/mcp": "https://app.example.com/mcp",
	} {
		if got, ok := canonicalResource(in); !ok || got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
	for _, in := range []string{"app.example.com", "https://app.example.com#x", "ftp://app.example.com"} {
		if _, ok := canonicalResource(in); ok {
			t.Errorf("%s accepted", in)
		}
	}
}
