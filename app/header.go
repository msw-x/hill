package app

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/msw-x/hill/xreflect/xstruct"
)

var Header LogHeader = LogHeader{
	Main: true,
	Conf: true,
	Env:  false,
}

type LogHeader struct {
	Main bool
	Conf bool
	Env  bool
}

var ShowConfEnvName bool

func (o LogHeader) Print(c Conf, fromEnv []string) {
	if o.Main {
		o.printMain()
	}
	if o.Conf {
		o.printConf(c, fromEnv)
	}
	if o.Env {
		o.printEnv()
	}
}

func (o LogHeader) printMain() {
	o.printOpt("version", Version)
	o.printOpt("pid", Pid())
	o.printOpt("os", Os())
	o.printOpt("arch", Arch())
	h := Hw()
	o.printOpt("cpu", h.Cpu())
	o.printOpt("ram", h.Ram())
	o.printOpt("disk", h.Disk())
	o.printOpt("name", Name())
	dir := Dir()
	pwd := Pwd()
	o.printOpt("path", dir)
	if dir != pwd {
		o.printOpt("pwd", pwd)
	}
	n := "conf"
	if ConfFormat != "" {
		n += fmt.Sprintf("[%s]", ConfFormat)
	}
	o.printOpt(n, ConfFile)
}

func (o LogHeader) printConf(c Conf, fromEnv []string) {
	root := "conf"
	pt := "."
	var pass func(string, any)
	pass = func(parent string, s any) {
		xstruct.Pass(s, func(v reflect.Value, f reflect.StructField) {
			name := parent + pt + f.Name
			typeName := f.Type.String()
			if v.Kind() == reflect.Ptr {
				if !v.IsNil() {
					v = v.Elem()
				}
			}
			if v.Kind() == reflect.Struct {
				if f.Anonymous {
					name = parent
				}
				pass(name, v.Interface())
			} else {
				s := name
				env := envName(strings.TrimPrefix(name, root+pt))
				if ShowConfEnvName {
					s += "|" + env
				}
				if typeName != "" {
					s += "[" + typeName + "]"
				}
				if slices.Contains(fromEnv, env) {
					s += "=env"
				}
				Log().Info(s+":", v.Interface())
			}
		})
	}
	pass(root, c)
}

func (o LogHeader) printEnv() {
	for _, v := range Environ() {
		o.printVal("env", v)
	}
}

func (o LogHeader) printVal(name string, val any) {
	Log().Info(name+":", val)
}

func (o LogHeader) printOpt(name string, val any) {
	s := fmt.Sprint(val)
	if s != "" && s != "0" {
		o.printVal(name, s)
	}
}

func timezone(loc *time.Location) string {
	now := time.Now()
	if loc != nil {
		now = now.In(loc)
	}
	tzName, tzOffset := now.Zone()
	return fmt.Sprintf("%s (%+d)", tzName, tzOffset/(60*60))
}
