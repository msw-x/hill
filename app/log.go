package app

import "github.com/msw-x/hill/xlog"

var log *xlog.Log

var LogWriter xlog.Writer

func Log() *xlog.Log {
	if log == nil {
		log = xlog.New("app")
	}
	return log
}
