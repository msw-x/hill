package xlog

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/msw-x/hill/xjob"
	"github.com/msw-x/hill/xsync"
)

type Pen struct {
	ink   Ink
	fmt   *Fmt
	err   error
	x     sync.Mutex
	stat  Stats
	queue *xsync.Queue[Message]
	drops atomic.Uint64
	job   *xjob.Job
	open  sync.Once
}

type Ink struct {
	Options
	Fail  func(error)
	Open  func() error
	Write func(Level, string) error
	Thin  bool
}

func (o *Pen) Init(ink Ink) *Options {
	o.ink = ink
	o.stat.init()
	o.ink.onApply = func() {
		o.fmt = NewFmt(o.ink.TsFormat, o.ink.TextLimit).
			SetGoID(o.ink.EnableGoID, o.ink.GoIDSpace, o.ink.GoIDWidth).
			SetLocation(o.ink.Location)
		o.queue = xsync.NewQueue[Message](o.ink.Capacity)
		if o.ink.SyncMode {
			if o.job != nil {
				o.job.Close()
				o.job = nil
			}
		} else {
			if o.job == nil {
				o.job = xjob.New().Loop(o.popAndWrite)
			}
		}
	}
	o.ink.Apply()
	return &o.ink.Options
}

func (o *Pen) Close() {
	if o.job != nil {
		o.job.Close()
		if o.ink.LiteClose {
			o.drops.Add(uint64(o.queue.Size()))
		} else {
			o.flush()
		}
	}
}

func (o *Pen) Write(m Message) {
	if o.ink.Allow(m.Level) {
		if o.ink.SyncMode {
			o.syncWrite(m)
		} else {
			o.asyncWrite(m)
		}
	}
}

func (o *Pen) Error() error {
	return o.err
}

func (o *Pen) Stat() (s Stats) {
	s = o.stat
	if o.ink.EnableStat {
		s.Drops = uint(o.drops.Load())
		s.Goroutines = o.fmt.Goroutines()
	}
	return
}

func (o *Pen) Now() time.Time {
	return o.fmt.Now()
}

func (o *Pen) seterr(err error) {
	o.err = err
	if o.err != nil {
		o.ink.Enable = false
	}
}

func (o *Pen) write(m Message) {
	var s string
	if o.ink.Thin {
		s = o.fmt.Text(m)
	} else {
		s = o.fmt.Message(m)
	}
	o.x.Lock()
	defer o.x.Unlock()
	o.open.Do(func() {
		if o.ink.Open != nil {
			o.seterr(o.ink.Open())
		}
	})
	if o.err == nil && o.ink.Write != nil {
		o.seterr(o.ink.Write(m.Level, s))
		if o.err == nil {
			if o.ink.EnableStat {
				o.stat.Push(m.Level, len(s))
			}
		}
	}
}

func (o *Pen) syncWrite(m Message) {
	o.write(m)
	if o.err != nil {
		if o.ink.Fail != nil {
			o.ink.Fail(o.err)
		}
	}
}

func (o *Pen) asyncWrite(m Message) {
	if !o.queue.TryPush(m) {
		o.drops.Add(1)
	}
}

func (o *Pen) popAndWrite() {
	select {
	case m := <-o.queue.Chan():
		o.syncWrite(m)
	case <-o.job.Done():
	}
}

func (o *Pen) flush() {
	for {
		m, ok := o.queue.TryPop()
		if ok {
			o.syncWrite(m)
		} else {
			break
		}
	}
}
