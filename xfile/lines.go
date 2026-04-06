package xfile

import "github.com/msw-x/hill/xstring"

func ReadLines(path string) (v []string, err error) {
	var s string
	s, err = ReadStr(path)
	v = xstring.SplitLines(s)
	return
}

func WriteLines(path string, l []string) error {
	return WriteStr(path, xstring.JoinLines(l))
}
