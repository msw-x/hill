package xlog

import (
	"fmt"
	"time"

	"github.com/msw-x/hill/xfmt"
	"github.com/msw-x/hill/xstring"
	"github.com/msw-x/hill/xtime"
)

type Stats struct {
	InitedAt   time.Time
	Size       uint
	Trace      uint
	Debug      uint
	Info       uint
	Warning    uint
	Error      uint
	Critical   uint
	Drops      uint
	Goroutines int
}

func (o *Stats) init() {
	o.InitedAt = time.Now()
}

func (o *Stats) Push(level Level, size int) {
	o.Size += uint(size)
	switch level {
	case LevelTrace:
		o.Trace++
	case LevelDebug:
		o.Debug++
	case LevelInfo:
		o.Info++
	case LevelWarning:
		o.Warning++
	case LevelError:
		o.Error++
	case LevelCritical:
		o.Critical++
	}
}

func (o Stats) Empty() bool {
	return o.Size == 0
}

func (o Stats) String() string {
	var l []string
	if o.Size > 0 {
		l = append(l, xfmt.Int(" .i|B", o.Size))
	}
	if o.Goroutines > 0 {
		l = append(l, fmt.Sprintf("go[%d]", o.Goroutines))
	}
	if o.Drops > 0 {
		l = append(l, fmt.Sprintf("drops[%d]", o.Drops))
	}
	f := func(level Level, n uint) {
		if n > 0 {
			l = append(l, fmt.Sprintf("%v[%s]", level.Laconic(), xfmt.Int(".", n)))
		}
	}
	f(LevelTrace, o.Trace)
	f(LevelDebug, o.Debug)
	f(LevelInfo, o.Info)
	f(LevelWarning, o.Warning)
	f(LevelError, o.Error)
	f(LevelCritical, o.Critical)
	s := xstring.JoinSlice(l)
	if !o.InitedAt.IsZero() {
		t := xtime.DisplayAuto(time.Since(o.InitedAt))
		s = xstring.ConcatWith(" | ", t, s)
	}
	return s
}
