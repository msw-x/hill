package xfmt

func PartOfSize(part int, size int) string {
	return Int(" .", part) + " / " + Int(" .", size)
}
