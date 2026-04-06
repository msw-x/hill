package ext

import (
	"testing"
)

func TestDot(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty string", "", ""},
		{"already has dot", ".txt", ".txt"},
		{"no dot", "txt", ".txt"},
		{"multiple dots", ".tar.gz", ".tar.gz"},
		{"just dot", ".", "."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Dot(tt.input)
			if result != tt.expected {
				t.Errorf("Dot(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"file with extension", "file.txt", ".txt"},
		{"file without extension", "file", ""},
		{"file with multiple dots", "archive.tar.gz", ".gz"},
		{"empty string", "", ""},
		{"dot only", ".", "."},
		{"path with directory", "/path/to/file.txt", ".txt"},
		{"path with directory and no extension", "/path/to/file", ""},
		{"windows path", `C:\path\to\file.txt`, ".txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Get(tt.input)
			if result != tt.expected {
				t.Errorf("Get(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		ext      string
		expected string
	}{
		{"add extension", "file", "txt", "file.txt"},
		{"add extension with dot", "file", ".txt", "file.txt"},
		{"empty extension", "file", "", "file"},
		{"to path with extension", "file.txt", "bak", "file.txt.bak"},
		{"to path without extension", "file", "txt", "file.txt"},
		{"empty path", "", "txt", ".txt"},
		{"both empty", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Add(tt.path, tt.ext)
			if result != tt.expected {
				t.Errorf("Add(%q, %q) = %q, want %q", tt.path, tt.ext, result, tt.expected)
			}
		})
	}
}

func TestTrim(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"file with extension", "file.txt", "file"},
		{"file without extension", "file", "file"},
		{"file with multiple extensions", "archive.tar.gz", "archive.tar"},
		{"empty string", "", ""},
		{"only extension", ".txt", ""},
		{"path with directory", "/path/to/file.txt", "/path/to/file"},
		{"windows path", `C:\path\to\file.txt`, `C:\path\to\file`},
		{"multiple dots in name", "my.file.txt", "my.file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Trim(tt.input)
			if result != tt.expected {
				t.Errorf("Trim(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestReplace(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		ext      string
		expected string
	}{
		{"replace extension", "file.txt", "jpg", "file.jpg"},
		{"replace with dot", "file.txt", ".jpg", "file.jpg"},
		{"replace empty extension", "file", "txt", "file.txt"},
		{"replace to empty", "file.txt", "", "file"},
		{"multiple extensions", "archive.tar.gz", "zip", "archive.tar.zip"},
		{"path with directory", "/path/to/file.txt", "jpg", "/path/to/file.jpg"},
		{"windows path", `C:\path\to\file.txt`, "jpg", `C:\path\to\file.jpg`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Replace(tt.path, tt.ext)
			if result != tt.expected {
				t.Errorf("Replace(%q, %q) = %q, want %q", tt.path, tt.ext, result, tt.expected)
			}
		})
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        string
		b        string
		expected bool
	}{
		{"both empty", "", "", true},
		{"same with dot", ".txt", ".txt", true},
		{"same without dot", "txt", "txt", true},
		{"mixed dots", ".txt", "txt", true},
		{"different extensions", "txt", "jpg", false},
		{"one empty", "txt", "", false},
		{"both empty with dot", ".", ".", true},
		{"case sensitive", "TXT", "txt", false},
		{"multiple dots", ".tar.gz", "tar.gz", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Equal(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Equal(%q, %q) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestBare(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"file with extension", "file.txt", "txt"},
		{"file without extension", "file", ""},
		{"file with multiple extensions", "archive.tar.gz", "gz"},
		{"empty string", "", ""},
		{"only extension", ".txt", "txt"},
		{"path with directory", "/path/to/file.txt", "txt"},
		{"windows path", `C:\path\to\file.txt`, "txt"},
		{"multiple dots", "my.file.txt", "txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Bare(tt.input)
			if result != tt.expected {
				t.Errorf("Bare(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIntegration(t *testing.T) {
	tests := []struct {
		name     string
		testFunc func() string
		expected string
	}{
		{
			name: "Trim then Add",
			testFunc: func() string {
				return Add(Trim("file.txt"), "jpg")
			},
			expected: "file.jpg",
		},
		{
			name: "Get then Dot",
			testFunc: func() string {
				return Dot(Get("file.txt"))
			},
			expected: ".txt",
		},
		{
			name: "Bare then Dot",
			testFunc: func() string {
				return Dot(Bare("file.txt"))
			},
			expected: ".txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.testFunc()
			if result != tt.expected {
				t.Errorf("Integration test failed: got %q, want %q", result, tt.expected)
			}
		})
	}
}
