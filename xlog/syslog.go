package xlog

import "log/syslog"

type Syslog struct {
	Pen

	Priority syslog.Priority
	AppName  string

	w *syslog.Writer
}

func (o *Syslog) Init(v Options, onFail func(error)) *Options {
	return o.Pen.Init(Ink{
		Options: v,
		Fail:    onFail,
		Open:    o.open,
		Write:   o.write,
		Thin:    true,
	})
}

func (o *Syslog) Close() {
	if o.w != nil {
		o.w.Close()
	}
}

func (o *Syslog) open() (err error) {
	o.w, err = syslog.New(o.Priority, o.AppName)
	return
}

func (o *Syslog) write(l Level, s string) (err error) {
	var f func(string) error
	switch l {
	case LevelDebug:
		f = o.w.Debug
	case LevelInfo:
		f = o.w.Info
	case LevelWarning:
		f = o.w.Warning
	case LevelError:
		f = o.w.Err
	case LevelCritical:
		f = o.w.Crit
	}
	if f != nil {
		err = f(s)
	}
	return
}
