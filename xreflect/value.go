package xreflect

import "reflect"

func Value(v any) reflect.Value {
	r, ok := v.(reflect.Value)
	if ok {
		return r
	}
	return reflect.ValueOf(v)
}
