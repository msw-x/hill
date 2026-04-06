package app

import (
	"github.com/msw-x/hill/xerr"
	"github.com/msw-x/hill/xlog"
)

func fatal(v any) {
	ExitCode = 1
	s := xerr.StackTrace(v, 2) // 2: for ignore this function and recover parent function
	if xlog.Empty() {
		xerr.Print(s)
	} else {
		xlog.Critical(s)
	}
}
