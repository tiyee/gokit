package openapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAuthorization(t *testing.T) {
	api := OpenApiV3{AccessKeyId: "test-id", AccessKeySecret: "test-secret", ALGORITHM: "ACS3-HMAC-SHA256"}
	req := NewRequest(http.MethodPost, "https", "/messages", "api.example.test", "TestAction", "2024-01-01")
	req.headers["x-acs-date"] = "2024-01-02T03:04:05Z"
	req.headers["x-acs-signature-nonce"] = "test-nonce"
	req.headers["content-type"] = "application/json"
	req.headers["accept"] = "application/json"
	req.queryParam["z"] = "two words"
	req.queryParam["a key"] = "+*~"
	req.body = `{"message":"hello"}`

	api.getAuthorization(req)

	// The reference signature uses the canonical query a%20key=%2B%2A~&z=two%20words.
	const wantAuth = "ACS3-HMAC-SHA256 Credential=test-id," +
		"SignedHeaders=content-type;host;x-acs-action;x-acs-content-sha256;x-acs-date;x-acs-signature-nonce;x-acs-version," +
		"Signature=186775a5da7a5eb1504dbaea8870f55725c024629b56b2f778e0be5b39775878"
	if got := req.headers["Authorization"]; got != wantAuth {
		t.Errorf("Authorization = %q, want %q", got, wantAuth)
	}
	const wantDigest = "9b2d43affbf49a367028df2e1414f84c0e099ac98c3d54a8a80157fd7771af25"
	if got := req.headers["x-acs-content-sha256"]; got != wantDigest {
		t.Errorf("x-acs-content-sha256 = %q, want %q", got, wantDigest)
	}
}

func TestCallApi(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/resources" {
			t.Errorf("request = %s %s, want GET /resources", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("filter"); got != "a+b & c" {
			t.Errorf("filter = %q, want original query value", got)
		}
		if r.Header.Get("X-Acs-Signature-Nonce") == "" || !strings.HasPrefix(r.Header.Get("Authorization"), "ACS3-HMAC-SHA256 Credential=test-id,") {
			t.Errorf("missing signature or nonce in headers: %v", r.Header)
		}
		if _, err := time.Parse(time.RFC3339, r.Header.Get("X-Acs-Date")); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, "result")
	}))
	defer srv.Close()
	api := OpenApiV3{AccessKeyId: "test-id", AccessKeySecret: "test-secret", ALGORITHM: "ACS3-HMAC-SHA256", Scheme: "http"}
	body, err := api.CallApi(http.MethodGet, "/resources", srv.Listener.Addr().String(), "ListResources", "2024-01-01", map[string]string{"filter": "a+b & c"})
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil || string(got) != "result" {
		t.Errorf("response = %q, %v; want result", got, err)
	}
}

func TestCallApiErrors(t *testing.T) {
	for _, tc := range []struct{ name, scheme, method string }{
		{"invalid method", "http", "bad method"},
		{"unsupported transport", "unsupported", http.MethodGet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := OpenApiV3{Scheme: tc.scheme}
			body, err := api.CallApi(tc.method, "/", "localhost", "ListResources", "2024-01-01", nil)
			if body != nil || err == nil {
				t.Errorf("CallApi returned (%v, %v), want nil body and an error", body, err)
			}
		})
	}
}
