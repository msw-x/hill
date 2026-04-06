package app

import "github.com/msw-x/hill/xos"

func WaitInterrupt() {
	Log().Info("signal:", xos.WaitInterrupt())
}
