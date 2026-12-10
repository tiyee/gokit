package hashes_test

import (
	"bytes"
	"errors"
	"testing"
	"testing/iotest"

	"github.com/tiyee/gokit/hashes"
	"github.com/tiyee/gokit/internal/assert"
)

func TestHash(t *testing.T) {
	tests := []struct {
		src  []byte
		algo hashes.HashType
		want string
	}{
		{[]byte("abc12"), "crc32", "b744b523"},
		{[]byte("abc12"), "crc64", "41b31776c4200000"},
		{[]byte("abc12"), "md5", "b2157e7b2ae716a747597717f1efb7a0"},
		{[]byte("abc12"), "sha1", "8fe670fef2b8c74ef8987cdfccdb32e96ad4f9a2"},
		{[]byte("abc12"), "sha224", "a596126c1c6011117ce23ccbb49ca6f4f5a7b6b14a6052de9d16ea43"},
		{[]byte("abc12"), "sha256", "8d51feb34e3e69f6fa6dffc577e2c60490cf9a7fcd835f9f6af1505b71d74773"},
		{[]byte("abc12"), "sha384", "22eebe21b4903432025307d647fda33e4cff1233f5c654e8a378503dae51630d7df269e1500901f1b4816163ed99241f"},
		{[]byte("abc12"), "sha512", "25270db9bbc8aa1a31d76f60dae59ae358dddeabb054e49c726a4c735e6e07eea3052d40af90fe28f875255b33e3e0d98be6890c0b758ebdda57511e276ea757"},
		{[]byte("abc12"), "sha512_224", "b712abb415317018e7ae8f9cbf6d7719465dcb2a5d74615e0bae53f9"},
		{[]byte("abc12"), "sha512_256", "ee8cf034c3c5dd5330acfae3bc247b2d51de7c5ae462f1dbf3fe31d14cdd428b"},
	}
	is := assert.NewAssert(t, "hashes")
	for _, tt := range tests {
		assert.Equal(is, tt.want, hashes.Hash(tt.algo, tt.src))
		assert.EqualBytes(is, []byte(tt.want), hashes.HexBytes(tt.algo, tt.src))
		got, err := hashes.FileHash(tt.algo, bytes.NewReader(tt.src))
		if err != nil {
			t.Fatal(err)
		}
		assert.Equal(is, tt.want, got)
	}

	assert.Panics(is, func() {
		hashes.Hash("unknown", nil)
	})
}

func TestFileHashReadError(t *testing.T) {
	wantErr := errors.New("read failed")
	got, err := hashes.FileHash(hashes.AlgoSHA256, iotest.ErrReader(wantErr))
	if got != "" || !errors.Is(err, wantErr) {
		t.Fatalf("FileHash returned (%q, %v), want an empty digest and %v", got, err, wantErr)
	}
}

func TestHash32(t *testing.T) {
	tests := []struct {
		src  []byte
		algo hashes.HashType
		want string
	}{
		{[]byte("abc12"), "crc32", "MT2BA8O"},
		{[]byte("abc12"), "crc64", "86PHETM440000"},
		{[]byte("abc12"), "md5", "M8ANSUPASSBAEHQPESBV3RTNK0"},
		{[]byte("abc12"), "sha1", "HVJ71VNIN33KTU4OFJFSPMPIT5LD9UD2"},
	}
	is := assert.NewAssert(t, "hashes.32")
	for _, tt := range tests {
		assert.Equal(is, tt.want, hashes.Hash32(tt.algo, tt.src))
	}
}

func TestHash64(t *testing.T) {
	tests := []struct {
		src  []byte
		algo hashes.HashType
		want string
	}{
		{[]byte("abc12"), "crc32", "t0S1Iw"},
		{[]byte("abc12"), "crc64", "QbMXdsQgAAA"},
		{[]byte("abc12"), "md5", "shV+eyrnFqdHWXcX8e+3oA"},
		{[]byte("abc12"), "sha1", "j+Zw/vK4x074mHzfzNsy6WrU+aI"},
	}
	is := assert.NewAssert(t, "hashes.64")
	for _, tt := range tests {
		assert.Equal(is, tt.want, hashes.Hash64(tt.algo, tt.src))
	}
}

func TestMd5(t *testing.T) {
	is := assert.NewAssert(t, "hashes.md5")
	assert.NotEqual(is, "", hashes.MD5([]byte("abc")))
	assert.NotEqual(is, "", hashes.MD5([]byte{12, 34}))

	assert.Equal(is, "202cb962ac59075b964b07152d234b70", hashes.MD5([]byte("123")))

	// short md5
	assert.Equal(is, "ac59075b964b0715", hashes.ShortMD5([]byte("123")))
	assert.Equal(is, "3cd24fb0d6963f7d", hashes.ShortMD5([]byte("abc")))
}
