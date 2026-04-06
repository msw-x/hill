package xerr

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/msw-x/hill/xfmt"
)

func Dumpf(err error, f, r string) (s string) {
	for err != nil {
		t := reflect.TypeOf(err)
		n := "?"
		if t != nil {
			n = t.String()
		}
		if s != "" {
			s += r
		}
		d := xfmt.Any(err)
		if d == "{}" || !strings.HasSuffix(d, "}") {
			d = ""
		}
		s += fmt.Sprintf(f, n, d, err)
		err = errors.Unwrap(err)
	}
	return
}

func Dump(err error, r string) (s string) {
	return Dumpf(err, "%s%s[%v]", r)
}

func Dumpn(err error) string {
	return Dump(err, "\n")
}

func Dumps(err error) string {
	return Dump(err, " => ")
}
