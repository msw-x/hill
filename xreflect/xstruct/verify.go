package xstruct

import (
	"fmt"
	"reflect"

	"github.com/msw-x/hill/xreflect"
)

func Verify(s any) (err error) {
	v, _ := xreflect.Deref(xreflect.Value(s))
	if !v.IsValid() || v.Type().Kind() != reflect.Struct {
		err = isNotStructError(v.String())
	}
	return
}

type IsNotStructError struct {
	Value string
}

func (o *IsNotStructError) Error() string {
	return fmt.Sprintf("%s is not struct", o.Value)
}

func isNotStructError(v string) *Error {
	return newErr(Verify, &IsNotStructError{Value: v})
}
