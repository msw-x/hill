package xfile

import (
	"strconv"
	"strings"

	"github.com/msw-x/hill/xfmt/parse"
)

func ReadInt(path string) (v int, err error) {
	var s string
	s, err = ReadStr(path)
	if err == nil {
		s = strings.TrimSuffix(s, "\n")
		v, err = parse.Int(s)
		if err != nil {
			err = newErr(ReadInt, path, err)
		}
	}
	return
}

func WriteInt(path string, v int) error {
	return WriteStr(path, strconv.Itoa(v))
}
