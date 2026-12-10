package cryptor

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

// ParseRSAPublicKeyPEM reads a PKIX or PKCS#1 RSA public key from the first
// PEM block. It recognizes the DER format regardless of the PEM label, including
// the lowercase label used by GenerateRsaKey for PKIX keys.
func ParseRSAPublicKeyPEM(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("cryptor: missing public key PEM block")
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("cryptor: expected RSA public key, got %T", key)
	}
	return publicKey, nil
}

// ParseRSAPrivateKeyPEM reads an unencrypted PKCS#1 or PKCS#8 RSA private key
// from the first PEM block, including keys written by GenerateRsaKey.
func ParseRSAPrivateKeyPEM(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("cryptor: missing private key PEM block")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("cryptor: expected RSA private key, got %T", key)
	}
	return privateKey, nil
}
