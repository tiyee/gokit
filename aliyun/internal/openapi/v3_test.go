package openapi

import (
	"net/http"
	"testing"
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
