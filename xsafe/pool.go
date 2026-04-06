package xsafe

type Pool struct {
	s Safe
	l []func()
}

func NewPool() *Pool {
	o := new(Pool)
	o.s = New()
	return o
}

func (o *Pool) OnRecover(r func()) *Pool {
	o.s.Recover = r
	return o
}

func (o *Pool) Add(f func()) *Pool {
	o.l = append(o.l, f)
	return o
}

func (o *Pool) Run(n int) {
	c := make(chan func(), len(o.l)+1)
	for _, f := range o.l {
		c <- f
	}
	o.s.Gon(n, func() {
		for {
			select {
			case f := <-c:
				f()
			default:
				return
			}
		}
	})
}
