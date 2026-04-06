package parse

import (
	"fmt"
	"strings"
)

func Bool(s string) (v bool, err error) {
	s = strings.ToLower(s)
	switch s {
	case "0", "false", "no", "off", "disable":
		v = false
	case "1", "true", "yes", "on", "enable":
		v = true
	default:
		err = invalidBool(s)
	}
	return
}

type InvalidBool struct {
	Value string
}

func (o *InvalidBool) Error() string {
	return fmt.Sprintf("invalid value: %q", o.Value)
}

func invalidBool(v string) *Error {
	return newErr(Bool, &InvalidBool{Value: v})
}
