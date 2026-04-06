package xtime

import (
	"strings"
	"time"
)

func ClockDuration(t time.Time) time.Duration {
	h, m, s := t.Clock()
	return time.Hour*time.Duration(h) + time.Minute*time.Duration(m) + time.Second*time.Duration(s)
}

func ParseDuration(s string) (r time.Duration, err error) {
	if strings.Contains(s, ":") {
		var t time.Time
		t, err = time.Parse("15:04:05", s)
		if err == nil {
			r = ClockDuration(t)
		}
		return
	}
	return time.ParseDuration(s)
}
