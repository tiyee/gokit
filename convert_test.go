package gokit_test

import (
	"testing"

	"github.com/tiyee/gokit"
	"github.com/tiyee/gokit/internal/assert"
)

func TestToValue(t *testing.T) {
	as := assert.NewAssert(t, "TestToValue")
	zero := 0
	assert.Equal(as, 0, gokit.ToValue(&zero, 1))
	assert.Equal(as, 1, gokit.ToValue(nil, 1))

	s := "12a"
	assert.Equal(as, s, gokit.ToValue(&s, ""))
	assert.Equal(as, "", gokit.ToValue(nil, ""))
}

func TestToPtr(t *testing.T) {
	as := assert.NewAssert(t, "TestToPtr")
	assert.Equal(as, 0, gokit.ToValue(gokit.ToPtr(0), 1))
	assert.Equal(as, "hello", gokit.ToValue(gokit.ToPtr("hello"), ""))
}
