package xtime

import (
	"testing"
	"time"

	"github.com/msw-x/hill/xruntime"
)

func TestDisplay(t *testing.T) {
	tf := func(f func(time.Duration) string, v time.Duration, e string) {
		r := f(v)
		if r != e {
			t.Errorf("%s(%v) = %q; expected: %q", xruntime.FuncName(f), v, r, e)
		}
	}
	t0 := func(v time.Duration, e string, eDays string, eMs string, eAuto string) {
		tf(Display, v, e)
		tf(DisplayDays, v, eDays)
		tf(DisplayMs, v, eMs)
		tf(DisplayAuto, v, eAuto)
	}
	t0(220*time.Microsecond, "00:00:00", "00:00:00", "00:00:00.000", "0 ms")
	t0(64*time.Millisecond, "00:00:00", "00:00:00", "00:00:00.064", "64 ms")
	t0(time.Second, "00:00:01", "00:00:01", "00:00:01.000", "1 s")
	t0(56*time.Second, "00:00:56", "00:00:56", "00:00:56.000", "56 s")
	t0(75*time.Minute, "01:15:00", "01:15:00", "01:15:00.000", "01:15:00")
	t0(32*time.Hour+7*time.Minute+6*time.Second, "32:07:06", "1 day 08:07:06", "32:07:06.000", "1 day 08:07:06")
	t0(200*time.Hour+7*time.Minute+6*time.Second, "200:07:06", "8 days 08:07:06", "200:07:06.000", "8 days 08:07:06")
}
