package xfmt

import (
	"fmt"
	"reflect"
	"strings"
)

func Any(v any) string {
	return fany(reflect.ValueOf(v))
}

func fany(v reflect.Value) string {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return "nil"
		} else {
			v = v.Elem()
		}
	}
	if s, ok := v.Interface().(interface{ String() string }); ok {
		return s.String()
	}
	var l []string
	var f string
	put := func(s string) { l = append(l, s) }
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			fv := v.Field(i)
			ft := v.Type().Field(i)
			if ft.IsExported() {
				put(fmt.Sprintf("%s:%s", ft.Name, fany(fv)))
			}
		}
		f = "{%s}"
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			put(fany(v.Index(i)))
		}
		f = "[%s]"
	case reflect.Map:
		for _, e := range v.MapKeys() {
			put(fmt.Sprintf("%s:%s", fany(e), fany(v.MapIndex(e))))
		}
		f = "[%s]"
	default:
		return fmt.Sprint(v.Interface())
	}
	return fmt.Sprintf(f, strings.Join(l, " "))
}
