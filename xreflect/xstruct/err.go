package xstruct

import "github.com/msw-x/hill/xerr"

type Error struct {
	xerr.E
}

func newErr(fn any, err error) *Error {
	return &Error{E: xerr.New(fn, err)}
}
