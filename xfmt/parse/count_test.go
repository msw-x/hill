package parse

import (
	"testing"
)

func TestCount(t *testing.T) {
	t0 := func(v string, e int64) {
		r, err := Count(v)
		if err == nil {
			if r != e {
				t.Errorf("Count(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Count(%v): %v", v, err)
		}
	}
	t0("2K", 2000)
	t0("62 M", 62_000_000)
	t0(" 7 G", 7_000_000_000)
	t0("2Ki", 2048)
	t0("62 Mi", 65_011_712)
	t0(" 7 Gi", 7_516_192_768)
}

func TestCountb(t *testing.T) {
	t0 := func(v string, e int64) {
		r, err := Countb(v)
		if err == nil {
			if r != e {
				t.Errorf("Countb(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Countb(%v): %v", v, err)
		}
	}
	t0("2K", 2048)
	t0("62 M", 65_011_712)
	t0(" 7 Gi", 7_516_192_768)
}
