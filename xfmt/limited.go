package xfmt

func Limited(s string, limit int) string {
	size := len(s)
	if size > limit {
		s = s[:limit]
		s += "\n" + PartOfSize(limit, size)
	}
	return s
}

func BytesLimited(data []byte, limit int, conv func([]byte) string) string {
	size := len(data)
	if size > limit {
		data = data[:limit]
	}
	s := conv(data)
	if size > limit {
		s += "\n" + PartOfSize(limit, size)
	}
	return s
}

func HexDumpLimited(data []byte, limit int) string {
	return BytesLimited(data, limit, HexDump)
}
