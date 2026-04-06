package app

import (
	"github.com/msw-x/hill/xerr"
	"github.com/msw-x/hill/xlog"
)

var OnInitError func(error) error

func Run[T Conf](f func(T)) {
	Main(func() {
		initConf()
		if ProcessArgs != nil {
			if ProcessArgs() {
				return
			}
		}
		conf, fromEnv, err := applyConf[T]()
		if OnInitError != nil {
			err = OnInitError(err)
		}
		if err != nil {
			fatal(err)
			return
		}
		defer func() {
			if LogWriter == nil {
				log.Info(xlog.Stat())
			} else {
				log.Info(xlog.WriterStat(LogWriter))
			}
			log.Info("shutdown")
			log.Close()
		}()
		// There is the same call in the main function,
		// but here it is needed so that the shutdown message is after the error message
		defer xerr.Recover(fatal)
		Log()
		log.Info("startup")
		Header.Print(conf, fromEnv)
		f(conf)
	})
}
