package xreflect

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/msw-x/hill/xfmt/parse"
	"github.com/msw-x/hill/xruntime"
)

func SetString(v reflect.Value, s string) (err error) {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			if v.CanSet() {
				v.Set(reflect.New(v.Type().Elem()))
			} else {
				return setStringError(v.Kind(), ErrPtrIsNill)
			}
		}
		v = v.Elem()
	}
	if !v.CanSet() {
		return setStringError(v.Kind(), ErrSetImpossible)
	}
	switch v.Kind() {
	case reflect.Bool:
		var x bool
		x, err = parse.Bool(s)
		if err == nil {
			v.SetBool(x)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var x int64
		x, err = parse.Int64(s)
		if err == nil {
			v.SetInt(x)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var x uint64
		x, err = parse.Uint64(s)
		if err == nil {
			v.SetUint(x)
		}
	case reflect.Float32, reflect.Float64:
		var x float64
		x, err = parse.Float64(s)
		if err == nil {
			v.SetFloat(x)
		}
	case reflect.String:
		v.SetString(s)
	default:
		return setStringError(v.Kind(), ErrSetUnavailable)
	}
	return
}

var ErrPtrIsNill = errors.New("ptr is nil")

var ErrSetImpossible = errors.New("set impossible")

var ErrSetUnavailable = errors.New("set unavailable")

type SetStringError struct {
	Kind reflect.Kind
	Err  error
}

func (o *SetStringError) Error() string {
	return fmt.Sprintf("%s: type kind: %s: %s", xruntime.FuncMidName(SetString), o.Kind, o.Err.Error())
}

func (o *SetStringError) Unwrap() error {
	return o.Err
}

func setStringError(kind reflect.Kind, err error) *SetStringError {
	return &SetStringError{Kind: kind, Err: err}
}
