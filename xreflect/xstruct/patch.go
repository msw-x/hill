package xstruct

import (
	"fmt"
	"reflect"

	"github.com/msw-x/hill/xreflect"
)

func Patch(src, dst any) (err error) {
	s := xreflect.Value(src)
	d := xreflect.Value(dst)
	if d.Kind() != reflect.Ptr {
		err = patchError("destination is not pointer", d.Type().Name())
		return
	}
	var ok bool
	s, ok = xreflect.Deref(s)
	if !ok {
		return
	}
	d, ok = xreflect.Deref(d)
	if !ok {
		return
	}
	err = Verify(s)
	if err != nil {
		return
	}
	err = Verify(d)
	if err != nil {
		return
	}
	return patch(s, d)
}

func patch(src, dst reflect.Value) (err error) {
	walk(src, func(v reflect.Value, f reflect.StructField) bool {
		s, ok := xreflect.Deref(v)
		if ok {
			d := dst.FieldByName(f.Name)
			seterr := func(what string) {
				err = patchFieldError(dst.Type().Name(), f.Name, what)
			}
			if d.IsValid() {
				if s.Kind() == reflect.Struct {
					if d.Kind() == reflect.Struct {
						err = patch(s, d)
					} else {
						seterr("is not struct")
					}
				} else {
					if d.CanSet() {
						d.Set(s)
					} else {
						seterr("can not set")
					}
				}
			} else {
				seterr("not found")
			}
		}
		return err == nil
	})
	return
}

type PatchError struct {
	Description string
	Value       string
}

func (o *PatchError) Error() string {
	return fmt.Sprintf("%s: %s", o.Description, o.Value)
}

func patchError(d, v string) error {
	return newErr(Patch, &PatchError{Description: d, Value: v})
}

type PatchFieldError struct {
	Struct string
	Field  string
	What   string
}

func (o *PatchFieldError) Error() string {
	return fmt.Sprintf("field %s %s in %s", o.Field, o.What, o.Struct)
}

func patchFieldError(s, f, w string) error {
	return newErr(Patch, &PatchFieldError{Struct: s, Field: f, What: w})
}
