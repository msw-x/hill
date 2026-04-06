package xlog

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/msw-x/hill/xos"
)

type Dir struct {
	Pen

	Path      string
	AppName   string
	Ext       string
	FileSize  int64
	FileTime  time.Duration
	DaysCount int
	TotalSize int64
	LockInit  bool

	f     *os.File
	fsize int64
	ftime time.Time
	iname string
}

func (o *Dir) Init(v Options, onFail func(error)) *Options {
	return o.Pen.Init(Ink{
		Options: v,
		Fail:    onFail,
		Open:    o.open,
		Write:   o.write,
	})
}

func (o *Dir) Close() {
	if o.f != nil {
		o.f.Sync()
		o.f.Close()
	}
}

func (o *Dir) open() error {
	return o.openfile()
}

func (o *Dir) write(l Level, s string) (err error) {
	n := len(s)
	if o.fsizeExceeded(n) || o.ftimeExceeded() {
		o.f.Sync()
		o.f.Close()
		err = o.openfile()
	}
	if o.f != nil {
		n, err = o.f.WriteString(s)
		o.fsize += int64(n)
	}
	return
}

func (o *Dir) fname() (s string) {
	ts := o.Pen.Now()
	dir := path.Join(o.Path, ts.Format("2006-01-02"))
	name := path.Join(dir, ts.Format("2006-01-02--15-04-05")+o.app())
	s = name + o.ext()
	if xos.Exist(s) {
		s = name + o.pid() + o.ext()
	}
	if o.f == nil && o.LockInit {
		o.iname = filepath.Base(s)
	}
	return
}

func (o *Dir) app() (s string) {
	if o.AppName != "" {
		s = "@" + o.AppName
	}
	if o.f != nil {
		s += ".~"
	}
	return
}

func (o *Dir) ext() string {
	if o.Ext == "" {
		return ".log"
	}
	return o.Ext
}

func (o *Dir) pid() string {
	return fmt.Sprintf(".%d", os.Getpid())
}

func (o *Dir) openfile() (err error) {
	o.rotate()
	o.ftime = time.Now()
	o.f, err = OpenFile(o.fname(), os.O_EXCL)
	return
}

func (o *Dir) fsizeExceeded(n int) bool {
	return o.FileSize != 0 && (o.fsize+int64(n)) > o.FileSize
}

func (o *Dir) ftimeExceeded() bool {
	return o.FileTime != 0 && time.Since(o.ftime) > o.FileTime
}

func (o *Dir) rotate() {
	if o.DaysCount > 0 || o.TotalSize > 0 {
		dirs := scan(o.Path)
		if o.DaysCount > 0 && dirs.count() >= o.DaysCount {
			dirs.removeByCount(dirs.count()-o.DaysCount, o.iname)
		}
		if o.TotalSize > 0 && dirs.size() > o.TotalSize {
			dirs.removeBySize(dirs.size()-o.TotalSize, o.iname)
		}
	}
}
