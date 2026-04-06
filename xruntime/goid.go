package xruntime

import (
	"bytes"
	"runtime"
	"strconv"
)

func GoID() int {
	b := make([]byte, 32)
	b = b[:runtime.Stack(b, false)]
	prefix := []byte("goroutine ")
	if bytes.HasPrefix(b, prefix) {
		b = bytes.TrimPrefix(b, prefix)
		i := bytes.IndexByte(b, ' ')
		if i > 0 {
			b = b[:i]
			n, err := strconv.Atoi(string(b))
			if err == nil {
				return n
			}
		}
	}
	return -1
}
