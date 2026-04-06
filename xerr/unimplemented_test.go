package xerr

import (
	"errors"
	"fmt"
	"testing"
)

func TestUnimplemented(t *testing.T) {
	m := "error.Is(err, Unimplemented) = false"
	var err error
	err = Unimplemented
	if !errors.Is(err, Unimplemented) {
		t.Error(m)
	}
	err = fmt.Errorf("invalid: %w", Unimplemented)
	if !errors.Is(err, Unimplemented) {
		t.Error(m)
	}
	err = fmt.Errorf("wrong: %w", err)
	if !errors.Is(err, Unimplemented) {
		t.Error(m)
	}
}
