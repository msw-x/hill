package xreflect

import (
	"reflect"
	"testing"

	"github.com/msw-x/hill/ptr"
	"github.com/msw-x/hill/xfmt"
)

func TestSetString(t *testing.T) {
	t0 := func(v any, s string, e string) {
		x := reflect.ValueOf(v)
		r := SetString(x, s)
		if x.Kind() == reflect.Ptr {
			x = x.Elem()
		}
		if r == nil && e == "" {
			x := xfmt.Any(v)
			if x != s {
				t.Errorf("SetString(_,%q): %v", s, x)
			}
		} else if r.Error() != e {
			t.Errorf("SetString(_,%q) retuned: %v, expected: %v", s, r, e)
		}
	}
	_ = t0
	t0(nil, "", "xreflect.SetString: type kind: invalid: set impossible")
	var p *string
	t0(p, "", "xreflect.SetString: type kind: ptr: ptr is nil")
	var s string
	t0(s, "abc", `xreflect.SetString: type kind: string: set impossible`)
	t0(&s, "abc", "")
	var i int
	t0(&i, "42", "")
	t0(&i, "v", `strconv.ParseInt: parsing "v": invalid syntax`)
	var f float64
	t0(&f, "42", "")
	t0(&f, "3.14", "")
	t0(&f, "v", `strconv.ParseFloat: parsing "v": invalid syntax`)
	var b bool
	t0(&b, "true", "")
	t0(&b, "x", `parse.Bool: invalid value: "x"`)
	var a []int
	t0(&a, "", `xreflect.SetString: type kind: slice: set unavailable`)

	type Z struct {
		S *string
		I *int
		F *float64
	}
	var z Z
	v := reflect.ValueOf(&z).Elem()
	SetString(v.Field(0), "w")
	SetString(v.Field(1), "42")
	SetString(v.Field(2), "3.14")
	r := Z{
		S: ptr.Of("w"),
		I: ptr.Of(42),
		F: ptr.Of(3.14),
	}
	if !reflect.DeepEqual(z, r) {
		t.Errorf("SetString(struct): %s != %s", xfmt.Any(z), xfmt.Any(r))
	}
}
