package xlog

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/msw-x/hill/xruntime"
	"github.com/msw-x/hill/xstring"
)

type Log struct {
	Options

	name     string
	lifetime bool
	wparent  func(Message)
	writers  []Writer
	x        sync.Mutex
	gomap    gomap
	stat     Stats
}

func (o *Log) New(name string) *Log {
	if name == "" {
		return o
	}
	if o.name != "" {
		name = fmt.Sprintf("%s.%s", o.name, name)
	}
	v := NewIsolated(name)
	v.Options = CloneOptions(o.Options)
	v.wparent = o.write
	return v
}

func (o *Log) Close() {
	if o.lifetime {
		o.Info("~")
	}
	for _, w := range o.writers {
		w.Close()
	}
}

func (o *Log) ID(v any) *Log {
	if v != nil {
		s := fmt.Sprint(v)
		if s != "" {
			o.name = fmt.Sprintf("%s[%s]", o.name, s)
		}
	}
	return o
}

func (o *Log) Lifetime() *Log {
	o.lifetime = true
	o.Info("+")
	return o
}

func (o *Log) SetEnable(v bool) *Log {
	o.Enable = v
	return o
}

func (o *Log) SetLevel(v Level) *Log {
	o.Level = v
	return o
}

func (o *Log) SetLocation(v *time.Location) *Log {
	o.Location = v
	return o
}

func (o *Log) SetEnableGoID(v bool) *Log {
	o.EnableGoID = v
	return o
}

func (o *Log) SetEnableStat(v bool) *Log {
	o.EnableStat = v
	return o
}

func (o *Log) SetSyncMode(v bool) *Log {
	o.SyncMode = v
	return o
}

func (o *Log) SetCapacity(v int) *Log {
	o.Capacity = v
	return o
}

func (o *Log) Stat() (s Stats) {
	s = o.stat
	if o.EnableStat {
		s.Goroutines = o.gomap.count()
	}
	return
}

func (o *Log) Empty() bool {
	return o.wparent == nil && len(o.writers) == 0
}

func (o *Log) AddWriter(w Writer) *Options {
	o.writers = append(o.writers, w)
	return w.Init(CloneOptions(o.Options), func(err error) {
		o.onWriteFail(w, err)
	})
}

func (o *Log) GetWriter(w Writer) Writer {
	for _, v := range o.writers {
		if reflect.TypeOf(v) == reflect.TypeOf(w) {
			return v
		}
	}
	return nil
}

func (o *Log) LastWriter(w Writer) Writer {
	n := len(o.writers)
	if n == 0 {
		return nil
	} else {
		return o.writers[n-1]
	}
}

func (o *Log) WriterStat(w Writer) (s Stats) {
	w = o.GetWriter(w)
	if w != nil {
		s = w.Stat()
	}
	return
}

func (o *Log) Print(level Level, v ...any) {
	if o.Allow(level) {
		m := o.message(level, v...)
		o.write(m)
	}
}

func (o *Log) Printf(l Level, f string, v ...any) {
	o.Print(l, fmt.Sprintf(f, v...))
}

func (o *Log) Trace(v ...any) {
	o.Print(LevelTrace, v...)
}

func (o *Log) Tracef(f string, v ...any) {
	o.Printf(LevelTrace, f, v...)
}

func (o *Log) Debug(v ...any) {
	o.Print(LevelDebug, v...)
}

func (o *Log) Debugf(f string, v ...any) {
	o.Printf(LevelDebug, f, v...)
}

func (o *Log) Info(v ...any) {
	o.Print(LevelInfo, v...)
}

func (o *Log) Infof(f string, v ...any) {
	o.Printf(LevelInfo, f, v...)
}

func (o *Log) Warning(v ...any) {
	o.Print(LevelWarning, v...)
}

func (o *Log) Warningf(f string, v ...any) {
	o.Printf(LevelWarning, f, v...)
}

func (o *Log) Error(v ...any) {
	o.Print(LevelError, v...)
}

func (o *Log) Errorf(f string, v ...any) {
	o.Printf(LevelError, f, v...)
}

func (o *Log) Critical(v ...any) {
	o.Print(LevelCritical, v...)
}

func (o *Log) Criticalf(f string, v ...any) {
	o.Printf(LevelCritical, f, v...)
}

func (o *Log) message(level Level, v ...any) (m Message) {
	m.Time = time.Now()
	if o.EnableGoID {
		m.GoID = xruntime.GoID()
	}
	m.Level = level
	m.Name = o.name
	m.Text = xstring.Join(v...)
	return
}

func (o *Log) write(m Message) {
	for _, w := range o.writers {
		w.Write(m)
	}
	if o.wparent != nil {
		o.wparent(m)
	}
	if o.EnableStat {
		o.x.Lock()
		defer o.x.Unlock()
		if o.EnableGoID {
			o.gomap.add(m.GoID)
		}
		o.stat.Push(m.Level, 0)
	}
}

func (o *Log) onWriteFail(w Writer, err error) {
	s := "xlog.writer"
	for n, v := range o.writers {
		if v == w {
			s = fmt.Sprintf("%s[%d]", s, n)
			break
		}
	}
	m := o.message(LevelError, fmt.Sprintf("%s %v: %v", s, reflect.TypeOf(w), err))
	for _, v := range o.writers {
		if v != w {
			w.Write(m)
		}
	}
}
