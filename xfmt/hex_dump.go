package xfmt

import (
	"fmt"
	"strings"
)

func HexDump(data []byte) string {
	const bytesPerLine = 16
	const lineSize = 79
	var sb strings.Builder
	sb.Grow((len(data) / bytesPerLine) * lineSize)
	var offset uint64
	for i := 0; i < len(data); i += bytesPerLine {
		if i != 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(fmt.Sprintf("%08x  ", offset+uint64(i)))
		end := i + bytesPerLine
		if end > len(data) {
			end = len(data)
		}
		hexDump8bytes(&sb, data, i, end)
		sb.WriteByte(' ')
		hexDump8bytes(&sb, data, i+8, end)
		sb.WriteByte(' ')
		hexDumpAscii(&sb, data, i, end)
	}
	return sb.String()
}

func hexDump8bytes(sb *strings.Builder, data []byte, i, end int) {
	const hexTable = "0123456789abcdef"
	for j := i; j < i+8 && j < end; j++ {
		b := data[j]
		sb.WriteByte(hexTable[b>>4])
		sb.WriteByte(hexTable[b&0x0F])
		sb.WriteByte(' ')
	}
	for j := end; j < i+8; j++ {
		sb.WriteString("   ")
	}
}

func hexDumpAscii(sb *strings.Builder, data []byte, i, end int) {
	for j := i; j < end; j++ {
		b := data[j]
		sb.WriteByte(AsciiByte(b))
	}
}
