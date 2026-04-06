package xstring

import (
	"testing"
)

func TestMd5(t *testing.T) {
	t0 := func(v, e string) {
		r := Md5(v)
		if r != e {
			t.Errorf("Md5(%q) = %q; expected: %q", v, r, e)
		}
	}
	t0("", "d41d8cd98f00b204e9800998ecf8427e")
	t0("hello", "5d41402abc4b2a76b9719d911017c592")
	t0("one two three four five six seven eight nine ten", "2d569ebddb948bd9c2c8e4c379d91413")
}

func TestSha1(t *testing.T) {
	t0 := func(v, e string) {
		r := Sha1(v)
		if r != e {
			t.Errorf("Sha1(%q) = %q; expected: %q", v, r, e)
		}
	}
	t0("", "da39a3ee5e6b4b0d3255bfef95601890afd80709")
	t0("hello", "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d")
	t0("one two three four five six seven eight nine ten", "e80259d22967c35253fe315901b88fa843e99f44")
}
