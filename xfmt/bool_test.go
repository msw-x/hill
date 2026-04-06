package xfmt

import (
	"testing"

	"github.com/msw-x/hill/xruntime"
)

func TestBool(t *testing.T) {
	t0 := func(f func(bool) string, v bool, e string) {
		r := f(v)
		if r != e {
			t.Errorf("%s(%v) = %q; expected: %q", xruntime.FuncName(f), v, r, e)
		}
	}
	t1 := func(f func(bool) string, etrue string, efalse string) {
		t0(f, true, etrue)
		t0(f, false, efalse)
	}
	t1(YesNo, "yes", "no")
	t1(OnOff, "on", "off")
	t1(EnableDisable, "enable", "disable")
	t1(OnlineOffline, "online", "offline")
	t1(SuccessFailure, "success", "failure")
	t1(UpDown, "up", "down")
	t1(CheckBox, "[x]", "[ ]")
}
