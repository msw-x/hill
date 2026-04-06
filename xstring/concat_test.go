package xstring

import "testing"

func TestConcat(t *testing.T) {
	test := func(e string, v ...any) {
		r := Concat(v...)
		if r != e {
			t.Errorf("Concat() = %q; expected: %q", r, e)
		}
	}
	test("ab c d", "ab", "c", "d")
	test("ab d", "ab", "", "d")
}
