package hw

import "github.com/msw-x/hill/hw/thermalzone"

func Temperature() int {
	for i := 8; i != 0; i-- {
		v, err := thermalzone.Read(i)
		if err == nil && v > -50 && v < 200 {
			return v
		}
	}
	return -273
}
