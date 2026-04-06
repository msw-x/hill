package xtime

import (
	"math"
	"time"
)

func round(v time.Time, d time.Duration, f func(float64) float64) (r time.Time) {
	i := d.Milliseconds()
	if i > 0 {
		_, z := v.Zone()
		n := int64(z * 1000)
		m := v.UnixMilli() + n
		m = int64(f(float64(m)/float64(i)))*i - n
		r = time.UnixMilli(m).In(v.Location())
	}
	return
}

func Ceil(v time.Time, d time.Duration) time.Time {
	return round(v, d, math.Ceil)
}

func Floor(v time.Time, d time.Duration) time.Time {
	return round(v, d, math.Floor)
}
