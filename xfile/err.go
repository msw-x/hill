package xfile

import (
	"fmt"

	"github.com/msw-x/hill/xerr"
)

type Error struct {
	xerr.E
	Path string
}

func (o *Error) Error() string {
	path := ""
	if o.Path != "" {
		path = fmt.Sprintf("%s: ", o.Path)
	}
	return fmt.Sprintf("%s: %s%s", o.Fn, path, o.Err.Error())
}

func newErr(fn any, path string, err error) *Error {
	return &Error{E: xerr.New(fn, err), Path: path}
}
