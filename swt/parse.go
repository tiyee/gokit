package swt

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

// Parse verifies the token with the key configured on payload before calling Decode.
func Parse[T IPayload](signedString string, payload T) error {
	bs, err := DecodeSegment(signedString)
	if err != nil {
		return err
	}
	if len(bs) < 1+sha256.Size {
		return errors.New("swt: token too short")
	}
	key := payload.SignKey()
	if len(key) == 0 {
		return errEmptyKey
	}
	signatureStart := len(bs) - sha256.Size
	signed := bs[:signatureStart:signatureStart]
	token := Token{Protocol: signed[0]}
	if !hmac.Equal(token.Sign(signed, key), bs[signatureStart:]) {
		return errors.New("swt: invalid signature")
	}
	if token.Protocol != protocolV1 {
		return errProtocol
	}
	return payload.Decode(signed[1:])
}
