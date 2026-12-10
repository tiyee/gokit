package swt_test

import (
	"errors"
	"testing"

	"github.com/tiyee/gokit/swt"
)

// Both vectors contain "abc" signed with testKey under their respective version byte.
const (
	testKey = "swt-test-key"
	v1Token = "AWFiY8kU0b5ksyfjlIna5FXSBJ45eP0SWGw1yFG2Dg5h4o0z"
	v2Token = "AmFiY-4veTi5ZRmWDlbPbUrXeico_pdRXwRuwdOchKKvEeQ_"
)

type testPayload struct {
	key       string
	content   string
	decoded   bool
	decodeErr error
}

func (p *testPayload) SignKey() []byte { return []byte(p.key) }
func (p *testPayload) Encode() []byte  { return []byte(p.content) }
func (p *testPayload) Decode(b []byte) error {
	p.decoded = true
	p.content = string(b)
	return p.decodeErr
}

func TestRoundTrip(t *testing.T) {
	for _, content := range []string{"abc", "", "\x00\xff"} {
		src := &testPayload{key: testKey, content: content}
		token, err := swt.New(src)
		if err != nil {
			t.Fatal(err)
		}
		if content == "abc" && token != v1Token {
			t.Fatalf("signed token = %q, want %q", token, v1Token)
		}
		dst := &testPayload{key: testKey}
		if err := swt.Parse(token, dst); err != nil {
			t.Fatal(err)
		}
		if !dst.decoded || dst.content != content {
			t.Fatalf("decoded = %t, content = %q, want %q", dst.decoded, dst.content, content)
		}
	}
}

func TestNewRejectsInvalidConfiguration(t *testing.T) {
	if token, err := swt.New(&testPayload{}); err == nil || token != "" {
		t.Fatal("expected an error and no token for empty key")
	}
	setV2 := func(token *swt.Token) { token.Protocol = 2 }
	if token, err := swt.New(&testPayload{key: testKey}, setV2); err == nil || token != "" {
		t.Fatal("expected an error and no token for unsupported protocol")
	}
}

func TestParseRejectsBeforeDecode(t *testing.T) {
	frame, err := swt.DecodeSegment(v1Token)
	if err != nil {
		t.Fatal(err)
	}
	changedPayload := append([]byte(nil), frame...)
	changedPayload[1] ^= 1
	changedSignature := append([]byte(nil), frame...)
	changedSignature[len(changedSignature)-1] ^= 1
	for _, tc := range []struct{ name, token, key string }{
		{"wrong key", v1Token, "different-key"},
		{"empty key", v1Token, ""},
		{"changed payload", swt.EncodeSegment(changedPayload), testKey},
		{"changed signature", swt.EncodeSegment(changedSignature), testKey},
		{"unsupported signed version", v2Token, testKey},
		{"invalid base64", "%", testKey},
		{"short frame", "AQ", testKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := &testPayload{key: tc.key}
			if err := swt.Parse(tc.token, dst); err == nil || dst.decoded {
				t.Fatalf("error = %v, Decode called = %t", err, dst.decoded)
			}
		})
	}
}

func TestParseReturnsDecodeError(t *testing.T) {
	want := errors.New("invalid payload")
	dst := &testPayload{key: testKey, decodeErr: want}
	if err := swt.Parse(v1Token, dst); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}
