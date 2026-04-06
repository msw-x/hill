package xlog

import (
	"fmt"

	"github.com/msw-x/hill/xerr"
)

type Console struct {
	Pen

	StdErr Level
}

func (o *Console) Init(v Options, onFail func(error)) *Options {
	return o.Pen.Init(Ink{
		Options: v,
		Fail:    onFail,
		Write:   o.write,
	})
}

func (o *Console) write(l Level, s string) error {
	if l >= o.StdErr {
		xerr.Print(s)
	} else {
		fmt.Print(s)
	}
	return nil
}
