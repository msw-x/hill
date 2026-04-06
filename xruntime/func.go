package xruntime

import (
	"reflect"
	"runtime"
	"strings"
)

func FuncName(f any) string {
	return funcName(f, ".")
}

func FuncMidName(f any) string {
	return funcName(f, "/")
}

func FuncFullName(f any) string {
	if reflect.TypeOf(f).Kind() == reflect.Func {
		return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
	}
	return ""
}

func funcName(f any, s string) string {
	l := strings.Split(FuncFullName(f), s)
	n := len(l)
	if n > 0 {
		return l[n-1]
	}
	return ""
}
