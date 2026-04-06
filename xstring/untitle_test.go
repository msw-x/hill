package xstring

import "testing"

func TestUnTitle(t *testing.T) {
	t0 := func(v string, e string) {
		r := UnTitle(v)
		if r != e {
			t.Errorf("UnTitle(%q) = %q; expected: %q", v, r, e)
		}
	}
	t0("title", "title")
	t0("Title", "title")
	t0("Title Two", "title Two")
}
