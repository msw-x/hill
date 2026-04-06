package xerr

import (
	"fmt"
	"testing"
)

func TestDump(t *testing.T) {
	t0 := func(v error, e string) {
		r := Dumps(v)
		if r != e {
			t.Errorf("Dumps retuned: %q, expected: %q", r, e)
		}
	}
	t0(fmt.Errorf("invalid: %w", Unimplemented),
		"*fmt.wrapError[invalid: unimplemented] => *errors.errorString[unimplemented]")
}
