package gokit_test

import (
	"errors"
	"testing"

	"github.com/tiyee/gokit"
	"github.com/tiyee/gokit/internal/assert"
)

func TestMustOK(t *testing.T) {
	gokit.MustOK(nil)
	as := assert.NewAssert(t, "TestMustOK")
	assert.Panics(as, func() {
		gokit.MustOK(errors.New("test"))
	})
}

func TestPanicIf(t *testing.T) {
	gokit.PanicIf(false, "unused")
	for _, tc := range []struct {
		name string
		args []any
		want string
	}{
		{"empty", nil, ""},
		{"literal", []any{"100%"}, "100%"},
		{"value", []any{42}, "42"},
		{"format", []any{"value=%d", 42}, "value=42"},
		{"values", []any{1, 2}, "1 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				got := recover()
				if err, ok := got.(error); !ok || err.Error() != tc.want {
					t.Errorf("panic = %#v, want error %q", got, tc.want)
				}
			}()
			gokit.PanicIf(true, tc.args...)
		})
	}
}

func TestMustHelpers(t *testing.T) {
	if got := gokit.Must(42, nil); got != 42 {
		t.Errorf("Must(42, nil) = %d, want 42", got)
	}
	wantErr := errors.New("operation failed")
	for _, tc := range []struct {
		name string
		call func(error)
	}{
		{"PanicErr", gokit.PanicErr},
		{"MustIgnore", func(err error) { gokit.MustIgnore(42, err) }},
		{"Must", func(err error) { gokit.Must(42, err) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.call(nil)
			defer func() {
				if got := recover(); got != wantErr {
					t.Errorf("panic = %#v, want original error %v", got, wantErr)
				}
			}()
			tc.call(wantErr)
		})
	}
}

func TestConditionalValues(t *testing.T) {
	as := assert.NewAssert(t, t.Name())
	wantErr := errors.New("condition failed")
	for _, check := range []func(bool, error) error{gokit.OrError, gokit.ErrOnFail} {
		assert.Equal(as, wantErr, check(false, wantErr))
		assert.Equal(as, nil, check(true, wantErr))
	}
	assert.Equal(as, 1, gokit.OrValue(true, 1, 2))
	assert.Equal(as, 2, gokit.OrValue(false, 1, 2))
	assert.Equal(as, 42, gokit.FirstOr(nil, 42))
	assert.Equal(as, 42, gokit.FirstOr([]int{}, 42))
	assert.Equal(as, 0, gokit.FirstOr([]int{0, 1}, 42))
}

func TestConditionalCallbacks(t *testing.T) {
	as := assert.NewAssert(t, t.Name())
	calls := 0
	value := func() int {
		calls++
		return calls
	}
	assert.Equal(as, 1, gokit.OrReturn(true, value, nil))
	assert.Equal(as, 2, gokit.OrReturn(false, nil, value))

	calls = 0
	wantErr := errors.New("callback error")
	call := func() error {
		calls++
		return wantErr
	}
	assert.Equal(as, nil, gokit.CallOn(false, nil))
	assert.Equal(as, wantErr, gokit.CallOn(true, call))
	assert.Equal(as, wantErr, gokit.CallOrElse(true, call, nil))
	assert.Equal(as, wantErr, gokit.CallOrElse(false, nil, call))
	assert.Equal(as, 3, calls)
}
