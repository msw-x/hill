package xstruct

import (
	"reflect"

	"github.com/msw-x/hill/xreflect"
)

func Walk(s any, f func(reflect.Value, reflect.StructField) bool) (err error) {
	v, ok := xreflect.Deref(xreflect.Value(s))
	if ok {
		err = Verify(v)
		if err == nil {
			walk(v, f)
		}
	}
	return
}

func walk(v reflect.Value, f func(reflect.Value, reflect.StructField) bool) {
	for i := 0; i < v.NumField(); i++ {
		if !f(v.Field(i), v.Type().Field(i)) {
			break
		}
	}
	return
}
