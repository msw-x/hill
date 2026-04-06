package xlog

import (
	"os"
	"path/filepath"

	"github.com/msw-x/hill/xos"
)

type File struct {
	Pen

	Name   string
	Append bool

	f *os.File
}

func (o *File) Init(v Options, onFail func(error)) *Options {
	return o.Pen.Init(Ink{
		Options: v,
		Fail:    onFail,
		Open:    o.open,
		Write:   o.write,
	})
}

func (o *File) Close() {
	if o.f != nil {
		o.f.Sync()
		o.f.Close()
	}
}

func (o *File) open() (err error) {
	var flag int
	if o.Append {
		flag = os.O_APPEND
	} else {
		flag = os.O_TRUNC
	}
	o.f, err = OpenFile(o.Name, flag)
	return
}

func (o *File) write(l Level, s string) (err error) {
	_, err = o.f.WriteString(s)
	return
}

func OpenFile(name string, flag int) (f *os.File, err error) {
	err = xos.Mkdir(filepath.Dir(name))
	if err != nil {
		return
	}
	flag = os.O_CREATE | os.O_WRONLY | flag
	return os.OpenFile(name, flag, 0600)
}
