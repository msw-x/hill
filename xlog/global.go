package xlog

import "time"

var global *Log

func init() {
	global = NewIsolated("")
	global.SetDefault()
}

func New(name string) *Log {
	return global.New(name)
}

func NewIsolated(name string) *Log {
	o := new(Log)
	o.name = name
	o.gomap.init()
	o.stat.init()
	return o
}

func Close() {
	global.Close()
}

func Global() *Log {
	return global
}

func SetEnable(v bool) *Log {
	return global.SetEnable(v)
}

func SetLevel(v Level) *Log {
	return global.SetLevel(v)
}

func SetEnableGoID(v bool) *Log {
	return global.SetEnableGoID(v)
}

func SetEnableStat(v bool) *Log {
	return global.SetEnableStat(v)
}

func SetLocation(v *time.Location) *Log {
	return global.SetLocation(v)
}

func SetSyncMode(v bool) *Log {
	return global.SetSyncMode(v)
}

func SetCapacity(v int) *Log {
	return global.SetCapacity(v)
}

func Stat() Stats {
	return global.Stat()
}

func Empty() bool {
	return global.Empty()
}

func AddWriter(w Writer) *Options {
	return global.AddWriter(w)
}

func GetWriter(w Writer) Writer {
	return global.GetWriter(w)
}

func WriterStat(w Writer) Stats {
	return global.WriterStat(w)
}

func Print(l Level, v ...any) {
	global.Print(l, v...)
}

func Printf(l Level, f string, v ...any) {
	global.Printf(l, f, v...)
}

func Trace(v ...any) {
	global.Trace(v...)
}

func Tracef(f string, v ...any) {
	global.Tracef(f, v...)
}

func Debug(v ...any) {
	global.Debug(v...)
}

func Debugf(f string, v ...any) {
	global.Debugf(f, v...)
}

func Info(v ...any) {
	global.Info(v...)
}

func Infof(f string, v ...any) {
	global.Infof(f, v...)
}

func Warning(v ...any) {
	global.Warning(v...)
}

func Warningf(f string, v ...any) {
	global.Warningf(f, v...)
}

func Error(v ...any) {
	global.Error(v...)
}

func Errorf(f string, v ...any) {
	global.Errorf(f, v...)
}

func Critical(v ...any) {
	global.Critical(v...)
}

func Criticalf(f string, v ...any) {
	global.Criticalf(f, v...)
}
