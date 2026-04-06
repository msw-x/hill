package parse

import "encoding/hex"

func Hex(s string) ([]byte, error) {
	return hex.DecodeString(s)
}
