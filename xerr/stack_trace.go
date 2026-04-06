package xerr

import (
	"fmt"

	"github.com/msw-x/hill/xruntime"
)

func StackTrace(v any, n int) string {
	n++ // for ignore this function
	return fmt.Sprint(v) + "\n" + xruntime.StackTrace(n)
}
