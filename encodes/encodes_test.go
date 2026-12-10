package encodes_test

import (
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"testing"

	"github.com/tiyee/gokit/encodes"
)

func TestEncodingRoundTrip(t *testing.T) {
	modes := []struct {
		coding encodes.Encoding
		ref    encodes.BaseEncoder
	}{
		{encodes.B32Std, base32.StdEncoding.WithPadding(base32.NoPadding)},
		{encodes.B32Hex, base32.HexEncoding.WithPadding(base32.NoPadding)},
		{encodes.B64Std, base64.RawStdEncoding},
		{encodes.B64URL, base64.RawURLEncoding},
	}
	for _, mode := range modes {
		t.Run(string(mode.coding), func(t *testing.T) {
			coding, err := encodes.ParseEncoding(string(mode.coding))
			if err != nil || coding != mode.coding {
				t.Fatalf("ParseEncoding(%q) = %q, %v", mode.coding, coding, err)
			}
			for _, raw := range []string{"", "f", "\xfb\xff", "abc", "four", "12abc", "20230908101122"} {
				want := mode.ref.EncodeToString([]byte(raw))
				if got := encodes.Encode(coding, []byte(raw)); string(got) != want {
					t.Errorf("Encode(%q) = %q, want %q", raw, got, want)
				}
				if got := encodes.EncodeString(coding, raw); got != want {
					t.Errorf("EncodeString(%q) = %q, want %q", raw, got, want)
				}
				// Insert line breaks within the encoded data as well as at its ends.
				mid := len(want) / 2
				for _, input := range []string{want, "\n" + want[:mid] + "\r\n" + want[mid:] + "\r"} {
					got, err := encodes.DecodeWithError(coding, []byte(input))
					if err != nil || !bytes.Equal(got, []byte(raw)) {
						t.Errorf("DecodeWithError(%q) = %q, %v, want %q", input, got, err, raw)
					}
					s, err := encodes.DecodeStringWithError(coding, input)
					if err != nil || s != raw {
						t.Errorf("DecodeStringWithError(%q) = %q, %v, want %q", input, s, err, raw)
					}
					if got := encodes.Decode(coding, []byte(input)); string(got) != raw {
						t.Errorf("Decode(%q) = %q, want %q", input, got, raw)
					}
					if got := encodes.DecodeString(coding, input); got != raw {
						t.Errorf("DecodeString(%q) = %q, want %q", input, got, raw)
					}
				}
			}
		})
	}
}

func TestMalformedInput(t *testing.T) {
	for _, tc := range []struct {
		coding encodes.Encoding
		inputs []string
	}{
		{encodes.B32Std, []string{"MY======", "MZXW6YTB!", "M", "MYA", "MZXW6Y", "MZXW6YTB\r\nM"}},
		{encodes.B32Hex, []string{"CO======", "CPNMUOJ1!", "C", "CO0", "CPNMUO", "CPNMUOJ1\r\nC"}},
		{encodes.B64Std, []string{"Zg==", "YWJj!", "A", "-_8"}},
		{encodes.B64URL, []string{"Zg==", "YWJj!", "A", "+/8"}},
	} {
		t.Run(string(tc.coding), func(t *testing.T) {
			for _, input := range tc.inputs {
				if got, err := encodes.DecodeWithError(tc.coding, []byte(input)); err == nil || got != nil {
					t.Errorf("DecodeWithError(%q) = %q, %v, want nil and error", input, got, err)
				}
				if got, err := encodes.DecodeStringWithError(tc.coding, input); err == nil || got != "" {
					t.Errorf("DecodeStringWithError(%q) = %q, %v, want empty string and error", input, got, err)
				}
				if got := encodes.Decode(tc.coding, []byte(input)); got != nil {
					t.Errorf("Decode(%q) = %q, want nil", input, got)
				}
				if got := encodes.DecodeString(tc.coding, input); got != "" {
					t.Errorf("DecodeString(%q) = %q, want empty string", input, got)
				}
			}
		})
	}
}

func TestUnknownEncoding(t *testing.T) {
	for _, name := range []string{"", "B64", "b32std"} {
		if got, err := encodes.ParseEncoding(name); err == nil || got != "" {
			t.Errorf("ParseEncoding(%q) = %q, %v, want empty encoding and error", name, got, err)
		}
		coding := encodes.Encoding(name)
		if got, err := encodes.DecodeWithError(coding, nil); err == nil || got != nil {
			t.Errorf("DecodeWithError(%q, nil) = %q, %v, want nil and error", name, got, err)
		}
		if got, err := encodes.DecodeStringWithError(coding, ""); err == nil || got != "" {
			t.Errorf("DecodeStringWithError(%q, empty) = %q, %v, want empty string and error", name, got, err)
		}
	}
}

func TestUnknownEncodingPanics(t *testing.T) {
	for name, call := range map[string]func(){
		"Encode":       func() { encodes.Encode("", nil) },
		"EncodeString": func() { encodes.EncodeString("", "") },
		"Decode":       func() { encodes.Decode("", nil) },
		"DecodeString": func() { encodes.DecodeString("", "") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic for unknown encoding")
				}
			}()
			call()
		})
	}
}

func TestBase64Helpers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		want   string
		encode func([]byte) string
		decode func(string) ([]byte, error)
	}{
		{"standard", "+/8", encodes.Base64StdEncoding, encodes.Base64StdDecoding},
		{"URL", "-_8", encodes.Base64URLEncoding, encodes.Base64URLDecoding},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte{0xfb, 0xff}
			if got := tc.encode(src); got != tc.want {
				t.Errorf("encode(%x) = %q, want %q", src, got, tc.want)
			}
			if got, err := tc.decode(tc.want); err != nil || !bytes.Equal(got, src) {
				t.Errorf("decode(%q) = %x, %v, want %x", tc.want, got, err, src)
			}
			if _, err := tc.decode(tc.want + "="); err == nil {
				t.Error("expected error for padded input")
			}
			if got, err := tc.decode("YWJj!"); err == nil || string(got) != "abc" {
				t.Errorf("decode(YWJj!) = %q, %v, want decoded prefix and error", got, err)
			}
		})
	}
}
