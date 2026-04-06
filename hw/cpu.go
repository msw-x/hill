package hw

import "github.com/shirou/gopsutil/cpu"

func CpuPercent() (v int, err error) {
	var l []float64
	l, err = cpu.Percent(0, false)
	if len(l) == 1 {
		v = int(l[0])
	}
	return
}
