package xstring

import (
	"crypto/md5"
	"crypto/sha1"

	"github.com/msw-x/hill/xfmt"
)

func Md5b(s string) []byte {
	h := md5.New()
	h.Write([]byte(s))
	return h.Sum(nil)
}

func Sha1b(s string) []byte {
	h := sha1.New()
	h.Write([]byte(s))
	return h.Sum(nil)
}

func Md5(s string) string {
	return xfmt.Hex(Md5b(s))
}

func Sha1(s string) string {
	return xfmt.Hex(Sha1b(s))
}
