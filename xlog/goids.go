package xlog

import (
	"strconv"
	"strings"
)

type goids struct {
	s string
	w int
	m gomap
}

func (o *goids) init(space string, width int) {
	o.s = space
	o.w = width
	o.m.init()
}

func (o goids) count() int {
	return o.m.count()
}

func (o goids) fmt(id int) string {
	s := ""
	if id > 0 {
		s = strconv.Itoa(id)
	}
	n := len(s)
	if n > o.w {
		o.w = n
	}
	s = strings.Repeat(o.s, o.w-n) + s
	o.m.add(id)
	return s
}
