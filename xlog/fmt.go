package xlog

import (
	"fmt"
	"time"
)

type Fmt struct {
	ts       string
	limit    int
	goids    *goids
	location *time.Location
}

func NewFmt(ts string, limit int) *Fmt {
	o := new(Fmt)
	o.ts = ts
	o.limit = limit
	return o
}

func (o *Fmt) SetGoID(enable bool, space string, width int) *Fmt {
	if enable {
		o.goids = new(goids)
		o.goids.init(space, width)
	} else {
		o.goids = nil
	}
	return o
}

func (o *Fmt) SetLocation(v *time.Location) *Fmt {
	o.location = v
	return o
}

func (o *Fmt) Time(v time.Time) string {
	if o.location != nil {
		v = v.In(o.location)
	}
	return v.Format(o.ts)
}

func (o *Fmt) Text(m Message) string {
	s := m.Text
	if m.Name != "" {
		s = fmt.Sprintf("<%s> %s", m.Name, s)
	}
	return s
}

func (o *Fmt) Message(m Message) string {
	l := m.Level.Laconic()
	if o.goids != nil {
		l = fmt.Sprintf("%s|%s", o.goids.fmt(m.GoID), l)
	}
	s := m.Text
	if m.Name != "" {
		s = fmt.Sprintf("<%s> %s", m.Name, s)
	}
	s = fmt.Sprintf("%s [%s] %s\n", o.Time(m.Time), l, s)
	if len(s) > o.limit {
		s = s[:o.limit]
	}
	return s
}

func (o *Fmt) Goroutines() int {
	if o.goids == nil {
		return 0
	}
	return o.goids.count()
}

func (o *Fmt) Now() time.Time {
	v := time.Now()
	if o.location != nil {
		v = v.In(o.location)
	}
	return v
}
