package xerr

import "errors"

func As[T error](err error) bool {
	var v T
	return errors.As(err, &v)
}
