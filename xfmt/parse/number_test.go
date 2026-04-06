package parse

import (
	"testing"
)

func TestInt(t *testing.T) {
	t0 := func(v string, e int) {
		r, err := Int(v)
		if err == nil {
			if r != e {
				t.Errorf("Int(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Int(%v): %v", v, err)
		}
	}
	t1 := func(v string, e int) {
		t0(v, e)
		t0("-"+v, -e)
	}
	t1("3848", 3848)
}

func TestInt64(t *testing.T) {
	t0 := func(v string, e int64) {
		r, err := Int64(v)
		if err == nil {
			if r != e {
				t.Errorf("Int64(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Int64(%v): %v", v, err)
		}
	}
	t1 := func(v string, e int64) {
		t0(v, e)
		t0("-"+v, -e)
	}
	t1("395838355634848", 395838355634848)
}

func TestUint64(t *testing.T) {
	t0 := func(v string, e uint64) {
		r, err := Uint64(v)
		if err == nil {
			if r != e {
				t.Errorf("Uint64(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Uint64(%v): %v", v, err)
		}
	}
	t0("395838355634848", 395838355634848)
}

func TestFloat32(t *testing.T) {
	t0 := func(v string, e float32) {
		r, err := Float32(v)
		if err == nil {
			if r != e {
				t.Errorf("Float32(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Float32(%v): %v", v, err)
		}
	}
	t1 := func(v string, e float32) {
		t0(v, e)
		t0("-"+v, -e)
	}
	t1("3488539.46340", 3488539.46340)
}

func TestFloat64(t *testing.T) {
	t0 := func(v string, e float64) {
		r, err := Float64(v)
		if err == nil {
			if r != e {
				t.Errorf("Float64(%q) = %v; expected: %v", v, r, e)
			}
		} else {
			t.Errorf("Float64(%v): %v", v, err)
		}
	}
	t1 := func(v string, e float64) {
		t0(v, e)
		t0("-"+v, -e)
	}
	t1("3488539.46340", 3488539.46340)
}
