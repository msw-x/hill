package app

import "os"

var ExitCode int

func exit() {
	if ExitCode > 0 {
		os.Exit(ExitCode)
	}
}
