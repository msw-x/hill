package ext

import (
	"path/filepath"
	"strings"
)

func Dot(ext string) string {
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}

func Get(path string) string {
	return filepath.Ext(path)
}

func Add(path string, ext string) string {
	return path + Dot(ext)
}

func Trim(path string) string {
	return strings.TrimSuffix(path, Get(path))
}

func Replace(path string, ext string) string {
	return Add(Trim(path), ext)
}

func Equal(a, b string) bool {
	return Dot(a) == Dot(b)
}

func Bare(path string) string {
	return strings.TrimPrefix(Get(path), ".")
}
