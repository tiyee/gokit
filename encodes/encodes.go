// Package encodes provides unpadded Base32 and Base64 encodings.
// Decoders ignore carriage returns and newlines and reject '=' padding.
package encodes

import (
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
)

// BaseEncoder is the common interface of the Base32 and Base64 encoders.
type BaseEncoder interface {
	Encode(dst []byte, src []byte)
	EncodeToString(src []byte) string
	Decode(dst []byte, src []byte) (n int, err error)
	DecodeString(s string) ([]byte, error)
	EncodedLen(n int) int
	DecodedLen(n int) int
}

// Encoding identifies an alphabet. All four encodings omit padding.
type Encoding string

const (
	B32Std Encoding = "B32Std" // Standard Base32 alphabet.
	B32Hex Encoding = "B32Hex" // Extended hexadecimal Base32 alphabet.
	B64Std Encoding = "B64Std" // Standard Base64 alphabet (+ and /).
	B64URL Encoding = "B64URL" // URL-safe Base64 alphabet (- and _).
)

var (
	b32Std = base32.StdEncoding.WithPadding(base32.NoPadding)
	b32Hex = base32.HexEncoding.WithPadding(base32.NoPadding)
)

// ParseEncoding returns the encoding named by s. It accepts the exact names
// B32Std, B32Hex, B64Std, and B64URL.
func ParseEncoding(s string) (Encoding, error) {
	coding := Encoding(s)
	if _, err := lookupEncoder(coding); err != nil {
		return "", err
	}
	return coding, nil
}

func lookupEncoder(coding Encoding) (BaseEncoder, error) {
	switch coding {
	case B32Std:
		return b32Std, nil
	case B32Hex:
		return b32Hex, nil
	case B64Std:
		return base64.RawStdEncoding, nil
	case B64URL:
		return base64.RawURLEncoding, nil
	default:
		return nil, fmt.Errorf("encodes: unknown encoding %q", coding)
	}
}

func mustEncoder(coding Encoding) BaseEncoder {
	encoder, err := lookupEncoder(coding)
	if err != nil {
		panic("unknown encoding")
	}
	return encoder
}

// EncodeString encodes the bytes of s without padding. It panics for an
// unknown encoding. Use [ParseEncoding] to validate an encoding name.
func EncodeString(coding Encoding, s string) string {
	return mustEncoder(coding).EncodeToString([]byte(s))
}

// Encode encodes src without padding. It panics for an unknown encoding.
func Encode(coding Encoding, src []byte) []byte {
	encoder := mustEncoder(coding)
	buf := make([]byte, encoder.EncodedLen(len(src)))
	encoder.Encode(buf, src)
	return buf
}

// DecodeWithError decodes unpadded src. It returns nil and an error for an
// unknown encoding or malformed input, including an incomplete final group.
func DecodeWithError(coding Encoding, src []byte) ([]byte, error) {
	encoder, err := lookupEncoder(coding)
	if err != nil {
		return nil, err
	}
	return decodeBytes(encoder, src)
}

func decodeBytes(encoder BaseEncoder, src []byte) ([]byte, error) {
	dst := make([]byte, encoder.DecodedLen(len(src)))
	n, err := encoder.Decode(dst, src)
	if err != nil {
		return nil, err
	}
	// The raw Base32 decoder can silently discard an incomplete final group.
	// Every successfully decoded byte sequence has a known encoded length,
	// excluding CR and LF, which the standard library ignores.
	if want := encoder.EncodedLen(n); want != len(src) {
		symbols := len(src) - bytes.Count(src, []byte("\r")) - bytes.Count(src, []byte("\n"))
		if symbols != want {
			return nil, errors.New("encodes: incomplete final encoding group")
		}
	}
	return dst[:n], nil
}

// DecodeStringWithError decodes unpadded s into a string. It returns an empty
// string and an error for an unknown encoding or malformed input.
func DecodeStringWithError(coding Encoding, s string) (string, error) {
	decoded, err := DecodeWithError(coding, []byte(s))
	return string(decoded), err
}

// Decode decodes unpadded src. It returns nil for malformed input and panics
// for an unknown encoding.
//
// Deprecated: Use [DecodeWithError] to receive decoding errors.
func Decode(coding Encoding, src []byte) []byte {
	decoded, _ := decodeBytes(mustEncoder(coding), src)
	return decoded
}

// DecodeString decodes unpadded s. It returns an empty string for malformed
// input and panics for an unknown encoding.
//
// Deprecated: Use [DecodeStringWithError] to distinguish malformed and empty input.
func DecodeString(coding Encoding, s string) string {
	return string(Decode(coding, []byte(s)))
}

// Base64URLEncoding encodes src using the URL-safe alphabet without padding.
func Base64URLEncoding(src []byte) string {
	return base64.RawURLEncoding.EncodeToString(src)
}

// Base64StdEncoding encodes src using the standard alphabet without padding.
func Base64StdEncoding(src []byte) string {
	return base64.RawStdEncoding.EncodeToString(src)
}

// Base64URLDecoding decodes unpadded URL-safe Base64. On malformed input it
// returns the decoded prefix and an error.
func Base64URLDecoding(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

// Base64StdDecoding decodes unpadded standard Base64. On malformed input it
// returns the decoded prefix and an error.
func Base64StdDecoding(s string) ([]byte, error) {
	return base64.RawStdEncoding.DecodeString(s)
}
