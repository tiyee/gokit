package cryptor

import (
	"crypto/aes"
	"crypto/des"
	"crypto/rsa"
	"errors"
	"testing"
)

func TestInvalidKeyLength(t *testing.T) {
	for _, tc := range []struct {
		name  string
		crypt func([]byte, []byte) ([]byte, error)
	}{
		{"AES/ECB/encrypt", AesEcbEncrypt}, {"AES/ECB/decrypt", AesEcbDecrypt},
		{"AES/CBC/encrypt", AesCbcEncrypt}, {"AES/CBC/decrypt", AesCbcDecrypt},
		{"AES/CTR", AesCtrCrypt},
		{"AES/CFB/encrypt", AesCfbEncrypt}, {"AES/CFB/decrypt", AesCfbDecrypt},
		{"AES/OFB/encrypt", AesOfbEncrypt}, {"AES/OFB/decrypt", AesOfbDecrypt},
		{"DES/CBC/encrypt", DesCbcEncrypt}, {"DES/CBC/decrypt", DesCbcDecrypt},
		{"DES/CTR", DesCtrCrypt},
		{"DES/CFB/encrypt", DesCfbEncrypt}, {"DES/CFB/decrypt", DesCfbDecrypt},
		{"DES/OFB/encrypt", DesOfbEncrypt}, {"DES/OFB/decrypt", DesOfbDecrypt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := tc.crypt(make([]byte, 32), []byte("short")); err == nil || got != nil {
				t.Errorf("invalid key returned (%x, %v), want nil output and an error", got, err)
			}
		})
	}
}

func TestInvalidCiphertextLength(t *testing.T) {
	for _, tc := range []struct {
		name          string
		decrypt       func([]byte, []byte) ([]byte, error)
		keySize, size int
	}{
		{"AES/CFB/short IV", AesCfbDecrypt, 16, aes.BlockSize - 1},
		{"DES/CFB/short IV", DesCfbDecrypt, 8, des.BlockSize - 1},
		{"AES/OFB/partial block", AesOfbDecrypt, 16, aes.BlockSize + 1},
		{"DES/OFB/partial block", DesOfbDecrypt, 8, des.BlockSize + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.decrypt(make([]byte, tc.size), make([]byte, tc.keySize))
			if got != nil || err == nil {
				t.Errorf("malformed ciphertext returned (%x, %v), want nil output and an error", got, err)
			}
		})
	}
}

func TestRsaOAEPErrors(t *testing.T) {
	private, public := GenerateRsaKeyPair(2048)
	label := []byte("context")
	if got, err := RsaEncryptOAEP(make([]byte, public.Size()), label, *public); got != nil || !errors.Is(err, rsa.ErrMessageTooLong) {
		t.Errorf("oversized message returned (%x, %v), want rsa.ErrMessageTooLong", got, err)
	}

	ciphertext, err := RsaEncryptOAEP([]byte("message"), label, *public)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := RsaDecryptOAEP(ciphertext, []byte("different context"), *private); got != nil || !errors.Is(err, rsa.ErrDecryption) {
		t.Errorf("incorrect label returned (%x, %v), want rsa.ErrDecryption", got, err)
	}
}
