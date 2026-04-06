package xfmt

import "testing"

func TestHex(t *testing.T) {
	t0 := func(v []byte, e string) {
		r := Hex(v)
		if r != e {
			t.Errorf("Hex = %q; expected: %q", r, e)
		}
	}
	t0([]byte{0x1d, 0xec, 0xf8, 0x42, 0x7e, 0xd4, 0xd8, 0xcd, 0x98}, "1decf8427ed4d8cd98")
}
