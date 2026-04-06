package xstruct

import "reflect"

func Pass(v any, f func(reflect.Value, reflect.StructField)) {
	Walk(v, func(rv reflect.Value, sf reflect.StructField) bool {
		f(rv, sf)
		return true
	})
}
