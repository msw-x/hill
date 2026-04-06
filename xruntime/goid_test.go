package xruntime

import "testing"

func TestGoID(t *testing.T) {
	r := GoID()
	ok := r > 1 && r < 20
	if !ok {
		t.Errorf("GoID = %d", r)
	}
}
