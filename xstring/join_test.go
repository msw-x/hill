package xstring

import "testing"

func TestJoin(t *testing.T) {
	test := func(e string, v ...any) {
		r := Join(v...)
		if r != e {
			t.Errorf("Join() = %q; expected: %q", r, e)
		}
	}
	test("ab c d", "ab", "c", "d")
	test("ab  d", "ab", "", "d")
}
