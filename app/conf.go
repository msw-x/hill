package app

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/iancoleman/strcase"
	"github.com/msw-x/hill/ext"
	"github.com/msw-x/hill/xfile"
	"github.com/msw-x/hill/xfmt/parse"
	"github.com/msw-x/hill/xlog"
	"github.com/msw-x/hill/xreflect"
	"github.com/msw-x/hill/xreflect/xstruct"
	"github.com/msw-x/hill/xstring"
	"github.com/msw-x/hill/xtime"
)

var ConfFormat string = ""

var ConfFile string = ""

var ReadConf func(string, any) error = DefaultReadConf

var EnvConfPrefix = envConfPrefix()

func DefaultReadConf(fname string, v any) (err error) {
	switch ConfFormat {
	case "toml":
		err = xfile.ReadToml(fname, v)
	case "yaml":
		err = xfile.ReadYaml(fname, v)
	case "json":
		err = xfile.ReadJson(fname, v)
	case "xml":
		err = xfile.ReadXml(fname, v)
	default:
		err = invalidFormat(DefaultReadConf, ConfFormat)
	}
	return
}

type LogConf struct {
	Level     string
	Dir       string
	File      string
	Syslog    string // level
	Console   string // level
	StdErr    string // level
	GoId      bool
	SyncMode  bool
	Timezone  string
	FileSize  string // file size limit
	FileTime  string // file time limit
	LockInit  bool   // rotate: don't remove initial log file
	DaysCount int    // rotate: days (dirs) count limit
	TotalSize string // rotate: log dirs size limit
}

type BaseConf struct {
	Log LogConf
}

func (o BaseConf) Base() BaseConf {
	return o
}

type Conf interface {
	Base() BaseConf
}

type EnvError struct {
	Name string
	Type reflect.Type
	Err  error
}

func (o *EnvError) Error() string {
	return fmt.Sprintf("env %s (%s): %s", o.Name, o.Type.String(), o.Err.Error())
}

func (o *EnvError) Unwrap() error {
	return o.Err
}

func envError(n string, t reflect.Type, err error) *EnvError {
	return &EnvError{Name: n, Type: t, Err: err}
}

func initConf() {
	initFormat := func(f string) {
		if ConfFormat == "" {
			ConfFormat = f
			if ConfFormat == "" {
				ConfFormat = "toml"
			}
		}
		ConfFormat = strings.ToLower(ConfFormat)
	}
	if ConfFile == "" {
		initFormat("")
		ConfFile = ext.Replace(Executable(), "."+ConfFormat)
	} else {
		initFormat(ext.Bare(ConfFile))
	}
}

const splitter = "_"

func envConfPrefix() string {
	return strings.ReplaceAll(strings.ToUpper(Name()), " ", splitter)
}

func envName(name string) string {
	return strcase.ToScreamingSnake(xstring.ConcatWith(splitter, EnvConfPrefix, name))
}

func envConf(c any) (l []string, err error) {
	var walk func(string, any)
	walk = func(parent string, s any) {
		xstruct.Walk(s, func(v reflect.Value, f reflect.StructField) bool {
			name := f.Name
			if parent != "" {
				name = parent + splitter + name
			}
			isNill := false
			if v.Kind() == reflect.Ptr {
				if v.IsNil() {
					isNill = true
				} else {
					v = v.Elem()
				}
			}
			if v.Kind() == reflect.Struct {
				if !isNill {
					if f.Anonymous {
						name = parent
					}
					walk(name, v)
				}
			} else {
				name = envName(name)
				if value, exists := os.LookupEnv(name); exists {
					l = append(l, name)
					err = xreflect.SetString(v, value)
					if err != nil {
						err = envError(name, f.Type, err)
					}
				}
			}
			return err == nil
		})
	}
	walk("", c)
	return
}

func applyConf[T Conf]() (conf T, fromEnv []string, err error) {
	if ReadConf == nil {
		return
	}
	err = ReadConf(ConfFile, &conf)
	if err != nil {
		return
	}
	fromEnv, err = envConf(&conf)
	if err != nil {
		return
	}
	l := conf.Base().Log
	err = setLog(l)
	if err != nil {
		return
	}
	setLogWriter(l)
	return
}

func setLog(v LogConf) (err error) {
	g := xlog.Global()
	g.EnableStat = true
	g.EnableGoID = v.GoId
	g.SyncMode = v.SyncMode
	if v.Level != "" {
		g.Level, err = xlog.ParseLevel(v.Level)
		if err != nil {
			return
		}
	}
	if v.Timezone != "" {
		g.Location, err = xtime.Timezone(v.Timezone)
		if err != nil {
			return
		}
	}
	if v.Dir != "" {
		var fsize int64
		var tsize int64
		var ftime time.Duration
		if v.FileSize != "" {
			fsize, err = parse.Countb(v.FileSize)
			if err != nil {
				return
			}
		}
		if v.TotalSize != "" {
			tsize, err = parse.Countb(v.TotalSize)
			if err != nil {
				return
			}
		}
		if v.FileTime != "" {
			ftime, err = xtime.ParseDuration(v.FileTime)
			if err != nil {
				return
			}
		}
		xlog.AddWriter(&xlog.Dir{
			Path:      v.Dir,
			AppName:   Name(),
			FileSize:  fsize,
			FileTime:  ftime,
			DaysCount: v.DaysCount,
			TotalSize: tsize,
			LockInit:  v.LockInit,
		}).SetEnableStat(true)
	}
	if v.File != "" {
		xlog.AddWriter(&xlog.File{Name: v.File}).SetEnableStat(true)
	}
	if v.Syslog != "" {
		var level xlog.Level
		level, err = xlog.ParseLevel(v.Syslog)
		if err != nil {
			return
		}
		xlog.AddWriter(&xlog.Syslog{AppName: Name()}).SetLevel(level).SetEnableStat(true)
	}
	if v.Console == "" && v.StdErr != "" {
		v.Console = v.StdErr
	}
	if v.Console != "" {
		var mainLevel xlog.Level
		var stdErrLevel xlog.Level
		mainLevel, err = xlog.ParseLevel(v.Console)
		if err != nil {
			return
		}
		if v.StdErr != "" {
			stdErrLevel, err = xlog.ParseLevel(v.StdErr)
			if err != nil {
				return
			}
		}
		xlog.AddWriter(&xlog.Console{StdErr: stdErrLevel}).SetLevel(mainLevel).SetEnableStat(true)
	}
	return
}

func setLogWriter(v LogConf) {
	if v.Console != "" {
		LogWriter = new(xlog.Console)
	}
	if v.Syslog != "" {
		LogWriter = new(xlog.Syslog)
	}
	if v.File != "" {
		LogWriter = new(xlog.File)
	}
	if v.Dir != "" {
		LogWriter = new(xlog.Dir)
	}
}
