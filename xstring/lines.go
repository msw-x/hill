package xstring

import "strings"

func SplitLines(s string) (l []string) {
	return strings.Split(s, "\n")
}

func JoinLines(l []string) string {
	return strings.Join(l, "\n")
}
