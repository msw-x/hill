package xruntime

import (
	"testing"
)

func TestFunc(t *testing.T) {
	t0 := func(v any, e, eMid, eFull string) {
		var r string
		r = FuncName(v)
		if r != e {
			t.Errorf("FuncName: %q; expected: %q", r, e)
		}
		r = FuncMidName(v)
		if r != eMid {
			t.Errorf("FuncMidName: %q; expected: %q", r, eMid)
		}
		r = FuncFullName(v)
		if r != eFull {
			t.Errorf("FuncFullName: %q; expected: %q", r, eFull)
		}
	}
	t0(SomeFunc, "SomeFunc", "xruntime.SomeFunc", "github.com/msw-x/hill/xruntime.SomeFunc")
	if r := FuncName(5); r != "" {
		t.Errorf("FuncName(5): %s", r)
	}
}

func SomeFunc() {
	//
}
