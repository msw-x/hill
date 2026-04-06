package app

import (
	"github.com/msw-x/hill/xerr"
	"github.com/msw-x/hill/xlog"
)

func Main(f func()) {
	defer exit()
	defer xlog.Close()
	defer xerr.Recover(fatal)
	f()
}
