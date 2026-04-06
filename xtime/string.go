package xtime

import (
	"strings"
	"time"
)

func String(t time.Duration) string {
	t = Truncate(t)
	s := t.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	return s
}
