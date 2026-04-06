package xstring

import (
	"fmt"
	"strings"
)

func Join(v ...any) string {
	return JoinWith(" ", v...)
}

func JoinWith(s string, v ...any) string {
	return JoinSliceWith(s, v[:])
}

func JoinSlice[T any](v []T) string {
	return JoinSliceWith(" ", v)
}

func JoinSliceWith[T any](s string, v []T) string {
	l := make([]string, len(v))
	for n, a := range v {
		l[n] = fmt.Sprint(a)
	}
	return strings.Join(l, s)
}
