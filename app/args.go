package app

import (
	"flag"
	"fmt"
)

var ProcessArgs func() bool = DefaultProcessArgs

func DefaultProcessArgs() (exit bool) {
	var showVersion bool
	if Version != "" {
		flag.BoolVar(&showVersion, "v", false, "show version")
	}
	if ConfFile != "" {
		flag.StringVar(&ConfFile, "c", ConfFile, "configuration file")
	}
	flag.Parse()
	if showVersion {
		fmt.Print(Version)
		exit = true
	}
	return
}
