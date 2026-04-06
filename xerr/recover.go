package xerr

// to call a function only via defer
func Recover(f func(any)) {
	r := recover()
	if r != nil && f != nil {
		f(r)
	}
}

// to call a function only via defer
func RecoverPrint() {
	r := recover()
	if r != nil {
		Print(StackTrace(r, 1)) // 1: for ignore this function
	}
}
