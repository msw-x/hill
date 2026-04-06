package parse

import (
	"testing"
)

func TestBool(t *testing.T) {
	t0 := func(v string, e bool) {
		r, err := Bool(v)
		if err == nil {
			if r != e {
				t.Errorf("Bool(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Bool(%v): %v", v, err)
		}
	}
	t1 := func(vtrue string, vfalse string) {
		t0(vtrue, true)
		t0(vfalse, false)
	}
	t1("1", "0")
	t1("true", "false")
	t1("yes", "no")
	t1("on", "off")
	t1("enable", "disable")
	t1("True", "faLSe")
	t2 := func(v string, e string) {
		_, r := Bool(v)
		if r == nil || r.Error() != e {
			t.Errorf("Bool(%q): %v; expected: %v", v, r, e)
		}
	}
	t2("2", `parse.Bool: invalid value: "2"`)
}
