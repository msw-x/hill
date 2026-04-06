package xreflect

import (
	"reflect"
	"testing"
)

func TestDeref(t *testing.T) {
	t0 := func(v any, e bool) {
		_, r := Deref(reflect.ValueOf(v))
		if r != e {
			t.Errorf("Deref(_) retuned: %v, expected: %v", r, e)
		}
	}
	var i int
	t0(i, true)
	t0(&i, true)
	t0(nil, true)
	var p *int
	t0(p, false)
	p = &i
	t0(p, true)
}
