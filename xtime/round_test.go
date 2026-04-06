package xtime

import (
	"testing"
	"time"
)

func TestRound(t *testing.T) {
	t0 := func(v time.Time, d time.Duration, eCeil, eFloor time.Time) {
		r := Ceil(v, d)
		if !r.Equal(eCeil) {
			t.Errorf("Ceil(%v, %v) = %v; expected: %v", v, d, r, eCeil)
		}
		r = Floor(v, d)
		if !r.Equal(eFloor) {
			t.Errorf("Floor(%v, %v) = %v; expected: %v", v, d, r, eFloor)
		}
	}
	t1 := func(vStr, dStr, eCeilStr, eFloorStr string) {
		v, err := time.Parse(time.RFC3339Nano, vStr)
		if err != nil {
			t.Error(err)
		}
		d, err := time.ParseDuration(dStr)
		if err != nil {
			t.Error(err)
		}
		eCeil, err := time.Parse(time.RFC3339Nano, eCeilStr)
		if err != nil {
			t.Error(err)
		}
		eFloor, err := time.Parse(time.RFC3339Nano, eFloorStr)
		if err != nil {
			t.Error(err)
		}
		t0(v, d, eCeil, eFloor)
	}
	t1("2020-02-08T18:21:55.231008+07:00", "1h", "2020-02-08T19:00:00+07:00", "2020-02-08T18:00:00+07:00")
}
