package xos

import (
	"os"
	"path/filepath"
	"time"
)

func Exist(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func IsDir(path string) (bool, error) {
	f, err := os.Stat(path)
	return f.Mode().IsDir(), err
}

func FileModTime(path string) (time.Time, error) {
	f, err := os.Stat(path)
	return f.ModTime(), err
}

func FileSize(path string) (int64, error) {
	f, err := os.Stat(path)
	return f.Size(), err
}

func DirSize(path string) (size int64, err error) {
	err = filepath.Walk(path, func(_ string, f os.FileInfo, err error) error {
		if !f.IsDir() {
			size += f.Size()
		}
		return err
	})
	return
}

func Remove(path string) error {
	return os.RemoveAll(path)
}

func Mkdir(dir string) error {
	if dir == "." {
		dir = ""
	}
	if dir != "" {
		return os.MkdirAll(dir, os.ModePerm)
	}
	return nil
}
