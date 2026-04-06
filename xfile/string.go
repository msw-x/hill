package xfile

func ReadStr(path string) (s string, err error) {
	var v []byte
	v, err = Read(path)
	s = string(v)
	return
}

func WriteStr(path string, v string) error {
	return Write(path, []byte(v))
}
