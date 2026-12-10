package cryptor

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestParseRSAKeyPEM(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := &privateKey.PublicKey
	pkix, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range []pem.Block{
		{Type: "PUBLIC KEY", Bytes: pkix},
		{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(publicKey)},
		{Type: "rsa public key", Bytes: pkix},
	} {
		t.Run(block.Type, func(t *testing.T) {
			got, err := ParseRSAPublicKeyPEM(pem.EncodeToMemory(&block))
			if err != nil {
				t.Fatal(err)
			}
			if !publicKey.Equal(got) {
				t.Fatal("parsed public key differs from original")
			}
		})
	}

	pkcs8, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	pkcs1 := x509.MarshalPKCS1PrivateKey(privateKey)
	for _, block := range []pem.Block{
		{Type: "PRIVATE KEY", Bytes: pkcs8},
		{Type: "RSA PRIVATE KEY", Bytes: pkcs1},
		{Type: "rsa private key", Bytes: pkcs1},
	} {
		t.Run(block.Type, func(t *testing.T) {
			got, err := ParseRSAPrivateKeyPEM(pem.EncodeToMemory(&block))
			if err != nil {
				t.Fatal(err)
			}
			if !privateKey.Equal(got) {
				t.Fatal("parsed private key differs from original")
			}
		})
	}
}

func TestParseRSAKeyPEMErrors(t *testing.T) {
	privateKey := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	publicDER, err := x509.MarshalPKIXPublicKey(privateKey.Public())
	if err != nil {
		t.Fatal(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range [][]byte{
		[]byte("invalid PEM"),
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("invalid DER")}),
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER}),
	} {
		if key, err := ParseRSAPublicKeyPEM(input); err == nil || key != nil {
			t.Fatal("accepted input without an RSA public key")
		}
		if key, err := ParseRSAPrivateKeyPEM(input); err == nil || key != nil {
			t.Fatal("accepted input without an RSA private key")
		}
	}
}
