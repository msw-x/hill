package xsafe

import (
	"sync"
)

type Swarm struct {
	s  Safe
	wg sync.WaitGroup
}

func NewSwarm() *Swarm {
	o := new(Swarm)
	o.s = New()
	return o
}

func (o *Swarm) OnRecover(r func()) *Swarm {
	o.s.Recover = r
	return o
}

func (o *Swarm) Go(f func()) *Swarm {
	o.wg.Go(func() {
		o.s.Call(f)
	})
	return o
}

func (o *Swarm) Wait() {
	o.wg.Wait()
}
