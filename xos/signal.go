package xos

import (
	"os"
	"os/signal"
	"syscall"
)

func Signal(signals ...os.Signal) <-chan os.Signal {
	c := make(chan os.Signal, 1)
	signal.Notify(c, signals...)
	return c
}

func WaitSignal(signals ...os.Signal) os.Signal {
	return <-Signal(signals...)
}

func Interrupt() <-chan os.Signal {
	return Signal(os.Interrupt, os.Kill, syscall.SIGTERM, syscall.SIGABRT)
}

func WaitInterrupt() os.Signal {
	return <-Interrupt()
}
