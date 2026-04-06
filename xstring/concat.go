package xstring

import (
	"fmt"
	"strings"
)

func Concat(v ...any) string {
	return ConcatWith(" ", v...)
}

func ConcatWith(s string, v ...any) string {
	return ConcatSliceWith(s, v[:])
}

func ConcatSlice[T any](v []T) string {
	return ConcatSliceWith(" ", v)
}

func ConcatSliceWith[T any](s string, v []T) string {
	var l []string
	for _, a := range v {
		e := fmt.Sprint(a)
		if e != "" {
			l = append(l, e)
		}
	}
	return strings.Join(l, s)
}
