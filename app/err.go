package app

import (
	"fmt"

	"github.com/msw-x/hill/xerr"
)

type Error struct {
	xerr.E
}

func newErr(fn any, err error) *Error {
	return &Error{E: xerr.New(fn, err)}
}

type InvalidFormat struct {
	Format string
}

func (o *InvalidFormat) Error() string {
	return fmt.Sprintf("invalid format: %s", o.Format)
}

func invalidFormat(fn any, v string) *Error {
	return newErr(fn, &InvalidFormat{Format: v})
}
