package xtime

import (
	"testing"
	"time"
)

func TestTruncate(t *testing.T) {
	t0 := func(v time.Duration, e time.Duration) {
		r := Truncate(v)
		if r != e {
			t.Errorf("Truncate(%v) = %v; expected: %v", v, r, e)
		}
	}
	t0(3*time.Second+38*time.Millisecond, 3*time.Second)
	t0(26*time.Millisecond+124*time.Microsecond, 26*time.Millisecond)
	t0(8*time.Microsecond+92*time.Nanosecond, 8*time.Microsecond)
	t0(42, 42*time.Nanosecond)
}
