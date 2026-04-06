package xsafe

import (
	"sync"

	"github.com/msw-x/hill/xerr"
)

type Safe struct {
	Recover func()
}

func New() Safe {
	return safe
}

func (o Safe) Call(f func()) {
	defer o.Recover()
	f()
}

func (o Safe) Go(f func()) {
	go o.Call(f)
}

func (o Safe) Gon(n int, f func()) {
	var wg sync.WaitGroup
	for i := 0; i != n; i++ {
		wg.Go(func() {
			o.Call(f)
		})
	}
	wg.Wait()
}

var safe Safe

func init() {
	safe.Recover = xerr.RecoverPrint // stack trace тоже нужен...
}
