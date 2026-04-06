package xerr

import (
	"errors"
	"testing"
)

func TestDiode_Set(t *testing.T) {
	tests := []struct {
		name        string
		initialErr  error
		inputErr    error
		wantErr     error
		wantUpdated bool
	}{
		{
			name:        "set nil when empty",
			initialErr:  nil,
			inputErr:    nil,
			wantErr:     nil,
			wantUpdated: false,
		},
		{
			name:        "set non-nil when empty",
			initialErr:  nil,
			inputErr:    errors.New("error 1"),
			wantErr:     errors.New("error 1"),
			wantUpdated: true,
		},
		{
			name:        "set nil when already has error",
			initialErr:  errors.New("existing error"),
			inputErr:    nil,
			wantErr:     errors.New("existing error"),
			wantUpdated: false,
		},
		{
			name:        "set new error when already has error",
			initialErr:  errors.New("old error"),
			inputErr:    errors.New("new error"),
			wantErr:     errors.New("new error"),
			wantUpdated: true,
		},
		{
			name:        "set same error when already has error",
			initialErr:  errors.New("same error"),
			inputErr:    errors.New("same error"),
			wantErr:     errors.New("same error"),
			wantUpdated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Diode{err: tt.initialErr}

			// Track initial state
			initial := d.Get()

			// Call Set
			got := d.Set(tt.inputErr)

			// Check returned error
			if !Equal(got, tt.wantErr) {
				t.Errorf("Set() returned error = %v, want %v", got, tt.wantErr)
			}

			// Check stored error
			stored := d.Get()
			if !Equal(stored, tt.wantErr) {
				t.Errorf("Get() after Set() = %v, want %v", stored, tt.wantErr)
			}

			// Verify update happened if expected
			if tt.wantUpdated && tt.initialErr != nil {
				if initial != nil && stored != nil && errors.Is(stored, initial) {
					t.Error("Expected error to be updated, but got same error instance")
				}
			}
		})
	}
}

func TestDiode_Get(t *testing.T) {
	tests := []struct {
		name       string
		initialErr error
		wantErr    error
	}{
		{
			name:       "get when empty",
			initialErr: nil,
			wantErr:    nil,
		},
		{
			name:       "get when has error",
			initialErr: errors.New("test error"),
			wantErr:    errors.New("test error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Diode{err: tt.initialErr}
			if got := d.Get(); !Equal(got, tt.wantErr) {
				t.Errorf("Get() = %v, want %v", got, tt.wantErr)
			}
		})
	}
}
