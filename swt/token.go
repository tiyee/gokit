package swt

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

const protocolV1 byte = 1

var (
	errEmptyKey = errors.New("swt: empty signing key")
	errProtocol = errors.New("swt: unsupported protocol")
)

type Token struct {
	Protocol byte
	payload  IPayload
}
type Option func(*Token)

// New signs the payload using its configured key.
func New(payload IPayload, ops ...Option) (string, error) {
	token := &Token{Protocol: protocolV1, payload: payload}
	for _, op := range ops {
		op(token)
	}
	if token.Protocol != protocolV1 {
		return "", errProtocol
	}
	key := payload.SignKey()
	if len(key) == 0 {
		return "", errEmptyKey
	}
	signingBytes := token.SigningBytes()
	bs := append(signingBytes, token.Sign(signingBytes, key)...)
	return EncodeSegment(bs), nil
}
func (t *Token) SigningBytes() []byte {
	bs := bytes.NewBuffer([]byte{t.Protocol})
	bs.Write(t.payload.Encode())
	return bs.Bytes()
}
func (t *Token) Sign(signingBytes, keyBytes []byte) []byte {
	hasher := hmac.New(sha256.New, keyBytes)
	hasher.Write(signingBytes)
	return hasher.Sum(nil)
}
