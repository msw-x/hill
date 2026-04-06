package xtime

import "time"

type Chrono struct {
	ts time.Time
}

func NewChrono() *Chrono {
	o := new(Chrono)
	o.Reset()
	return o
}

func (o *Chrono) Reset() {
	o.ts = time.Now()
}

func (o Chrono) From() time.Time {
	return o.ts
}

func (o Chrono) Time() time.Duration {
	return time.Since(o.ts)
}

func (o Chrono) String() string {
	return String(o.Time())
}
