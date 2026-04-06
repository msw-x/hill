package parse

import (
	"math"
	"strings"
)

func Count(s string) (int64, error) {
	return count(s, 1000)
}

func Countb(s string) (int64, error) {
	return count(s, 1024)
}

func count(s string, base int) (v int64, err error) {
	var m int64
	s = strings.ReplaceAll(s, " ", "")
	if len(s) > 0 {
		var n int
		suf := s[len(s)-1:]
		if suf == "i" {
			s = s[:len(s)-1]
			suf = s[len(s)-1:]
			base = 1024
		}
		switch suf {
		case "K":
			n = 1
		case "M":
			n = 2
		case "G":
			n = 3
		case "T":
			n = 4
		case "P":
			n = 5
		case "E":
			n = 6
		}
		if n > 0 {
			s = s[:len(s)-1]
		}
		m = int64(math.Pow(float64(base), float64(n)))
	}
	v, err = Int64(s)
	v = v * m
	return
}
