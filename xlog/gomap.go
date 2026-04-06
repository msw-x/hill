package xlog

type gomap struct {
	m map[int]bool
}

func (o *gomap) init() {
	o.m = make(map[int]bool)
}

func (o *gomap) add(id int) {
	if o.m != nil {
		o.m[id] = true
	}
}

func (o gomap) count() int {
	return len(o.m)
}
