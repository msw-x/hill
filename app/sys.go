package app

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"

	"github.com/msw-x/hill/ext"
)

func Executable() string {
	s, _ := os.Executable()
	return s
}

func Name() string {
	return ext.Trim(filepath.Base(Executable()))
}

func Dir() string {
	return path.Dir(Executable())
}

func Pwd() string {
	s, _ := os.Getwd()
	return s
}

func Pid() int {
	return os.Getpid()
}

func Os() string {
	return runtime.GOOS
}

func Arch() string {
	arch := runtime.GOARCH
	amod := ""
	if runtime.GOARCH == "amd64" {
		arch = "x86"
		amod = "64"
	} else if runtime.GOARCH == "arm64" {
		arch = "arm"
		amod = "64"
	} else if runtime.GOARCH == "arm" {
		arch = "arm"
		amod = "32"
	} else {
		return arch
	}
	return fmt.Sprintf("%s-%s", arch, amod)
}

func Environ() []string {
	return os.Environ()
}
