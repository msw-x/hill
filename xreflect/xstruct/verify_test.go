package xstruct

import (
	"testing"

	"github.com/msw-x/hill/xerr"
)

func TestVerify(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		wantErr bool
		errType string
	}{
		{
			name:    "valid struct",
			input:   struct{ Name string }{Name: "test"},
			wantErr: false,
		},
		{
			name:    "struct pointer",
			input:   &struct{ Name string }{Name: "test"},
			wantErr: false,
		},
		{
			name:    "nil",
			input:   nil,
			wantErr: true,
			errType: "IsNotStructError",
		},
		{
			name:    "string",
			input:   "not a struct",
			wantErr: true,
			errType: "IsNotStructError",
		},
		{
			name:    "int",
			input:   42,
			wantErr: true,
			errType: "IsNotStructError",
		},
		{
			name:    "slice",
			input:   []string{"a", "b"},
			wantErr: true,
			errType: "IsNotStructError",
		},
		{
			name:    "map",
			input:   map[string]int{"a": 1},
			wantErr: true,
			errType: "IsNotStructError",
		},
		{
			name:    "empty struct",
			input:   struct{}{},
			wantErr: false,
		},
		{
			name: "complex struct",
			input: struct {
				Name    string
				Age     int
				Address struct {
					Street string
					City   string
				}
			}{
				Name: "John",
				Age:  30,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Verify(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Verify() expected error, got nil")
				}
				if tt.errType != "" {
					switch tt.errType {
					case "IsNotStructError":
						if !xerr.As[*IsNotStructError](err) {
							t.Errorf("Verify() error = %v, want IsNotStructError", err)
						}
					}
				}
			} else {
				if err != nil {
					t.Errorf("Verify() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestIsNotStructError_Error(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		expect string
	}{
		{
			name:   "simple value",
			value:  "int",
			expect: "int is not struct",
		},
		{
			name:   "complex value",
			value:  "[]string",
			expect: "[]string is not struct",
		},
		{
			name:   "empty value",
			value:  "",
			expect: " is not struct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &IsNotStructError{Value: tt.value}
			if got := err.Error(); got != tt.expect {
				t.Errorf("IsNotStructError.Error() = %v, want %v", got, tt.expect)
			}
		})
	}
}

func TestVerify_NestedStructs(t *testing.T) {
	type Nested struct {
		Field string
	}

	type Container struct {
		Nested Nested
		Ptr    *Nested
	}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{
			name:    "nested struct",
			input:   Container{Nested: Nested{Field: "test"}},
			wantErr: false,
		},
		{
			name:    "nested struct pointer",
			input:   &Container{Nested: Nested{Field: "test"}},
			wantErr: false,
		},
		{
			name:    "nil nested pointer",
			input:   Container{Ptr: nil},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Verify(tt.input)
			if tt.wantErr && err == nil {
				t.Errorf("Verify() expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Verify() unexpected error: %v", err)
			}
		})
	}
}

func TestVerify_InterfaceTypes(t *testing.T) {
	var iface interface{} = "string"
	var ifaceStruct interface{} = struct{}{}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{
			name:    "interface with string",
			input:   iface,
			wantErr: true,
		},
		{
			name:    "interface with struct",
			input:   ifaceStruct,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Verify(tt.input)
			if tt.wantErr && err == nil {
				t.Errorf("Verify() expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Verify() unexpected error: %v", err)
			}
		})
	}
}
