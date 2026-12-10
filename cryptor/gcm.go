package cryptor

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// AesGcmEncrypt encrypts plaintext with a 16-, 24-, or 32-byte AES key.
// It returns a random 12-byte nonce followed by the ciphertext and a 16-byte tag.
// The optional aad is authenticated separately and must be supplied again to decrypt.
// A key must not be used to encrypt more than 2^32 messages.
func AesGcmEncrypt(plaintext, key, aad []byte) ([]byte, error) {
	gcm, err := newAESGCM(key)
	if err != nil {
		return nil, err
	}
	// GCM supports at most 2^32-2 blocks of plaintext per message.
	if uint64(len(plaintext)) > ((1<<32)-2)*aes.BlockSize {
		return nil, errors.New("cryptor: plaintext exceeds the AES-GCM message limit")
	}
	return gcm.Seal(nil, nil, plaintext, aad), nil
}

// AesGcmDecrypt authenticates and decrypts the output of AesGcmEncrypt using
// the same key and aad. Authentication failure returns a nil plaintext and an error.
func AesGcmDecrypt(ciphertext, key, aad []byte) ([]byte, error) {
	gcm, err := newAESGCM(key)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nil, ciphertext, aad)
}

func newAESGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
