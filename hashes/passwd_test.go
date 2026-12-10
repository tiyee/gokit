package hashes_test

import (
	"testing"

	"github.com/tiyee/gokit/hashes"
)

func TestPasswordHash(t *testing.T) {
	// HMAC-SHA-256 vector from RFC 4231, test case 2.
	const pwd = "what do ya want for nothing?"
	const key = "Jefe"
	const digest = "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843"
	if got := hashes.HashPasswd(pwd, key); got != digest {
		t.Fatalf("HashPasswd() = %q, want %q", got, digest)
	}
	for _, tc := range []struct {
		name, digest, pwd, key string
		want                   bool
	}{
		{"match", digest, pwd, key, true},
		{"wrong password", digest, pwd + "!", key, false},
		{"wrong key", digest, pwd, "other", false},
		{"invalid hex", "zz", pwd, key, false},
		{"truncated digest", digest[:32], pwd, key, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := hashes.VerifyPasswd(tc.digest, tc.pwd, tc.key); got != tc.want {
				t.Errorf("VerifyPasswd() = %t, want %t", got, tc.want)
			}
		})
	}
}
