package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRuntimeAddressPrecedence(t *testing.T) {
	previousAddr, previousOrigin, previousHosts := listenAddr, appOrigin, allowedHosts
	defer func() {
		listenAddr, appOrigin, allowedHosts = previousAddr, previousOrigin, previousHosts
	}()

	t.Setenv("OWNXP_ADDR", "127.0.0.1:9090")
	t.Setenv("PORT", "8080")
	t.Setenv("OWNXP_ALLOWED_HOSTS", "127.0.0.1:9090")
	t.Setenv("OWNXP_ORIGIN", "http://127.0.0.1:9090")
	configureRuntime()

	if listenAddr != "127.0.0.1:9090" {
		t.Fatalf("listenAddr = %q, want explicit OWNXP_ADDR", listenAddr)
	}
}

func TestValidSessionKey(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		valid bool
	}{
		{name: "strong key", key: "a1b2c3d4e5f6g7h8", valid: true},
		{name: "url safe key", key: "OwnXP_session-key_2026", valid: true},
		{name: "too short", key: "short", valid: false},
		{name: "contains slash", key: "a1b2c3d4/e5f6g7h8", valid: false},
		{name: "contains whitespace", key: "a1b2c3d4 e5f6g7h8", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validSessionKey(tt.key); got != tt.valid {
				t.Fatalf("validSessionKey(%q) = %v, want %v", tt.key, got, tt.valid)
			}
		})
	}
}

func TestOriginAllowed(t *testing.T) {
	previousOrigin := appOrigin
	defer func() { appOrigin = previousOrigin }()
	appOrigin = "https://app.example.com"

	request := httptestRequest("https://app.example.com/api")
	request.Header.Set("Origin", "https://app.example.com")
	if !originAllowed(request) {
		t.Fatal("expected configured origin to be allowed")
	}

	request.Header.Set("Origin", "https://attacker.example")
	if originAllowed(request) {
		t.Fatal("expected unexpected origin to be rejected")
	}
}

func TestLoopbackAddress(t *testing.T) {
	tests := []struct {
		address string
		local   bool
	}{
		{address: "127.0.0.1:48763", local: true},
		{address: "[::1]:8080", local: true},
		{address: "localhost:8080", local: true},
		{address: ":8080", local: false},
		{address: "0.0.0.0:8080", local: false},
	}
	for _, tt := range tests {
		if got := isLoopbackAddress(tt.address); got != tt.local {
			t.Errorf("isLoopbackAddress(%q) = %v, want %v", tt.address, got, tt.local)
		}
	}
}

func TestLocalOnlyHosts(t *testing.T) {
	previousHosts := allowedHosts
	defer func() { allowedHosts = previousHosts }()

	allowedHosts = map[string]bool{"localhost:8080": true, "127.0.0.1:8080": true}
	if !localOnlyHosts() {
		t.Fatal("expected localhost hosts to allow local HTTP")
	}

	allowedHosts = map[string]bool{"app.example.com": true}
	if localOnlyHosts() {
		t.Fatal("expected public host to require HTTPS")
	}

	allowedHosts = map[string]bool{"127.example:8080": true}
	if localOnlyHosts() {
		t.Fatal("expected non-IP host with a 127 prefix to require HTTPS")
	}

	allowedHosts = map[string]bool{"[::1]:8080": true}
	if !localOnlyHosts() {
		t.Fatal("expected IPv6 loopback host to allow local HTTP")
	}
}

func TestHealthz(t *testing.T) {
	request := httptestRequest("http://untrusted.example/healthz")
	writer := httptest.NewRecorder()
	handler(writer, request)
	if writer.Code != http.StatusOK {
		t.Fatalf("healthz status = %d, want %d", writer.Code, http.StatusOK)
	}
	if got := writer.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("healthz content type = %q", got)
	}
}

func httptestRequest(url string) *http.Request {
	request, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		panic(err)
	}
	return request
}
