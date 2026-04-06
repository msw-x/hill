package xhttp

import "github.com/msw-x/hill/xstring"

func JoinPath(s ...any) string {
	return xstring.ConcatWith("/", s...)
}
