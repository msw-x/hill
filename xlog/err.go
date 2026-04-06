package xlog

import "github.com/msw-x/hill/xerr"

type Err struct {
	xerr.E
}

func newErr(fn any, err error) *Err {
	return &Err{E: xerr.New(fn, err)}
}
