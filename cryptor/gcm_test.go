package cryptor

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"testing"
)

func TestAesGcm(t *testing.T) {
	for _, tc := range []struct {
		name      string
		keySize   int
		plaintext []byte
		aad       []byte
	}{
		{"AES-128 empty", 16, nil, nil},
		{"AES-192", 24, []byte("message"), nil},
		{"AES-256 with AAD", 32, []byte("message"), []byte("tenant")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := make([]byte, tc.keySize)
			sealed, err := AesGcmEncrypt(tc.plaintext, key, tc.aad)
			if err != nil {
				t.Fatal(err)
			}
			if len(sealed) != 12+len(tc.plaintext)+16 {
				t.Fatalf("unexpected sealed length %d", len(sealed))
			}
			again, err := AesGcmEncrypt(tc.plaintext, key, tc.aad)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(sealed[:12], again[:12]) {
				t.Fatal("repeated nonce")
			}
			plaintext, err := AesGcmDecrypt(sealed, key, tc.aad)
			if err != nil || !bytes.Equal(plaintext, tc.plaintext) {
				t.Fatalf("decrypt = %q, %v", plaintext, err)
			}

			// A consumer using an explicit nonce must be able to read the wire format.
			block, err := aes.NewCipher(key)
			if err != nil {
				t.Fatal(err)
			}
			gcm, err := cipher.NewGCM(block)
			if err != nil {
				t.Fatal(err)
			}
			plaintext, err = gcm.Open(nil, sealed[:12], sealed[12:], tc.aad)
			if err != nil || !bytes.Equal(plaintext, tc.plaintext) {
				t.Fatalf("explicit-nonce decrypt = %q, %v", plaintext, err)
			}
		})
	}
}

func TestAesGcmErrors(t *testing.T) {
	key, aad := make([]byte, 32), []byte("tenant")
	if _, err := AesGcmEncrypt(nil, key[:1], nil); err == nil {
		t.Fatal("accepted invalid encryption key")
	}
	sealed, err := AesGcmEncrypt([]byte("message"), key, aad)
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Clone(sealed)
	tampered[12] ^= 1
	for _, tc := range []struct {
		name                 string
		ciphertext, key, aad []byte
	}{
		{"empty", nil, key, aad},
		{"truncated", sealed[:12], key, aad},
		{"tampered", tampered, key, aad},
		{"wrong key", sealed, bytes.Repeat([]byte{1}, 32), aad},
		{"invalid key length", sealed, key[:1], aad},
		{"wrong AAD", sealed, key, []byte("another tenant")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if plaintext, err := AesGcmDecrypt(tc.ciphertext, tc.key, tc.aad); err == nil || plaintext != nil {
				t.Fatalf("got %q, %v; want nil plaintext and an error", plaintext, err)
			}
		})
	}
}
