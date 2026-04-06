package xfile

import (
	"os"
	"path/filepath"

	"github.com/msw-x/hill/xos"
)

func Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func Write(path string, v []byte) (err error) {
	err = xos.Mkdir(filepath.Dir(path))
	if err == nil {
		err = os.WriteFile(path, v, 0644)
	}
	return
}
