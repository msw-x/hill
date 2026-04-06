package xerr

import (
	"fmt"
	"os"
)

func Print(v ...any) {
	fmt.Fprint(os.Stderr, v...)
}

func Printf(f string, v ...any) {
	fmt.Fprintf(os.Stderr, f, v...)
}
