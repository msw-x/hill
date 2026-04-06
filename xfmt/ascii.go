package xfmt

import "strings"

func IsAscii(b byte) bool {
	return b >= 32 && b <= 126
}

func AsciiByte(b byte) byte {
	if IsAscii(b) {
		return b
	} else {
		return '.'
	}
}

func Ascii(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b))
	for _, v := range b {
		sb.WriteByte(AsciiByte(v))
	}
	return sb.String()
}
