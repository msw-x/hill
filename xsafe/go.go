package xsafe

func Go(f func()) {
	safe.Go(f)
}

func Gon(n int, f func()) {
	safe.Gon(n, f)
}
