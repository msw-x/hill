package xerr

import (
	"fmt"

	"github.com/msw-x/hill/xruntime"
)

type E struct {
	Fn  string
	Err error
}

func (o *E) Error() string {
	return fmt.Sprintf("%s: %s", o.Fn, o.Err.Error())
}

func (o *E) Unwrap() error {
	return o.Err
}

func New(fn any, err error) E {
	return E{Fn: xruntime.FuncMidName(fn), Err: err}
}
